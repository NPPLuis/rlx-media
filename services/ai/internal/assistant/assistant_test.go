package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
)

// stub stands in for the Claude API: it records the request and answers
// with status and body.
type stub struct {
	status int
	body   string
	got    map[string]any
	header http.Header
}

func (s *stub) server(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			t.Errorf("path = %s", r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		s.got = map[string]any{}
		if err := json.Unmarshal(b, &s.got); err != nil {
			t.Errorf("request is not JSON: %v", err)
		}
		s.header = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(s.status)
		_, _ = io.WriteString(w, s.body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

const toolReply = `{
  "id": "msg_1", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
  "content": [
    {"type": "thinking", "thinking": "", "signature": "sig-abc"},
    {"type": "text", "text": "I'll read the timeline first."},
    {"type": "tool_use", "id": "toolu_1", "name": "get_timeline", "input": {"detail": "clips"}}
  ],
  "stop_reason": "tool_use", "stop_sequence": null,
  "usage": {"input_tokens": 10, "output_tokens": 5}
}`

func TestReplySendsTheConversation(t *testing.T) {
	s := &stub{status: 200, body: toolReply}
	srv := s.server(t)
	c := NewClaude("key-123", srv.URL, "claude-opus-5-5")

	first, err := UserMessage(nil, "Video editor, project Spring launch, playhead at 3.2 s", "Cut the pauses")
	if err != nil {
		t.Fatal(err)
	}
	// An earlier reply with a thinking block must go back unchanged.
	earlier := json.RawMessage(`{"role":"assistant","content":[{"type":"thinking","thinking":"","signature":"sig-old"},{"type":"text","text":"Hello."}]}`)
	second, _ := UserMessage(nil, "", "Go on")
	tool := models.Tool{Name: "get_timeline", Description: "Read the timeline.", InputSchema: json.RawMessage(`{"type":"object","properties":{"detail":{"type":"string","enum":["clips","all"]}},"required":["detail"],"additionalProperties":false}`)}

	reply, err := c.Reply(context.Background(), Request{System: "You help.", Messages: []json.RawMessage{first, earlier, second}, Tools: []models.Tool{tool}})
	if err != nil {
		t.Fatal(err)
	}

	// The SDK sends the key as x-api-key or, on newer API versions, as a
	// bearer token.
	if s.header.Get("X-Api-Key") != "key-123" && s.header.Get("Authorization") != "Bearer key-123" {
		t.Errorf("the API key was not sent: %v", s.header)
	}
	if got := s.header.Get("Anthropic-Beta"); !strings.Contains(got, "server-side-fallback-2026-07-01") {
		t.Errorf("beta header = %q", got)
	}
	g := s.got
	if g["model"] != "claude-opus-5-5" || g["max_tokens"] != float64(MaxTokens) || g["fallbacks"] != "default" {
		t.Errorf("model/max_tokens/fallbacks = %v %v %v", g["model"], g["max_tokens"], g["fallbacks"])
	}
	if oc, _ := g["output_config"].(map[string]any); oc["effort"] != "medium" {
		t.Errorf("output_config = %v", g["output_config"])
	}
	if cc, _ := g["cache_control"].(map[string]any); cc["type"] != "ephemeral" {
		t.Errorf("cache_control = %v", g["cache_control"])
	}
	if _, ok := g["thinking"]; ok {
		t.Errorf("thinking must be left to the model's default, got %v", g["thinking"])
	}
	system, _ := g["system"].([]any)
	if len(system) != 1 || system[0].(map[string]any)["text"] != "You help." {
		t.Errorf("system = %v", g["system"])
	}
	tools, _ := g["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("tools = %v", g["tools"])
	}
	sent := tools[0].(map[string]any)
	schema := sent["input_schema"].(map[string]any)
	if sent["name"] != "get_timeline" || sent["description"] != "Read the timeline." || schema["type"] != "object" || schema["additionalProperties"] != false {
		t.Errorf("tool = %v", sent)
	}
	msgs, _ := g["messages"].([]any)
	if len(msgs) != 3 {
		t.Fatalf("messages = %v", g["messages"])
	}
	content := msgs[0].(map[string]any)["content"].([]any)
	if len(content) != 2 || !strings.HasPrefix(content[0].(map[string]any)["text"].(string), contextIntro) || content[1].(map[string]any)["text"] != "Cut the pauses" {
		t.Errorf("first message = %v", msgs[0])
	}
	if sig := msgs[1].(map[string]any)["content"].([]any)[0].(map[string]any)["signature"]; sig != "sig-old" {
		t.Errorf("thinking block not sent back as it was: %v", msgs[1])
	}

	if reply.StopReason != StopToolUse || len(reply.ToolUses) != 1 {
		t.Fatalf("reply = %+v", reply)
	}
	use := reply.ToolUses[0]
	if use.ID != "toolu_1" || use.Name != "get_timeline" || string(use.Input) != `{"detail": "clips"}` && string(use.Input) != `{"detail":"clips"}` {
		t.Errorf("tool use = %+v (%s)", use, use.Input)
	}
	// The stored reply keeps the thinking block's signature and reads back
	// as the person sees it.
	if !strings.Contains(string(reply.Message), "sig-abc") || !strings.Contains(string(reply.Message), `"role":"assistant"`) {
		t.Errorf("stored reply = %s", reply.Message)
	}
	parts, err := Parts(reply.Message)
	if err != nil || len(parts) != 2 || parts[0].Text != "I'll read the timeline first." || parts[1].Name != "get_timeline" {
		t.Errorf("parts = %+v, %v", parts, err)
	}
	uses, err := ToolUses(reply.Message)
	if err != nil || len(uses) != 1 || uses[0].ID != "toolu_1" {
		t.Errorf("stored tool uses = %+v, %v", uses, err)
	}
}

func TestReplyFailures(t *testing.T) {
	apiError := func(kind, msg string) string {
		return `{"type":"error","error":{"type":"` + kind + `","message":"` + msg + `"}}`
	}
	tests := []struct {
		name   string
		status int
		body   string
		reason string
	}{
		{"bad key", 401, apiError("authentication_error", "invalid x-api-key"), ReasonKey},
		{"rate limited", 429, apiError("rate_limit_error", "slow down"), ReasonBusy},
		{"overloaded", 529, apiError("overloaded_error", "Overloaded"), ReasonUnavailable},
		{"too long", 400, apiError("invalid_request_error", "prompt is too long: 1200000 tokens > 1000000 maximum"), ReasonTooLong},
		{"other request error", 400, apiError("invalid_request_error", "messages.1: bad"), ReasonRejected},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &stub{status: tt.status, body: tt.body}
			srv := s.server(t)
			// No retries, so the test does not wait on back-off.
			c := newClaude("k", srv.URL, "claude-opus-5-5", option.WithMaxRetries(0))
			msg, _ := UserMessage(nil, "", "Hi")
			_, err := c.Reply(context.Background(), Request{System: "s", Messages: []json.RawMessage{msg}})
			var e *Error
			if !errors.As(err, &e) || e.Reason != tt.reason {
				t.Fatalf("error = %v, want reason %q", err, tt.reason)
			}
		})
	}

	t.Run("unreachable", func(t *testing.T) {
		c := newClaude("k", "http://127.0.0.1:1", "claude-opus-5-5", option.WithMaxRetries(0))
		msg, _ := UserMessage(nil, "", "Hi")
		_, err := c.Reply(context.Background(), Request{System: "s", Messages: []json.RawMessage{msg}})
		var e *Error
		if !errors.As(err, &e) || e.Reason != ReasonUnreachable {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestUserMessageAndParts(t *testing.T) {
	msg, err := UserMessage([]ToolResult{{ToolUseID: "toolu_1", Content: "The person sent a new message instead.", IsError: true}}, "  in the design editor ", "Make it blue")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Role    string           `json:"role"`
		Content []map[string]any `json:"content"`
	}
	if err := json.Unmarshal(msg, &m); err != nil {
		t.Fatal(err)
	}
	if m.Role != "user" || len(m.Content) != 3 || m.Content[0]["type"] != "tool_result" || m.Content[0]["is_error"] != true {
		t.Fatalf("message = %s", msg)
	}
	parts, err := Parts(msg)
	if err != nil {
		t.Fatal(err)
	}
	// The context block is the editor's, not the person's, so it is not shown.
	if len(parts) != 2 || parts[0].Type != "tool_result" || parts[0].Text != "The person sent a new message instead." || !parts[0].IsError || parts[1].Text != "Make it blue" {
		t.Errorf("parts = %+v", parts)
	}
	if _, err := UserMessage(nil, " ", ""); err == nil {
		t.Error("an empty message was built")
	}
	// A plain string content reads as one text part.
	parts, err = Parts(json.RawMessage(`{"role":"user","content":"Hello"}`))
	if err != nil || len(parts) != 1 || parts[0].Text != "Hello" {
		t.Errorf("string content parts = %+v, %v", parts, err)
	}
}
