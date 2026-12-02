package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/assistant"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/mcpclient"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/prompts"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/repositories"
)

// Limits of the assistant.
const (
	// MaxMessageRunes caps what the person writes in one message.
	MaxMessageRunes = 8000
	// MaxContextBytes caps what the editor says about where the person is.
	MaxContextBytes = 32 << 10
	// MaxTools caps the tools the editor offers.
	MaxTools = 64
	// MaxToolDescriptionRunes caps a tool's description.
	MaxToolDescriptionRunes = 2048
	// MaxToolsBytes caps the tool definitions together.
	MaxToolsBytes = 256 << 10
	// MaxToolResultBytes caps one tool result.
	MaxToolResultBytes = 100 << 10
	// MaxTitleRunes caps a conversation's title.
	MaxTitleRunes = 120
	// MaxConversationMessages caps the messages of one conversation; past
	// it the person starts a new one.
	MaxConversationMessages = 400
	// titleRunes is how much of the first message becomes the title.
	titleRunes = 80
)

// Reasons a turn fails or ends early, in words for the person.
const (
	reasonTurnTimedOut   = "Claude took too long to answer and was stopped. Try again."
	reasonTurnRestarted  = "The service restarted while Claude was answering. Send your message again."
	reasonTurnFailed     = "Claude could not answer. Try again."
	reasonTurnRefused    = "Claude declined to continue this conversation. Ask differently or start a new one."
	reasonTurnCutOff     = "Claude's answer was cut off at its length limit."
	reasonToolsAbandoned = "The person sent a new message instead of waiting for this tool."
	reasonTooManyRounds  = "Claude stopped after using the MCP tools many times in one answer. Send a message to let it go on."
	reasonNotRun         = "The tool was not run: Claude used the MCP tools too many times in one answer."
)

// MaxServerRounds caps how many times Claude may call MCP tools in one
// answer before the turn stops and waits for the person.
const MaxServerRounds = 10

// ToolServers runs the MCP servers' tools within a turn. The service runs
// these itself; the editor runs the rest.
type ToolServers interface {
	// Tools are the tools offered to Claude, all named mcp__…
	Tools() []models.Tool
	// Call runs one tool and returns its result for Claude and whether it
	// is an error.
	Call(ctx context.Context, name string, input json.RawMessage) (string, bool)
	// Servers lists the configured servers and their tools.
	Servers() []mcpclient.Status
}

// toolName is what the Claude API accepts as a tool name.
var toolName = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

// AssistantService runs the assistant conversations. A turn runs in the
// background: Claude answers, and when it asks for tools the conversation
// waits for the caller, the web app, to run them in the editor and send the
// results back. The editor offers its tools with every message. The MCP
// servers' tools are offered too; the service runs those itself within the
// turn.
//
// Conversations are private: only the person who started one sees it, and
// only while they are still a member of its brand.
type AssistantService struct {
	store   *repositories.Store
	model   assistant.Model
	name    string
	timeout time.Duration
	servers ToolServers

	// ctx ends the running turns when the service stops.
	ctx context.Context
	wg  sync.WaitGroup

	mu sync.Mutex
	// cancels stops the running turn of a conversation, when it is deleted.
	cancels map[uuid.UUID]context.CancelFunc
}

// NewAssistantService builds the service. model is nil when the assistant
// is not configured; name is the model asked, for the capabilities. ctx
// ends the running turns; timeout caps one turn. servers may be nil when
// no MCP server is configured.
func NewAssistantService(ctx context.Context, store *repositories.Store, model assistant.Model, name string, timeout time.Duration, servers ToolServers) *AssistantService {
	return &AssistantService{store: store, model: model, name: name, timeout: timeout, servers: servers, ctx: ctx, cancels: map[uuid.UUID]context.CancelFunc{}}
}

// MCPServers lists the configured MCP servers and their tools. Anyone
// signed in may see them: they are the same for everyone.
func (s *AssistantService) MCPServers() []mcpclient.Status {
	if s.servers == nil {
		return []mcpclient.Status{}
	}
	return s.servers.Servers()
}

// AssistantCapability says whether the assistant is configured and with
// which model.
type AssistantCapability struct {
	Configured bool
	Model      string
}

// Capability reports whether the assistant is configured.
func (s *AssistantService) Capability() AssistantCapability {
	if s.model == nil {
		return AssistantCapability{}
	}
	return AssistantCapability{Configured: true, Model: s.name}
}

// Recover fails the conversations whose turn was running when the service
// stopped. Call it once at startup; with one instance of the service,
// nothing else can be running then.
func (s *AssistantService) Recover(ctx context.Context) error {
	n, err := s.store.Conversations.FailRunning(ctx, reasonTurnRestarted, now())
	if n > 0 {
		slog.Info("failed the conversations interrupted by a restart", "count", n)
	}
	return err
}

// Wait blocks until every running turn has ended. The turns end when the
// context given to NewAssistantService does.
func (s *AssistantService) Wait() { s.wg.Wait() }

// NewConversation is what a conversation is started with.
type NewConversation struct {
	Editor    string
	SubjectID *uuid.UUID
	Title     string
}

// Create starts a conversation about the brand. Editors and owners may,
// when the assistant is configured.
func (s *AssistantService) Create(ctx context.Context, caller Caller, brandID uuid.UUID, req NewConversation) (*models.Conversation, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleEditor, ErrBrandNotFound); err != nil {
		return nil, err
	}
	if s.model == nil {
		return nil, ErrAssistantNotConfigured
	}
	fields := map[string]string{}
	title := oneLine(req.Title)
	switch {
	case utf8.RuneCountInString(title) > MaxTitleRunes:
		fields["title"] = "must be at most " + strconv.Itoa(MaxTitleRunes) + " characters"
	case !plain(title):
		fields["title"] = "must be plain text"
	}
	if req.Editor != "" && req.Editor != models.EditorDesign && req.Editor != models.EditorVideo {
		fields["editor"] = "must be one of design, video"
	}
	if req.SubjectID != nil && req.Editor == "" {
		fields["subject_id"] = "needs an editor"
	}
	if len(fields) > 0 {
		return nil, &ValidationError{Fields: fields}
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	at := now()
	c := &models.Conversation{
		ID:        id,
		BrandID:   brandID,
		UserID:    caller.ID,
		Title:     title,
		SubjectID: req.SubjectID,
		Status:    models.ConversationIdle,
		Tools:     models.Tools{},
		CreatedAt: at,
		UpdatedAt: at,
	}
	if req.Editor != "" {
		editor := req.Editor
		c.Editor = &editor
	}
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := tx.Conversations.Create(ctx, c); err != nil {
			return err
		}
		return emitConversation(ctx, tx, events.TypeConversationCreated, c, at)
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}

// List returns one page of the caller's conversations about the brand. Any
// member may.
func (s *AssistantService) List(ctx context.Context, caller Caller, brandID uuid.UUID, filter repositories.ConversationFilter) ([]models.Conversation, int64, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer, ErrBrandNotFound); err != nil {
		return nil, 0, err
	}
	return s.store.Conversations.List(ctx, brandID, caller.ID, filter)
}

// ConversationDetail is a conversation with its messages.
type ConversationDetail struct {
	Conversation *models.Conversation
	Messages     []models.ConversationMessage
	// Pending are the tool calls Claude waits for, when it waits.
	Pending []assistant.ToolUse
}

// Get returns one of the caller's conversations with its messages.
func (s *AssistantService) Get(ctx context.Context, caller Caller, id uuid.UUID) (*ConversationDetail, error) {
	c, err := s.find(ctx, s.store, caller, id, models.RoleViewer)
	if err != nil {
		return nil, err
	}
	msgs, err := s.store.Conversations.Messages(ctx, id)
	if err != nil {
		return nil, err
	}
	d := &ConversationDetail{Conversation: c, Messages: msgs}
	if c.Status == models.ConversationWaiting {
		if d.Pending, err = editorToolUses(c, msgs); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// Delete removes one of the caller's conversations, stopping its turn if
// one is running.
func (s *AssistantService) Delete(ctx context.Context, caller Caller, id uuid.UUID) error {
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		c, err := s.findForUpdate(ctx, tx, caller, id, models.RoleViewer)
		if err != nil {
			return err
		}
		if err := tx.Conversations.Delete(ctx, id); err != nil {
			return conversationErr(err)
		}
		return emitConversation(ctx, tx, events.TypeConversationDeleted, c, now())
	})
	if err != nil {
		return err
	}
	s.mu.Lock()
	if cancel, ok := s.cancels[id]; ok {
		cancel()
	}
	s.mu.Unlock()
	return nil
}

// NewMessage is what the person sends: what they wrote, what the editor
// says about where they are, and the tools the editor offers.
type NewMessage struct {
	Text    string
	Context string
	Tools   []models.Tool
}

// Send adds the person's message and starts Claude's answer. Tool calls
// still open are answered as abandoned, so the person can always move on.
// Editors and owners may, when the assistant is configured; a conversation
// whose turn is running gets ErrConversationBusy.
func (s *AssistantService) Send(ctx context.Context, caller Caller, id uuid.UUID, req NewMessage) (*models.Conversation, error) {
	if err := checkMessage(&req); err != nil {
		return nil, err
	}
	var started *models.Conversation
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		c, err := s.findForUpdate(ctx, tx, caller, id, models.RoleEditor)
		if err != nil {
			return err
		}
		if s.model == nil {
			return ErrAssistantNotConfigured
		}
		if c.Status == models.ConversationRunning {
			return ErrConversationBusy
		}
		if c.MessageCount >= MaxConversationMessages {
			return ErrConversationFull
		}
		msgs, err := tx.Conversations.Messages(ctx, id)
		if err != nil {
			return err
		}
		open, err := openToolUses(msgs)
		if err != nil {
			return err
		}
		// The MCP calls the service already ran keep their results.
		results := make([]assistant.ToolResult, len(open))
		for i, use := range open {
			results[i] = assistant.ToolResult{ToolUseID: use.ID, Content: reasonToolsAbandoned, IsError: true}
			if r, ok := answered(c, use.ID); ok {
				results[i] = r
			}
		}
		content, err := assistant.UserMessage(results, req.Context, req.Text)
		if err != nil {
			return err
		}
		text := req.Text
		if c.Title == "" {
			c.Title = title(text)
		}
		c.Tools = req.Tools
		started, err = s.start(ctx, tx, c, &models.ConversationMessage{Role: "user", Kind: models.MessageText, Text: &text, Content: content})
		return err
	})
	if err != nil {
		return nil, err
	}
	s.run(started)
	return started, nil
}

// SubmitToolResults answers the tool calls Claude waits for and lets it go
// on. Every open call must be answered, once. Editors and owners may.
func (s *AssistantService) SubmitToolResults(ctx context.Context, caller Caller, id uuid.UUID, results []assistant.ToolResult) (*models.Conversation, error) {
	var started *models.Conversation
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		c, err := s.findForUpdate(ctx, tx, caller, id, models.RoleEditor)
		if err != nil {
			return err
		}
		if s.model == nil {
			return ErrAssistantNotConfigured
		}
		if c.Status != models.ConversationWaiting {
			return ErrNotWaitingForTools
		}
		msgs, err := tx.Conversations.Messages(ctx, id)
		if err != nil {
			return err
		}
		open, err := openToolUses(msgs)
		if err != nil {
			return err
		}
		pending, err := editorToolUses(c, msgs)
		if err != nil {
			return err
		}
		if err := checkResults(results, pending); err != nil {
			return err
		}
		// Answer in the order Claude asked, with the results of the MCP
		// calls the service ran.
		ordered := make([]assistant.ToolResult, 0, len(open))
		for _, use := range open {
			if r, ok := answered(c, use.ID); ok {
				ordered = append(ordered, r)
				continue
			}
			for _, r := range results {
				if r.ToolUseID == use.ID {
					ordered = append(ordered, r)
				}
			}
		}
		content, err := assistant.UserMessage(ordered, "", "")
		if err != nil {
			return err
		}
		started, err = s.start(ctx, tx, c, &models.ConversationMessage{Role: "user", Kind: models.MessageToolResults, Content: content})
		return err
	})
	if err != nil {
		return nil, err
	}
	s.run(started)
	return started, nil
}

// start appends the message and marks the conversation running.
func (s *AssistantService) start(ctx context.Context, tx *repositories.Store, c *models.Conversation, m *models.ConversationMessage) (*models.Conversation, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	at := now()
	m.ID = id
	m.ConversationID = c.ID
	m.Seq = c.MessageCount + 1
	m.CreatedAt = at
	if err := tx.Conversations.AddMessage(ctx, m); err != nil {
		return nil, err
	}
	c.MessageCount++
	c.Status = models.ConversationRunning
	c.Error = nil
	c.ToolResults = models.ToolResults{}
	c.UpdatedAt = at
	if err := tx.Conversations.Save(ctx, c); err != nil {
		return nil, conversationErr(err)
	}
	return c, nil
}

// run answers the conversation in the background. When Claude asks only
// for MCP tools, the service runs them and asks Claude again, up to
// MaxServerRounds times; when it asks for editor tools too, the MCP ones
// are run and kept until the editor sends the rest.
func (s *AssistantService) run(c *models.Conversation) {
	ctx, cancel := context.WithTimeout(s.ctx, s.timeout)
	s.mu.Lock()
	s.cancels[c.ID] = cancel
	s.mu.Unlock()
	s.wg.Go(func() {
		defer func() {
			s.mu.Lock()
			delete(s.cancels, c.ID)
			s.mu.Unlock()
			cancel()
		}()
		count := c.MessageCount
		for round := 1; ; round++ {
			reply, err := s.ask(ctx, c)
			if err != nil {
				s.finish(ctx, c.ID, nil, err, nil)
				return
			}
			served := serverToolUses(reply)
			if len(served) == 0 {
				s.finish(ctx, c.ID, reply, nil, nil)
				return
			}
			// Another round stores two messages and needs room for the
			// reply after them.
			if round == MaxServerRounds || count+3 > MaxConversationMessages {
				s.finish(ctx, c.ID, reply, nil, &stopped{results: notRun(served)})
				return
			}
			results := s.callServers(ctx, served)
			if ctx.Err() != nil {
				s.finish(ctx, c.ID, nil, ctx.Err(), nil)
				return
			}
			if len(served) < len(reply.ToolUses) {
				s.finish(ctx, c.ID, reply, nil, &stopped{results: results, waiting: true})
				return
			}
			ok, err := s.continueTurn(ctx, c.ID, reply, results)
			if err != nil {
				s.finish(ctx, c.ID, nil, err, nil)
				return
			}
			if !ok {
				return
			}
			count += 2
		}
	})
}

// serverToolUses returns the MCP tool calls of a reply that asks for tools.
func serverToolUses(reply *assistant.Reply) []assistant.ToolUse {
	if reply.StopReason != assistant.StopToolUse {
		return nil
	}
	var out []assistant.ToolUse
	for _, use := range reply.ToolUses {
		if mcpclient.IsTool(use.Name) {
			out = append(out, use)
		}
	}
	return out
}

// callServers runs MCP tool calls one after the other, in the order Claude
// asked, since one may depend on another.
func (s *AssistantService) callServers(ctx context.Context, uses []assistant.ToolUse) []assistant.ToolResult {
	results := make([]assistant.ToolResult, len(uses))
	for i, use := range uses {
		content, isError := "No MCP server is configured.", true
		if s.servers != nil {
			content, isError = s.servers.Call(ctx, use.Name, use.Input)
		}
		results[i] = assistant.ToolResult{ToolUseID: use.ID, Content: content, IsError: isError}
	}
	return results
}

// notRun answers MCP tool calls the service did not run.
func notRun(uses []assistant.ToolUse) []assistant.ToolResult {
	out := make([]assistant.ToolResult, len(uses))
	for i, use := range uses {
		out[i] = assistant.ToolResult{ToolUseID: use.ID, Content: reasonNotRun, IsError: true}
	}
	return out
}

// continueTurn stores Claude's reply and the results of its MCP calls, and
// keeps the turn running. It reports false when the conversation was
// deleted or its turn ended meanwhile.
func (s *AssistantService) continueTurn(ctx context.Context, id uuid.UUID, reply *assistant.Reply, results []assistant.ToolResult) (bool, error) {
	content, err := assistant.UserMessage(results, "", "")
	if err != nil {
		return false, err
	}
	going := false
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		c, err := tx.Conversations.FindForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if c.Status != models.ConversationRunning {
			return nil
		}
		at := now()
		stop := reply.StopReason
		for _, m := range []*models.ConversationMessage{
			{Role: "assistant", Kind: models.MessageReply, Content: reply.Message, StopReason: &stop},
			{Role: "user", Kind: models.MessageToolResults, Content: content},
		} {
			if m.ID, err = uuid.NewV7(); err != nil {
				return err
			}
			c.MessageCount++
			m.ConversationID, m.Seq, m.CreatedAt = id, c.MessageCount, at
			if err := tx.Conversations.AddMessage(ctx, m); err != nil {
				return err
			}
		}
		c.UpdatedAt = at
		going = true
		return tx.Conversations.Save(ctx, c)
	})
	if errors.Is(err, repositories.ErrNotFound) {
		return false, nil
	}
	return going, err
}

// ask sends the conversation to Claude with the editor's tools and the MCP
// servers' tools.
func (s *AssistantService) ask(ctx context.Context, c *models.Conversation) (*assistant.Reply, error) {
	msgs, err := s.store.Conversations.Messages(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	brand, err := s.store.Brands.Find(ctx, c.BrandID)
	if errors.Is(err, repositories.ErrNotFound) {
		brand = nil
	} else if err != nil {
		return nil, err
	}
	editor := ""
	if c.Editor != nil {
		editor = *c.Editor
	}
	tools := slices.Clone(c.Tools)
	if s.servers != nil {
		tools = append(tools, s.servers.Tools()...)
	}
	outside := len(tools) > len(c.Tools)
	req := assistant.Request{System: prompts.AssistantSystem(brand, editor, outside), Tools: tools}
	for _, m := range msgs {
		req.Messages = append(req.Messages, m.Content)
	}
	return s.model.Reply(ctx, req)
}

// stopped is how a turn with MCP tool calls ends: waiting for the editor
// with the results the service has, or stopped after too many rounds.
type stopped struct {
	results []assistant.ToolResult
	waiting bool
}

// finish stores Claude's reply, or why there is none. A conversation
// deleted meanwhile is left alone.
func (s *AssistantService) finish(turnCtx context.Context, id uuid.UUID, reply *assistant.Reply, askErr error, end *stopped) {
	// The turn's context may be over; the outcome is still written.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(turnCtx), 10*time.Second)
	defer cancel()
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		c, err := tx.Conversations.FindForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if c.Status != models.ConversationRunning {
			return nil
		}
		at := now()
		c.UpdatedAt = at
		if askErr != nil {
			reason := turnFailure(askErr, turnCtx, s.ctx)
			c.Status = models.ConversationFailed
			c.Error = &reason
			if !errors.Is(askErr, context.Canceled) {
				slog.Warn("assistant turn failed", "conversation", id, "error", askErr)
			}
			return tx.Conversations.Save(ctx, c)
		}
		mid, err := uuid.NewV7()
		if err != nil {
			return err
		}
		stop := reply.StopReason
		if err := tx.Conversations.AddMessage(ctx, &models.ConversationMessage{
			ID: mid, ConversationID: id, Seq: c.MessageCount + 1, Role: "assistant", Kind: models.MessageReply,
			Content: reply.Message, StopReason: &stop, CreatedAt: at,
		}); err != nil {
			return err
		}
		c.MessageCount++
		c.Status = models.ConversationIdle
		switch {
		case end != nil && end.waiting:
			c.Status = models.ConversationWaiting
			c.ToolResults = end.results
		case end != nil:
			// The calls stay open; the person's next message answers
			// them, the MCP ones as not run.
			reason := reasonTooManyRounds
			c.Error = &reason
			c.ToolResults = end.results
		case stop == assistant.StopRefusal:
			reason := reasonTurnRefused
			c.Status, c.Error = models.ConversationFailed, &reason
		case stop == assistant.StopMaxTokens:
			reason := reasonTurnCutOff
			c.Error = &reason
		case stop == assistant.StopToolUse && len(reply.ToolUses) > 0:
			c.Status = models.ConversationWaiting
		}
		return tx.Conversations.Save(ctx, c)
	})
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		slog.Error("could not store the end of an assistant turn", "conversation", id, "error", err)
	}
}

// turnFailure is the reason shown for a failed turn.
func turnFailure(err error, turnCtx, serviceCtx context.Context) string {
	var e *assistant.Error
	switch {
	case errors.As(err, &e):
		return e.Reason
	case serviceCtx.Err() != nil:
		return reasonTurnRestarted
	case errors.Is(turnCtx.Err(), context.DeadlineExceeded):
		return reasonTurnTimedOut
	}
	return reasonTurnFailed
}

// openToolUses returns the tool calls of the last reply that no message
// answered yet.
func openToolUses(msgs []models.ConversationMessage) ([]assistant.ToolUse, error) {
	if len(msgs) == 0 || msgs[len(msgs)-1].Kind != models.MessageReply {
		return nil, nil
	}
	return assistant.ToolUses(msgs[len(msgs)-1].Content)
}

// editorToolUses returns the open tool calls the editor has to run: those
// the service did not answer itself.
func editorToolUses(c *models.Conversation, msgs []models.ConversationMessage) ([]assistant.ToolUse, error) {
	open, err := openToolUses(msgs)
	if err != nil {
		return nil, err
	}
	var out []assistant.ToolUse
	for _, use := range open {
		if _, ok := answered(c, use.ID); !ok {
			out = append(out, use)
		}
	}
	return out, nil
}

// answered returns the result the service holds for a tool call.
func answered(c *models.Conversation, toolUseID string) (assistant.ToolResult, bool) {
	for _, r := range c.ToolResults {
		if r.ToolUseID == toolUseID {
			return r, true
		}
	}
	return assistant.ToolResult{}, false
}

// checkMessage trims and checks a message and the tools sent with it.
func checkMessage(req *NewMessage) error {
	fields := map[string]string{}
	req.Text = strings.TrimSpace(req.Text)
	switch n := utf8.RuneCountInString(req.Text); {
	case n == 0:
		fields["text"] = "must not be blank"
	case n > MaxMessageRunes:
		fields["text"] = "must be at most " + strconv.Itoa(MaxMessageRunes) + " characters"
	}
	if len(req.Context) > MaxContextBytes {
		fields["context"] = "must be at most " + strconv.Itoa(MaxContextBytes) + " bytes"
	}
	if len(req.Tools) > MaxTools {
		fields["tools"] = "must list at most " + strconv.Itoa(MaxTools) + " tools"
	}
	seen := map[string]bool{}
	size := 0
	for i, t := range req.Tools {
		key := "tools." + strconv.Itoa(i)
		switch {
		case !toolName.MatchString(t.Name):
			fields[key+".name"] = "must be 1 to 64 letters, digits, underscores or hyphens"
		case mcpclient.IsTool(t.Name):
			fields[key+".name"] = "must not start with " + mcpclient.Prefix + ", which names the MCP servers' tools"
		case seen[t.Name]:
			fields[key+".name"] = "is used by another tool"
		}
		seen[t.Name] = true
		switch n := utf8.RuneCountInString(strings.TrimSpace(t.Description)); {
		case n == 0:
			fields[key+".description"] = "must not be blank"
		case n > MaxToolDescriptionRunes:
			fields[key+".description"] = "must be at most " + strconv.Itoa(MaxToolDescriptionRunes) + " characters"
		}
		if !objectSchema(t.InputSchema) {
			fields[key+".input_schema"] = `must be a JSON Schema object with "type": "object"`
		}
		size += len(t.Name) + len(t.Description) + len(t.InputSchema)
	}
	if size > MaxToolsBytes {
		fields["tools"] = "must be at most " + strconv.Itoa(MaxToolsBytes) + " bytes together"
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	if req.Tools == nil {
		req.Tools = []models.Tool{}
	}
	for i := range req.Tools {
		req.Tools[i].Description = strings.TrimSpace(req.Tools[i].Description)
		var compact bytes.Buffer
		if err := json.Compact(&compact, req.Tools[i].InputSchema); err == nil {
			req.Tools[i].InputSchema = compact.Bytes()
		}
	}
	return nil
}

// objectSchema reports whether raw is a JSON object whose type is object.
func objectSchema(raw json.RawMessage) bool {
	var schema map[string]json.RawMessage
	if err := json.Unmarshal(raw, &schema); err != nil || schema == nil {
		return false
	}
	var kind string
	return json.Unmarshal(schema["type"], &kind) == nil && kind == "object"
}

// checkResults checks that results answer exactly the open tool calls.
func checkResults(results []assistant.ToolResult, open []assistant.ToolUse) error {
	fields := map[string]string{}
	want := make([]string, len(open))
	for i, use := range open {
		want[i] = use.ID
	}
	seen := map[string]bool{}
	for i, r := range results {
		key := "results." + strconv.Itoa(i)
		switch {
		case !slices.Contains(want, r.ToolUseID):
			fields[key+".tool_use_id"] = "is not a tool call the assistant is waiting for"
		case seen[r.ToolUseID]:
			fields[key+".tool_use_id"] = "is answered twice"
		}
		seen[r.ToolUseID] = true
		switch {
		case strings.TrimSpace(r.Content) == "":
			fields[key+".content"] = "must not be blank"
		case len(r.Content) > MaxToolResultBytes:
			fields[key+".content"] = "must be at most " + strconv.Itoa(MaxToolResultBytes) + " bytes"
		case !utf8.ValidString(r.Content):
			fields[key+".content"] = "must be text"
		}
	}
	if len(fields) == 0 && len(seen) != len(want) {
		fields["results"] = "must answer every tool call the assistant is waiting for: " + strings.Join(want, ", ")
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

// find loads one of the caller's conversations, checking they still hold
// need on its brand. Anyone else gets ErrConversationNotFound.
func (s *AssistantService) find(ctx context.Context, store *repositories.Store, caller Caller, id uuid.UUID, need string) (*models.Conversation, error) {
	c, err := store.Conversations.Find(ctx, id)
	if err != nil {
		return nil, conversationErr(err)
	}
	return c, s.own(ctx, store, caller, c, need)
}

func (s *AssistantService) findForUpdate(ctx context.Context, tx *repositories.Store, caller Caller, id uuid.UUID, need string) (*models.Conversation, error) {
	c, err := tx.Conversations.FindForUpdate(ctx, id)
	if err != nil {
		return nil, conversationErr(err)
	}
	return c, s.own(ctx, tx, caller, c, need)
}

// own checks the conversation is the caller's and they hold need on its
// brand. Administrators get no look into other people's conversations.
func (s *AssistantService) own(ctx context.Context, store *repositories.Store, caller Caller, c *models.Conversation, need string) error {
	if c.UserID != caller.ID {
		return ErrConversationNotFound
	}
	_, err := access(ctx, store, caller, c.BrandID, need, ErrConversationNotFound)
	return err
}

func emitConversation(ctx context.Context, tx *repositories.Store, eventType string, c *models.Conversation, at time.Time) error {
	event, err := events.ConversationChanged(eventType, c, at)
	if err != nil {
		return err
	}
	return tx.Outbox.Create(ctx, event)
}

func conversationErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrConversationNotFound
	}
	return err
}

// title makes a conversation's title from its first message.
func title(text string) string {
	t := oneLine(text)
	if utf8.RuneCountInString(t) <= titleRunes {
		return t
	}
	r := []rune(t)[:titleRunes-1]
	return strings.TrimRightFunc(string(r), unicode.IsSpace) + "…"
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func plain(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsFunc(s, unicode.IsControl)
}

func now() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }
