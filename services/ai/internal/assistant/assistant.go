// Package assistant talks to Claude for the assistant: it sends a
// conversation with the tools the editor offers and returns Claude's reply,
// and it builds and reads the messages as the Messages API shapes them.
//
// Messages are kept as raw JSON in the Messages API shape, so a
// conversation is sent back exactly as Claude wrote it, thinking blocks
// included.
package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
)

// Why Claude stopped answering.
const (
	StopEndTurn   = "end_turn"
	StopToolUse   = "tool_use"
	StopMaxTokens = "max_tokens"
	StopRefusal   = "refusal"
)

// Request is one call: the system prompt, the conversation so far and the
// tools Claude may ask for.
type Request struct {
	System   string
	Messages []json.RawMessage
	Tools    []models.Tool
}

// Reply is Claude's answer.
type Reply struct {
	// Message is the answer in the Messages API shape, to be stored and
	// sent back as it is.
	Message    json.RawMessage
	StopReason string
	// ToolUses are the tools Claude asked for, in order.
	ToolUses []ToolUse
}

// ToolUse is one tool call Claude asked for.
type ToolUse struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

// Model answers a conversation. Claude is the one the service uses.
type Model interface {
	Reply(ctx context.Context, req Request) (*Reply, error)
}

// Error is a failure with a reason that can be shown to the person.
type Error struct {
	Reason string
	Err    error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Reason + ": " + e.Err.Error()
	}
	return e.Reason
}

func (e *Error) Unwrap() error { return e.Err }

// Reasons a call fails, in words for the person.
const (
	ReasonKey         = "The assistant's API key was refused. Ask an administrator to check it."
	ReasonBusy        = "Claude is busy right now. Try again in a minute."
	ReasonUnavailable = "Claude is not available right now. Try again in a minute."
	ReasonTooLong     = "This conversation is too long for Claude. Start a new one."
	ReasonRejected    = "Claude could not take this conversation as it is. Start a new one."
	ReasonUnreachable = "Claude could not be reached."
)

// MaxTokens caps one reply. Replies are short; the room is for thinking
// and for tool calls that carry text.
const MaxTokens = 16000

// Claude is the Model backed by the Claude API.
type Claude struct {
	client anthropic.Client
	model  string
}

// NewClaude builds the client. baseURL may be empty for the Claude API
// itself.
func NewClaude(apiKey, baseURL, model string) *Claude {
	return newClaude(apiKey, baseURL, model)
}

func newClaude(apiKey, baseURL, model string, extra ...option.RequestOption) *Claude {
	opts := []option.RequestOption{option.WithAPIKey(apiKey), option.WithMaxRetries(2)}
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
	}
	return &Claude{client: anthropic.NewClient(append(opts, extra...)...), model: model}
}

// Name is the model the client asks.
func (c *Claude) Name() string { return c.model }

// Reply sends the conversation and returns Claude's answer.
func (c *Claude) Reply(ctx context.Context, req Request) (*Reply, error) {
	params, err := c.params(req)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Beta.Messages.New(ctx, params)
	if err != nil {
		return nil, describe(err)
	}
	message, err := json.Marshal(resp.ToParam())
	if err != nil {
		return nil, err
	}
	reply := &Reply{Message: message, StopReason: string(resp.StopReason)}
	for _, block := range resp.Content {
		if use, ok := block.AsAny().(anthropic.BetaToolUseBlock); ok {
			input := json.RawMessage(use.JSON.Input.Raw())
			if len(input) == 0 {
				input = json.RawMessage("{}")
			}
			reply.ToolUses = append(reply.ToolUses, ToolUse{ID: use.ID, Name: use.Name, Input: input})
		}
	}
	return reply, nil
}

// params builds the request. Effort is set explicitly because Claude Opus
// 5.5 defaults to medium and a chat with editor actions does well there.
// A refusal is retried by the server on a fallback model chosen for the
// refusal's category.
func (c *Claude) params(req Request) (anthropic.BetaMessageNewParams, error) {
	messages := make([]anthropic.BetaMessageParam, len(req.Messages))
	for i, m := range req.Messages {
		messages[i] = param.Override[anthropic.BetaMessageParam](m)
	}
	tools := make([]anthropic.BetaToolUnionParam, len(req.Tools))
	for i, t := range req.Tools {
		var schema anthropic.BetaToolInputSchemaParam
		if err := json.Unmarshal(t.InputSchema, &schema); err != nil {
			return anthropic.BetaMessageNewParams{}, err
		}
		tools[i] = anthropic.BetaToolUnionParam{OfTool: &anthropic.BetaToolParam{
			Name:        t.Name,
			Description: anthropic.String(t.Description),
			InputSchema: schema,
		}}
	}
	return anthropic.BetaMessageNewParams{
		Model:        anthropic.Model(c.model),
		MaxTokens:    MaxTokens,
		System:       []anthropic.BetaTextBlockParam{{Text: req.System}},
		Messages:     messages,
		Tools:        tools,
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortMedium},
		// The system prompt and the tools stay the same through a
		// conversation, so each turn reads the earlier ones from the cache.
		CacheControl: anthropic.NewBetaCacheControlEphemeralParam(),
		Fallbacks:    anthropic.BetaFallbacksParamOfDefault(),
		Betas:        []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
	}, nil
}

// describe turns an API failure into an Error with a reason for the person.
func describe(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		return &Error{Reason: ReasonUnreachable, Err: err}
	}
	switch code := apiErr.StatusCode; {
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		return &Error{Reason: ReasonKey, Err: err}
	case code == http.StatusTooManyRequests:
		return &Error{Reason: ReasonBusy, Err: err}
	case code == http.StatusRequestEntityTooLarge:
		return &Error{Reason: ReasonTooLong, Err: err}
	case code >= 500:
		return &Error{Reason: ReasonUnavailable, Err: err}
	case code == http.StatusBadRequest && strings.Contains(strings.ToLower(apiErr.Error()), "too long"):
		return &Error{Reason: ReasonTooLong, Err: err}
	}
	return &Error{Reason: ReasonRejected, Err: err}
}

// ToolResult answers one tool call.
type ToolResult struct {
	ToolUseID string
	Content   string
	IsError   bool
}

// contextIntro tells Claude that the context block comes from the editor,
// not from the person.
const contextIntro = "Where the person is in the app, sent by the editor (the person did not type this):\n"

// UserMessage builds a message from the person: the answers to tool calls
// still open, if any, then what the editor says about where the person is,
// then what they wrote. Any part may be empty, but not all.
func UserMessage(results []ToolResult, context, text string) (json.RawMessage, error) {
	var blocks []anthropic.BetaContentBlockParamUnion
	for _, r := range results {
		blocks = append(blocks, anthropic.NewBetaToolResultBlock(r.ToolUseID, r.Content, r.IsError))
	}
	if context = strings.TrimSpace(context); context != "" {
		blocks = append(blocks, anthropic.NewBetaTextBlock(contextIntro+context))
	}
	if text != "" {
		blocks = append(blocks, anthropic.NewBetaTextBlock(text))
	}
	if len(blocks) == 0 {
		return nil, errors.New("assistant: empty message")
	}
	return json.Marshal(anthropic.NewBetaUserMessage(blocks...))
}

// Part is a piece of a message as the person sees it. Thinking is left
// out.
type Part struct {
	// Type is text, tool_use or tool_result.
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
}

// rawBlock reads any content block.
type rawBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
}

// Parts reads the text, tool calls and tool results of a stored message,
// skipping the editor's context block.
func Parts(message json.RawMessage) ([]Part, error) {
	var m struct {
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(message, &m); err != nil {
		return nil, err
	}
	var blocks []rawBlock
	var text string
	if err := json.Unmarshal(m.Content, &text); err == nil {
		blocks = []rawBlock{{Type: "text", Text: text}}
	} else if err := json.Unmarshal(m.Content, &blocks); err != nil {
		return nil, err
	}
	parts := []Part{}
	for _, b := range blocks {
		switch b.Type {
		case "text":
			if b.Text == "" || strings.HasPrefix(b.Text, contextIntro) {
				continue
			}
			parts = append(parts, Part{Type: "text", Text: b.Text})
		case "tool_use":
			input := b.Input
			if len(input) == 0 {
				input = json.RawMessage("{}")
			}
			parts = append(parts, Part{Type: "tool_use", ID: b.ID, Name: b.Name, Input: input})
		case "tool_result":
			parts = append(parts, Part{Type: "tool_result", ToolUseID: b.ToolUseID, Text: resultText(b.Content), IsError: b.IsError})
		}
	}
	return parts, nil
}

// ToolUses returns the tool calls of a stored reply.
func ToolUses(message json.RawMessage) ([]ToolUse, error) {
	parts, err := Parts(message)
	if err != nil {
		return nil, err
	}
	var uses []ToolUse
	for _, p := range parts {
		if p.Type == "tool_use" {
			uses = append(uses, ToolUse{ID: p.ID, Name: p.Name, Input: p.Input})
		}
	}
	return uses, nil
}

// resultText joins the text of a tool result, which is a string or a list
// of blocks.
func resultText(content json.RawMessage) string {
	var s string
	if err := json.Unmarshal(content, &s); err == nil {
		return s
	}
	var blocks []rawBlock
	if err := json.Unmarshal(content, &blocks); err != nil {
		return ""
	}
	var texts []string
	for _, b := range blocks {
		if b.Type == "text" {
			texts = append(texts, b.Text)
		}
	}
	return strings.Join(texts, "\n")
}
