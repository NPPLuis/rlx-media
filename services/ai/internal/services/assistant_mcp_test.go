package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/assistant"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/mcpclient"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
)

// fakeServers stands in for the MCP servers: one tool that answers with
// its input, and calls that can be held until released.
type fakeServers struct {
	mu    sync.Mutex
	calls []string
	// hold, when set, blocks every call until it is closed or the turn
	// ends; started is closed when the first held call starts.
	hold    chan struct{}
	started chan struct{}
}

// holdCalls makes the next calls wait and returns the channel closed when
// the first of them starts.
func (f *fakeServers) holdCalls() <-chan struct{} {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hold, f.started = make(chan struct{}), make(chan struct{})
	return f.started
}

var searchTool = models.Tool{Name: "mcp__docs__search", Description: "Search the docs. (From the MCP server docs.)", InputSchema: json.RawMessage(`{"type":"object"}`)}

func (f *fakeServers) Tools() []models.Tool { return []models.Tool{searchTool} }

func (f *fakeServers) Servers() []mcpclient.Status {
	return []mcpclient.Status{{Name: "docs", Connected: true, Tools: []mcpclient.Tool{{Name: "search", FullName: searchTool.Name, Description: "Search the docs."}}}}
}

func (f *fakeServers) Call(ctx context.Context, name string, input json.RawMessage) (string, bool) {
	f.mu.Lock()
	f.calls = append(f.calls, name)
	hold, started := f.hold, f.started
	f.started = nil
	f.mu.Unlock()
	if hold != nil {
		if started != nil {
			close(started)
		}
		select {
		case <-hold:
		case <-ctx.Done():
			return "The call was stopped.", true
		}
	}
	if name != searchTool.Name {
		return "No MCP tool by this name is available now.", true
	}
	return "found " + string(input), false
}

func (f *fakeServers) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func (m *fakeModel) calls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.got)
}

// partsOf reads a stored message.
func partsOf(t *testing.T, m json.RawMessage) []assistant.Part {
	t.Helper()
	parts, err := assistant.Parts(m)
	if err != nil {
		t.Fatal(err)
	}
	return parts
}

func TestAssistantMCPTools(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner := person()
	brandID := f.brand(t, owner, nil)
	model := &fakeModel{}
	servers := &fakeServers{}
	s := newAssistantWith(t, f, model, time.Minute, servers)
	newConv := func(t *testing.T) *models.Conversation {
		t.Helper()
		c, err := s.Create(ctx, owner, brandID, NewConversation{Editor: models.EditorVideo})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}

	if got := s.MCPServers(); len(got) != 1 || got[0].Name != "docs" {
		t.Fatalf("servers = %+v", got)
	}
	if got := newAssistant(t, f, model, time.Minute).MCPServers(); got == nil || len(got) != 0 {
		t.Fatalf("servers without MCP = %#v", got)
	}

	t.Run("only MCP calls go on within the turn", func(t *testing.T) {
		conv := newConv(t)
		model.then(call("toolu_1:mcp__docs__search", "toolu_2:mcp__docs__missing"), say("The docs say 24 fps."))
		if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Which frame rate?", Tools: []models.Tool{timelineTool}}); err != nil {
			t.Fatal(err)
		}
		d := settle(t, s, owner, conv.ID)
		if d.Conversation.Status != models.ConversationIdle || d.Conversation.MessageCount != 4 || d.Conversation.Error != nil {
			t.Fatalf("after the turn = %+v", d.Conversation)
		}
		first := model.request(t, model.calls()-2)
		if len(first.Tools) != 2 || first.Tools[0].Name != "get_timeline" || first.Tools[1].Name != searchTool.Name {
			t.Fatalf("tools = %+v", first.Tools)
		}
		if !strings.Contains(first.System, "start with mcp__") {
			t.Errorf("system prompt does not mention the MCP tools: %s", first.System)
		}
		second := model.request(t, model.calls()-1)
		if len(second.Messages) != 3 {
			t.Fatalf("second request has %d messages", len(second.Messages))
		}
		parts := partsOf(t, second.Messages[2])
		if len(parts) != 2 || parts[0].ToolUseID != "toolu_1" || parts[0].Text != "found {}" || parts[0].IsError ||
			parts[1].ToolUseID != "toolu_2" || !parts[1].IsError {
			t.Fatalf("results = %+v", parts)
		}
		if d.Messages[2].Kind != models.MessageToolResults || d.Messages[2].Role != "user" || len(d.Pending) != 0 {
			t.Errorf("stored results = %+v", d.Messages[2])
		}
	})

	t.Run("mixed calls wait for the editor with the MCP results kept", func(t *testing.T) {
		conv := newConv(t)
		before := servers.count()
		model.then(call("toolu_1:mcp__docs__search", "toolu_2:get_timeline"))
		if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Match the docs", Tools: []models.Tool{timelineTool}}); err != nil {
			t.Fatal(err)
		}
		d := settle(t, s, owner, conv.ID)
		if d.Conversation.Status != models.ConversationWaiting || len(d.Pending) != 1 || d.Pending[0].ID != "toolu_2" || servers.count() != before+1 {
			t.Fatalf("waiting = %+v, pending %+v", d.Conversation, d.Pending)
		}
		var invalid *ValidationError
		if _, err := s.SubmitToolResults(ctx, owner, conv.ID, []assistant.ToolResult{{ToolUseID: "toolu_1", Content: "x"}, {ToolUseID: "toolu_2", Content: "y"}}); !errors.As(err, &invalid) {
			t.Fatalf("answering the MCP call = %v", err)
		}
		model.then(say("Matched."))
		if _, err := s.SubmitToolResults(ctx, owner, conv.ID, []assistant.ToolResult{{ToolUseID: "toolu_2", Content: `{"clips":2}`}}); err != nil {
			t.Fatal(err)
		}
		d = settle(t, s, owner, conv.ID)
		if d.Conversation.Status != models.ConversationIdle || len(d.Conversation.ToolResults) != 0 {
			t.Fatalf("after the results = %+v", d.Conversation)
		}
		parts := partsOf(t, d.Messages[2].Content)
		if len(parts) != 2 || parts[0].ToolUseID != "toolu_1" || parts[0].Text != "found {}" || parts[1].ToolUseID != "toolu_2" || parts[1].Text != `{"clips":2}` {
			t.Fatalf("results in order = %+v", parts)
		}
	})

	t.Run("a new message keeps the MCP results", func(t *testing.T) {
		conv := newConv(t)
		model.then(call("toolu_1:get_timeline", "toolu_2:mcp__docs__search"))
		if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Check", Tools: []models.Tool{timelineTool}}); err != nil {
			t.Fatal(err)
		}
		settle(t, s, owner, conv.ID)
		model.then(say("Fine."))
		if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Skip that"}); err != nil {
			t.Fatal(err)
		}
		d := settle(t, s, owner, conv.ID)
		parts := partsOf(t, d.Messages[2].Content)
		if len(parts) != 3 || parts[0].Text != reasonToolsAbandoned || parts[1].ToolUseID != "toolu_2" || parts[1].Text != "found {}" || parts[2].Text != "Skip that" {
			t.Fatalf("message = %+v", parts)
		}
	})

	t.Run("too many rounds stop the turn", func(t *testing.T) {
		conv := newConv(t)
		before := servers.count()
		for range MaxServerRounds {
			model.then(call("toolu_x:mcp__docs__search"))
		}
		if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Search forever"}); err != nil {
			t.Fatal(err)
		}
		d := settle(t, s, owner, conv.ID)
		if d.Conversation.Status != models.ConversationIdle || d.Conversation.Error == nil || *d.Conversation.Error != reasonTooManyRounds || len(d.Pending) != 0 {
			t.Fatalf("after the rounds = %+v", d.Conversation)
		}
		if got := servers.count() - before; got != MaxServerRounds-1 {
			t.Fatalf("calls = %d, want %d", got, MaxServerRounds-1)
		}
		if d.Conversation.MessageCount != 2*MaxServerRounds {
			t.Fatalf("messages = %d", d.Conversation.MessageCount)
		}
		model.then(say("Stopped."))
		if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Go on"}); err != nil {
			t.Fatal(err)
		}
		d = settle(t, s, owner, conv.ID)
		last := partsOf(t, d.Messages[len(d.Messages)-2].Content)
		if len(last) != 2 || last[0].Text != reasonNotRun || !last[0].IsError {
			t.Fatalf("message after the stop = %+v", last)
		}
	})

	t.Run("deleting stops a call", func(t *testing.T) {
		conv := newConv(t)
		started := servers.holdCalls()
		calls := model.calls()
		model.then(call("toolu_1:mcp__docs__search"))
		if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Search"}); err != nil {
			t.Fatal(err)
		}
		<-started
		if err := s.Delete(ctx, owner, conv.ID); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			s.mu.Lock()
			_, running := s.cancels[conv.ID]
			s.mu.Unlock()
			if !running {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("the turn did not stop")
			}
			time.Sleep(10 * time.Millisecond)
		}
		if after := model.calls(); after != calls+1 {
			t.Fatalf("model called %d times, want once", after-calls)
		}
	})
}

func TestAssistantMCPWithoutServers(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner := person()
	brandID := f.brand(t, owner, nil)
	model := &fakeModel{}
	s := newAssistant(t, f, model, time.Minute)
	conv, err := s.Create(ctx, owner, brandID, NewConversation{})
	if err != nil {
		t.Fatal(err)
	}
	// Claude asks for a tool of a server that is no longer configured.
	model.then(call("toolu_1:mcp__docs__search"), say("I cannot search."))
	if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Search"}); err != nil {
		t.Fatal(err)
	}
	d := settle(t, s, owner, conv.ID)
	if d.Conversation.Status != models.ConversationIdle {
		t.Fatalf("after the turn = %+v", d.Conversation)
	}
	if req := model.request(t, 0); len(req.Tools) != 0 || strings.Contains(req.System, "mcp__") {
		t.Errorf("first request = %+v", req)
	}
	parts := partsOf(t, d.Messages[2].Content)
	if len(parts) != 1 || !parts[0].IsError || parts[0].Text != "No MCP server is configured." {
		t.Fatalf("result = %+v", parts)
	}
}
