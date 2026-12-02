package handlers

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/assistant"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/services"
)

// maxAssistantBodyBytes caps the body of a message or of tool results: the
// tool definitions or results can be far larger than a prompt.
const maxAssistantBodyBytes = 1 << 20

var editors = []string{models.EditorDesign, models.EditorVideo}

// conversationView is a conversation as the API lists it.
type conversationView struct {
	ID           uuid.UUID  `json:"id"`
	BrandID      uuid.UUID  `json:"brand_id"`
	Title        string     `json:"title"`
	Editor       *string    `json:"editor"`
	SubjectID    *uuid.UUID `json:"subject_id"`
	Status       string     `json:"status"`
	Error        *string    `json:"error"`
	MessageCount int        `json:"message_count"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func newConversationView(c *models.Conversation) conversationView {
	return conversationView{
		ID:           c.ID,
		BrandID:      c.BrandID,
		Title:        c.Title,
		Editor:       c.Editor,
		SubjectID:    c.SubjectID,
		Status:       c.Status,
		Error:        c.Error,
		MessageCount: c.MessageCount,
		CreatedAt:    c.CreatedAt,
		UpdatedAt:    c.UpdatedAt,
	}
}

// messageView is one message as the person sees it.
type messageView struct {
	ID         uuid.UUID        `json:"id"`
	Seq        int              `json:"seq"`
	Role       string           `json:"role"`
	Kind       string           `json:"kind"`
	Parts      []assistant.Part `json:"parts"`
	StopReason *string          `json:"stop_reason"`
	CreatedAt  time.Time        `json:"created_at"`
}

// conversationDetailView is a conversation with its messages and the tool
// calls it waits for.
type conversationDetailView struct {
	conversationView
	Messages         []messageView       `json:"messages"`
	PendingToolCalls []assistant.ToolUse `json:"pending_tool_calls"`
}

func newConversationDetailView(d *services.ConversationDetail) (conversationDetailView, error) {
	v := conversationDetailView{
		conversationView: newConversationView(d.Conversation),
		Messages:         make([]messageView, 0, len(d.Messages)),
		PendingToolCalls: d.Pending,
	}
	if v.PendingToolCalls == nil {
		v.PendingToolCalls = []assistant.ToolUse{}
	}
	for _, m := range d.Messages {
		parts, err := assistant.Parts(m.Content)
		if err != nil {
			return v, err
		}
		if m.Kind == models.MessageText && m.Text != nil {
			// Show what the person wrote as they wrote it.
			kept := parts[:0]
			for _, p := range parts {
				if p.Type != "text" {
					kept = append(kept, p)
				}
			}
			parts = append(kept, assistant.Part{Type: "text", Text: *m.Text})
		}
		v.Messages = append(v.Messages, messageView{ID: m.ID, Seq: m.Seq, Role: m.Role, Kind: m.Kind, Parts: parts, StopReason: m.StopReason, CreatedAt: m.CreatedAt})
	}
	return v, nil
}

type createConversationRequest struct {
	Editor    string `json:"editor" binding:"omitempty,oneof=design video"`
	SubjectID string `json:"subject_id" binding:"omitempty,uuid"`
	Title     string `json:"title" binding:"max=120"`
}

type toolRequest struct {
	Name        string          `json:"name" binding:"required,max=64"`
	Description string          `json:"description" binding:"required,max=2048"`
	InputSchema json.RawMessage `json:"input_schema" binding:"required"`
}

type sendMessageRequest struct {
	Text    string        `json:"text" binding:"required,max=8000"`
	Context string        `json:"context" binding:"max=32768"`
	Tools   []toolRequest `json:"tools" binding:"max=64,dive"`
}

type toolResultRequest struct {
	ToolUseID string `json:"tool_use_id" binding:"required,max=128"`
	Content   string `json:"content" binding:"required"`
	IsError   bool   `json:"is_error"`
}

type toolResultsRequest struct {
	Results []toolResultRequest `json:"results" binding:"required,min=1,max=64,dive"`
}

// limitAssistantBody refuses bodies larger than maxAssistantBodyBytes.
func limitAssistantBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAssistantBodyBytes)
	c.Next()
}

func (h *Handler) listConversations(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	filter := repositories.ConversationFilter{Editor: c.Query("editor"), Sort: c.DefaultQuery("sort", "-updated_at")}
	if filter.Editor != "" && !slices.Contains(editors, filter.Editor) {
		respondError(c, http.StatusBadRequest, "invalid_query", "editor must be one of "+strings.Join(editors, ", "))
		return
	}
	if raw := c.Query("subject_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			respondError(c, http.StatusBadRequest, "invalid_query", "subject_id must be a UUID")
			return
		}
		filter.SubjectID = &id
	}
	if !repositories.ValidConversationSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of updated_at, -updated_at, created_at, -created_at")
		return
	}
	page, ok := pageQuery(c)
	if !ok {
		return
	}
	filter.Page = page
	list, total, err := h.assistant.List(c.Request.Context(), caller(c), brandID, filter)
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]conversationView, len(list))
	for i := range list {
		out[i] = newConversationView(&list[i])
	}
	listResponse(c, out, page, total)
}

func (h *Handler) createConversation(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	var req createConversationRequest
	if !bind(c, &req) {
		return
	}
	in := services.NewConversation{Editor: req.Editor, Title: req.Title}
	if req.SubjectID != "" {
		id := uuid.MustParse(req.SubjectID)
		in.SubjectID = &id
	}
	conv, err := h.assistant.Create(c.Request.Context(), caller(c), brandID, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newConversationView(conv))
}

func (h *Handler) getConversation(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrConversationNotFound)
	if !ok {
		return
	}
	d, err := h.assistant.Get(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	v, err := newConversationDetailView(d)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (h *Handler) deleteConversation(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrConversationNotFound)
	if !ok {
		return
	}
	if err := h.assistant.Delete(c.Request.Context(), caller(c), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) sendMessage(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrConversationNotFound)
	if !ok {
		return
	}
	var req sendMessageRequest
	if !bind(c, &req) {
		return
	}
	in := services.NewMessage{Text: req.Text, Context: req.Context, Tools: make([]models.Tool, len(req.Tools))}
	for i, t := range req.Tools {
		in.Tools[i] = models.Tool{Name: t.Name, Description: t.Description, InputSchema: t.InputSchema}
	}
	conv, err := h.assistant.Send(c.Request.Context(), caller(c), id, in)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, newConversationView(conv))
}

func (h *Handler) submitToolResults(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrConversationNotFound)
	if !ok {
		return
	}
	var req toolResultsRequest
	if !bind(c, &req) {
		return
	}
	results := make([]assistant.ToolResult, len(req.Results))
	for i, r := range req.Results {
		results[i] = assistant.ToolResult{ToolUseID: r.ToolUseID, Content: r.Content, IsError: r.IsError}
	}
	conv, err := h.assistant.SubmitToolResults(c.Request.Context(), caller(c), id, results)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusAccepted, newConversationView(conv))
}
