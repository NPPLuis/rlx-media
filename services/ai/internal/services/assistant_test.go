package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/assistant"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/repositories"
)

// fakeModel stands in for Claude: each call takes the next answer.
type fakeModel struct {
	mu      sync.Mutex
	answers []func(ctx context.Context) (*assistant.Reply, error)
	got     []assistant.Request
}

func (m *fakeModel) Reply(ctx context.Context, req assistant.Request) (*assistant.Reply, error) {
	m.mu.Lock()
	m.got = append(m.got, req)
	if len(m.answers) == 0 {
		m.mu.Unlock()
		return nil, errors.New("fake model: no answer left")
	}
	next := m.answers[0]
	m.answers = m.answers[1:]
	m.mu.Unlock()
	return next(ctx)
}

func (m *fakeModel) then(answers ...func(ctx context.Context) (*assistant.Reply, error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.answers = append(m.answers, answers...)
}

func (m *fakeModel) request(t *testing.T, i int) assistant.Request {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if i >= len(m.got) {
		t.Fatalf("the model was called %d times, want at least %d", len(m.got), i+1)
	}
	return m.got[i]
}

// say answers with text.
func say(text string) func(context.Context) (*assistant.Reply, error) {
	return func(context.Context) (*assistant.Reply, error) {
		msg, _ := json.Marshal(map[string]any{"role": "assistant", "content": []any{
			map[string]any{"type": "thinking", "thinking": "", "signature": "sig"},
			map[string]any{"type": "text", "text": text},
		}})
		return &assistant.Reply{Message: msg, StopReason: assistant.StopEndTurn}, nil
	}
}

// stopWith answers with text and a stop reason.
func stopWith(reason string) func(context.Context) (*assistant.Reply, error) {
	return func(ctx context.Context) (*assistant.Reply, error) {
		r, _ := say("Partial")(ctx)
		r.StopReason = reason
		return r, nil
	}
}

// call asks for tools, each named by "id:name".
func call(uses ...string) func(context.Context) (*assistant.Reply, error) {
	return func(context.Context) (*assistant.Reply, error) {
		content := []any{map[string]any{"type": "text", "text": "Let me look."}}
		reply := &assistant.Reply{StopReason: assistant.StopToolUse}
		for _, u := range uses {
			id, name, _ := strings.Cut(u, ":")
			content = append(content, map[string]any{"type": "tool_use", "id": id, "name": name, "input": map[string]any{}})
			reply.ToolUses = append(reply.ToolUses, assistant.ToolUse{ID: id, Name: name, Input: json.RawMessage(`{}`)})
		}
		reply.Message, _ = json.Marshal(map[string]any{"role": "assistant", "content": content})
		return reply, nil
	}
}

// fail answers with an error.
func failWith(err error) func(context.Context) (*assistant.Reply, error) {
	return func(context.Context) (*assistant.Reply, error) { return nil, err }
}

// hold waits for release or the end of the turn.
func hold(started chan<- struct{}, release <-chan struct{}, then func(context.Context) (*assistant.Reply, error)) func(context.Context) (*assistant.Reply, error) {
	return func(ctx context.Context) (*assistant.Reply, error) {
		close(started)
		select {
		case <-release:
			return then(ctx)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func newAssistant(t *testing.T, f *fixture, model assistant.Model, timeout time.Duration) *AssistantService {
	t.Helper()
	return newAssistantWith(t, f, model, timeout, nil)
}

func newAssistantWith(t *testing.T, f *fixture, model assistant.Model, timeout time.Duration, servers ToolServers) *AssistantService {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	s := NewAssistantService(ctx, f.store, model, "claude-opus-5-5", timeout, servers)
	t.Cleanup(func() {
		cancel()
		s.Wait()
	})
	return s
}

// settle waits until the conversation's turn is over.
func settle(t *testing.T, s *AssistantService, c Caller, id uuid.UUID) *ConversationDetail {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		d, err := s.Get(context.Background(), c, id)
		if err != nil {
			t.Fatal(err)
		}
		if d.Conversation.Status != models.ConversationRunning {
			return d
		}
		if time.Now().After(deadline) {
			t.Fatal("the turn did not end")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

var timelineTool = models.Tool{Name: "get_timeline", Description: "Read the timeline.", InputSchema: json.RawMessage(`{"type":"object","properties":{}}`)}

func TestAssistantConversation(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner, editor, viewer, outsider := person(), person(), person(), person()
	admin := Caller{ID: uuid.Must(uuid.NewV7()), Admin: true}
	brandID := f.brand(t, owner, map[Caller]string{editor: models.RoleEditor, viewer: models.RoleViewer})
	model := &fakeModel{}
	s := newAssistant(t, f, model, time.Minute)
	project := uuid.Must(uuid.NewV7())

	if _, err := s.Create(ctx, viewer, brandID, NewConversation{}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer create = %v", err)
	}
	if _, err := s.Create(ctx, outsider, brandID, NewConversation{}); !errors.Is(err, ErrBrandNotFound) {
		t.Fatalf("outsider create = %v", err)
	}
	var invalid *ValidationError
	if _, err := s.Create(ctx, editor, brandID, NewConversation{SubjectID: &project}); !errors.As(err, &invalid) || invalid.Fields["subject_id"] == "" {
		t.Fatalf("subject without editor = %v", err)
	}
	conv, err := s.Create(ctx, editor, brandID, NewConversation{Editor: models.EditorVideo, SubjectID: &project})
	if err != nil {
		t.Fatal(err)
	}
	if conv.Status != models.ConversationIdle || conv.Title != "" || f.outbox(t, events.TypeConversationCreated) != 1 {
		t.Fatalf("created = %+v", conv)
	}

	// The first turn asks the editor for a tool.
	model.then(call("toolu_1:get_timeline"))
	if _, err := s.Send(ctx, editor, conv.ID, NewMessage{Text: "  Cut the pauses and add the logo at the end ", Context: "Playhead at 3.2 s", Tools: []models.Tool{timelineTool}}); err != nil {
		t.Fatal(err)
	}
	d := settle(t, s, editor, conv.ID)
	if d.Conversation.Status != models.ConversationWaiting || len(d.Pending) != 1 || d.Pending[0].ID != "toolu_1" || d.Pending[0].Name != "get_timeline" {
		t.Fatalf("after the first turn = %+v, pending %+v", d.Conversation, d.Pending)
	}
	if d.Conversation.Title != "Cut the pauses and add the logo at the end" || d.Conversation.MessageCount != 2 {
		t.Fatalf("title %q, %d messages", d.Conversation.Title, d.Conversation.MessageCount)
	}
	req := model.request(t, 0)
	if !strings.Contains(req.System, "“Northwind Coffee”") || !strings.Contains(req.System, "video editor") || !strings.Contains(req.System, "#3B2A20") {
		t.Errorf("system prompt = %s", req.System)
	}
	if len(req.Tools) != 1 || req.Tools[0].Name != "get_timeline" || len(req.Messages) != 1 {
		t.Fatalf("request = %+v", req)
	}
	if parts, _ := assistant.Parts(req.Messages[0]); len(parts) != 1 || parts[0].Text != "Cut the pauses and add the logo at the end" || !strings.Contains(string(req.Messages[0]), "Playhead at 3.2 s") {
		t.Errorf("first message = %s", req.Messages[0])
	}

	// Others cannot see or touch it, administrators included.
	for _, c := range []Caller{owner, viewer, outsider, admin} {
		if _, err := s.Get(ctx, c, conv.ID); !errors.Is(err, ErrConversationNotFound) {
			t.Errorf("get by someone else = %v", err)
		}
	}
	if _, err := s.SubmitToolResults(ctx, owner, conv.ID, []assistant.ToolResult{{ToolUseID: "toolu_1", Content: "x"}}); !errors.Is(err, ErrConversationNotFound) {
		t.Errorf("results by someone else = %v", err)
	}
	list, total, err := s.List(ctx, owner, brandID, repositories.ConversationFilter{Page: repositories.Page{Page: 1, PerPage: 20}})
	if err != nil || total != 0 || len(list) != 0 {
		t.Errorf("the owner's list = %v %d %v", list, total, err)
	}

	// Results must answer exactly the open calls.
	for _, bad := range [][]assistant.ToolResult{
		{{ToolUseID: "toolu_9", Content: "x"}},
		{{ToolUseID: "toolu_1", Content: " "}},
		{{ToolUseID: "toolu_1", Content: "a"}, {ToolUseID: "toolu_1", Content: "b"}},
	} {
		if _, err := s.SubmitToolResults(ctx, editor, conv.ID, bad); !errors.As(err, &invalid) {
			t.Errorf("results %+v = %v", bad, err)
		}
	}

	model.then(say("I cut two pauses and put the logo at 41.0 s."))
	if _, err := s.SubmitToolResults(ctx, editor, conv.ID, []assistant.ToolResult{{ToolUseID: "toolu_1", Content: `{"clips":3}`}}); err != nil {
		t.Fatal(err)
	}
	d = settle(t, s, editor, conv.ID)
	if d.Conversation.Status != models.ConversationIdle || d.Conversation.MessageCount != 4 || len(d.Pending) != 0 {
		t.Fatalf("after the results = %+v", d.Conversation)
	}
	req = model.request(t, 1)
	if len(req.Messages) != 3 || len(req.Tools) != 1 {
		t.Fatalf("second request has %d messages, %d tools", len(req.Messages), len(req.Tools))
	}
	if parts, _ := assistant.Parts(req.Messages[2]); len(parts) != 1 || parts[0].Type != "tool_result" || parts[0].ToolUseID != "toolu_1" || parts[0].Text != `{"clips":3}` {
		t.Errorf("tool results message = %s", req.Messages[2])
	}
	// The stored reply goes back as it was, thinking included.
	if !strings.Contains(string(d.Messages[3].Content), `"signature"`) || *d.Messages[3].StopReason != assistant.StopEndTurn {
		t.Errorf("stored reply = %s", d.Messages[3].Content)
	}
	if _, err := s.SubmitToolResults(ctx, editor, conv.ID, []assistant.ToolResult{{ToolUseID: "toolu_1", Content: "x"}}); !errors.Is(err, ErrNotWaitingForTools) {
		t.Errorf("results when not waiting = %v", err)
	}

	list, total, err = s.List(ctx, editor, brandID, repositories.ConversationFilter{Editor: models.EditorVideo, SubjectID: &project, Page: repositories.Page{Page: 1, PerPage: 20}})
	if err != nil || total != 1 || list[0].ID != conv.ID {
		t.Errorf("list = %v %d %v", list, total, err)
	}
	other := uuid.Must(uuid.NewV7())
	if _, total, _ = s.List(ctx, editor, brandID, repositories.ConversationFilter{SubjectID: &other, Page: repositories.Page{Page: 1, PerPage: 20}}); total != 0 {
		t.Errorf("list of another project = %d", total)
	}

	// A member who lost their place on the brand loses the conversation.
	f.apply(t, brandEvent(t, events.TypeCollaboratorRemoved, events.CollaboratorData{BrandID: brandID, UserID: editor.ID, Role: models.RoleEditor}))
	if _, err := s.Get(ctx, editor, conv.ID); !errors.Is(err, ErrConversationNotFound) {
		t.Errorf("get after removal = %v", err)
	}
}

func TestAssistantTurns(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner := person()
	brandID := f.brand(t, owner, nil)
	model := &fakeModel{}
	s := newAssistant(t, f, model, time.Minute)
	conv, err := s.Create(ctx, owner, brandID, NewConversation{Editor: models.EditorDesign, Title: "Poster"})
	if err != nil {
		t.Fatal(err)
	}

	// A new message while tools are open answers them as abandoned.
	model.then(call("toolu_1:get_timeline", "toolu_2:get_timeline"))
	if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Make the title blue", Tools: []models.Tool{timelineTool}}); err != nil {
		t.Fatal(err)
	}
	settle(t, s, owner, conv.ID)
	started, release := make(chan struct{}), make(chan struct{})
	model.then(hold(started, release, say("Done.")))
	if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Never mind, make it red"}); err != nil {
		t.Fatal(err)
	}
	<-started
	if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Hello?"}); !errors.Is(err, ErrConversationBusy) {
		t.Errorf("send while running = %v", err)
	}
	close(release)
	d := settle(t, s, owner, conv.ID)
	if d.Conversation.Status != models.ConversationIdle || d.Conversation.Title != "Poster" || len(d.Conversation.Tools) != 0 {
		t.Fatalf("after the new message = %+v", d.Conversation)
	}
	parts, _ := assistant.Parts(d.Messages[2].Content)
	if len(parts) != 3 || parts[0].ToolUseID != "toolu_1" || !parts[0].IsError || parts[1].ToolUseID != "toolu_2" || parts[2].Text != "Never mind, make it red" {
		t.Errorf("message after open tools = %+v", parts)
	}

	tests := []struct {
		name   string
		answer func(context.Context) (*assistant.Reply, error)
		status string
		reason string
	}{
		{"Claude unavailable", failWith(&assistant.Error{Reason: assistant.ReasonUnavailable}), models.ConversationFailed, assistant.ReasonUnavailable},
		{"other failure", failWith(errors.New("boom")), models.ConversationFailed, reasonTurnFailed},
		{"refusal", stopWith(assistant.StopRefusal), models.ConversationFailed, reasonTurnRefused},
		{"cut off", stopWith(assistant.StopMaxTokens), models.ConversationIdle, reasonTurnCutOff},
		{"tool use without calls", stopWith(assistant.StopToolUse), models.ConversationIdle, ""},
		{"recovered", say("Hi."), models.ConversationIdle, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model.then(tt.answer)
			if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: tt.name}); err != nil {
				t.Fatal(err)
			}
			d := settle(t, s, owner, conv.ID)
			got := ""
			if d.Conversation.Error != nil {
				got = *d.Conversation.Error
			}
			if d.Conversation.Status != tt.status || got != tt.reason {
				t.Fatalf("status %q error %q, want %q %q", d.Conversation.Status, got, tt.status, tt.reason)
			}
		})
	}
}

func TestAssistantTimeoutDeleteAndRecover(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner := person()
	brandID := f.brand(t, owner, nil)
	model := &fakeModel{}
	s := newAssistant(t, f, model, 100*time.Millisecond)

	conv, _ := s.Create(ctx, owner, brandID, NewConversation{})
	model.then(hold(make(chan struct{}), make(chan struct{}), say("late")))
	if _, err := s.Send(ctx, owner, conv.ID, NewMessage{Text: "Slow"}); err != nil {
		t.Fatal(err)
	}
	if d := settle(t, s, owner, conv.ID); d.Conversation.Status != models.ConversationFailed || *d.Conversation.Error != reasonTurnTimedOut || d.Conversation.MessageCount != 1 {
		t.Fatalf("after a timeout = %+v", d.Conversation)
	}

	// Deleting a conversation stops its turn.
	slow := newAssistant(t, f, model, time.Minute)
	started := make(chan struct{})
	model.then(hold(started, make(chan struct{}), say("never")))
	if _, err := slow.Send(ctx, owner, conv.ID, NewMessage{Text: "Again"}); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := slow.Delete(ctx, owner, conv.ID); err != nil {
		t.Fatal(err)
	}
	slow.mu.Lock()
	running := len(slow.cancels)
	slow.mu.Unlock()
	deadline := time.Now().Add(5 * time.Second)
	for running > 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		slow.mu.Lock()
		running = len(slow.cancels)
		slow.mu.Unlock()
	}
	if running > 0 {
		t.Fatal("the turn of a deleted conversation kept running")
	}
	var left int64
	f.db.Model(&models.ConversationMessage{}).Where("conversation_id = ?", conv.ID).Count(&left)
	if _, err := slow.Get(ctx, owner, conv.ID); !errors.Is(err, ErrConversationNotFound) || left != 0 || f.outbox(t, events.TypeConversationDeleted) != 1 {
		t.Fatalf("after delete: %v, %d messages, %d events", err, left, f.outbox(t, events.TypeConversationDeleted))
	}

	// A turn running when the service stopped fails at the next start.
	stuck, _ := s.Create(ctx, owner, brandID, NewConversation{})
	f.db.Model(&models.Conversation{}).Where("id = ?", stuck.ID).Update("status", models.ConversationRunning)
	if err := s.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	if d, _ := s.Get(ctx, owner, stuck.ID); d.Conversation.Status != models.ConversationFailed || *d.Conversation.Error != reasonTurnRestarted {
		t.Fatalf("after recover = %+v", d.Conversation)
	}

	// A deleted brand takes its conversations along.
	f.apply(t, brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: brandID}))
	var count int64
	f.db.Model(&models.Conversation{}).Where("brand_id = ?", brandID).Count(&count)
	if count != 0 || f.outbox(t, events.TypeConversationDeleted) != 2 {
		t.Fatalf("after brand deletion: %d conversations, %d events", count, f.outbox(t, events.TypeConversationDeleted))
	}
}

func TestAssistantNotConfigured(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner, outsider := person(), person()
	brandID := f.brand(t, owner, nil)
	s := newAssistant(t, f, nil, time.Minute)
	if cp := s.Capability(); cp.Configured {
		t.Fatalf("capability = %+v", cp)
	}
	if _, err := s.Create(ctx, outsider, brandID, NewConversation{}); !errors.Is(err, ErrBrandNotFound) {
		t.Fatalf("outsider = %v, want the access check first", err)
	}
	if _, err := s.Create(ctx, owner, brandID, NewConversation{}); !errors.Is(err, ErrAssistantNotConfigured) {
		t.Fatalf("create = %v", err)
	}
}

func TestCheckMessage(t *testing.T) {
	tool := func(name, desc, schema string) models.Tool {
		return models.Tool{Name: name, Description: desc, InputSchema: json.RawMessage(schema)}
	}
	many := make([]models.Tool, MaxTools+1)
	for i := range many {
		many[i] = tool("t"+strings.Repeat("x", i%10)+string(rune('a'+i%26))+uuid.NewString()[:8], "d", `{"type":"object"}`)
	}
	tests := []struct {
		name  string
		req   NewMessage
		field string
	}{
		{"fine", NewMessage{Text: "Hi", Tools: []models.Tool{tool("cut_at", "Cut.", `{"type": "object", "properties": {}}`)}}, ""},
		{"blank", NewMessage{Text: "  \n"}, "text"},
		{"too long", NewMessage{Text: strings.Repeat("é", MaxMessageRunes+1)}, "text"},
		{"context too long", NewMessage{Text: "Hi", Context: strings.Repeat("a", MaxContextBytes+1)}, "context"},
		{"bad tool name", NewMessage{Text: "Hi", Tools: []models.Tool{tool("cut at", "Cut.", `{"type":"object"}`)}}, "tools.0.name"},
		{"duplicate tool", NewMessage{Text: "Hi", Tools: []models.Tool{tool("a", "A.", `{"type":"object"}`), tool("a", "B.", `{"type":"object"}`)}}, "tools.1.name"},
		{"blank description", NewMessage{Text: "Hi", Tools: []models.Tool{tool("a", " ", `{"type":"object"}`)}}, "tools.0.description"},
		{"schema not an object", NewMessage{Text: "Hi", Tools: []models.Tool{tool("a", "A.", `[1]`)}}, "tools.0.input_schema"},
		{"schema of a string", NewMessage{Text: "Hi", Tools: []models.Tool{tool("a", "A.", `{"type":"string"}`)}}, "tools.0.input_schema"},
		{"too many tools", NewMessage{Text: "Hi", Tools: many}, "tools"},
		{"name of an MCP tool", NewMessage{Text: "Hi", Tools: []models.Tool{tool("mcp__docs__search", "Search.", `{"type":"object"}`)}}, "tools.0.name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkMessage(&tt.req)
			var invalid *ValidationError
			if tt.field == "" {
				if err != nil {
					t.Fatal(err)
				}
				if string(tt.req.Tools[0].InputSchema) != `{"type":"object","properties":{}}` {
					t.Errorf("schema not compacted: %s", tt.req.Tools[0].InputSchema)
				}
				return
			}
			if !errors.As(err, &invalid) || invalid.Fields[tt.field] == "" {
				t.Fatalf("err = %v, want a problem with %s", err, tt.field)
			}
		})
	}
}

func TestTitle(t *testing.T) {
	tests := []struct{ in, want string }{
		{"  Cut the\npauses ", "Cut the pauses"},
		{strings.Repeat("word ", 30), strings.TrimSpace(strings.Repeat("word ", 16)) + "…"},
	}
	for _, tt := range tests {
		if got := title(tt.in); got != tt.want {
			t.Errorf("title(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
