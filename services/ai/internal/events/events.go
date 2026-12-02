// Package events defines what the AI service announces over Kafka and what
// it consumes, relays its own events from the outbox table and reads the
// brand events of the brands service.
package events

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
)

// TopicJobs carries the life of every generation job, keyed by job ID so
// the events of one job stay in order.
const TopicJobs = "ai.jobs"

// TopicConversations carries the start and end of every assistant
// conversation, keyed by conversation ID. What was said is never sent.
const TopicConversations = "ai.conversations"

// Topics are the topics the service publishes to.
var Topics = []string{TopicJobs, TopicConversations}

// Event types published on TopicJobs.
const (
	TypeJobCreated  = "job.created"
	TypeJobFinished = "job.finished"
	TypeJobSaved    = "job.saved"
	TypeJobDeleted  = "job.deleted"
)

// Event types published on TopicConversations.
const (
	TypeConversationCreated = "conversation.created"
	TypeConversationDeleted = "conversation.deleted"
)

// Envelope is the JSON value of every message. Delivery is at least once, so
// consumers should ignore an ID they have already handled.
type Envelope struct {
	ID         uuid.UUID `json:"id"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurred_at"`
	Data       any       `json:"data"`
}

// JobData is the snapshot sent with every job event. The prompt is never
// sent.
type JobData struct {
	ID          uuid.UUID  `json:"id"`
	BrandID     uuid.UUID  `json:"brand_id"`
	Kind        string     `json:"kind"`
	Provider    string     `json:"provider"`
	Status      string     `json:"status"`
	ContentType *string    `json:"content_type"`
	SizeBytes   *int64     `json:"size_bytes"`
	ResourceID  *uuid.UUID `json:"resource_id"`
	CreatedBy   uuid.UUID  `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	FinishedAt  *time.Time `json:"finished_at"`
}

// JobChanged builds the outbox row for a job event.
func JobChanged(eventType string, j *models.Job, at time.Time) (*models.OutboxEvent, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(Envelope{ID: id, Type: eventType, OccurredAt: at, Data: JobData{
		ID:          j.ID,
		BrandID:     j.BrandID,
		Kind:        j.Kind,
		Provider:    j.Provider,
		Status:      j.Status,
		ContentType: j.ContentType,
		SizeBytes:   j.SizeBytes,
		ResourceID:  j.ResourceID,
		CreatedBy:   j.CreatedBy,
		CreatedAt:   j.CreatedAt,
		FinishedAt:  j.FinishedAt,
	}})
	if err != nil {
		return nil, err
	}
	return &models.OutboxEvent{
		ID:        id,
		Topic:     TopicJobs,
		Key:       j.ID.String(),
		Type:      eventType,
		Payload:   payload,
		CreatedAt: at,
	}, nil
}

// ConversationData is the snapshot sent with every conversation event.
// Neither the title nor the messages are sent.
type ConversationData struct {
	ID        uuid.UUID  `json:"id"`
	BrandID   uuid.UUID  `json:"brand_id"`
	UserID    uuid.UUID  `json:"user_id"`
	Editor    *string    `json:"editor"`
	SubjectID *uuid.UUID `json:"subject_id"`
	CreatedAt time.Time  `json:"created_at"`
}

// ConversationChanged builds the outbox row for a conversation event.
func ConversationChanged(eventType string, c *models.Conversation, at time.Time) (*models.OutboxEvent, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(Envelope{ID: id, Type: eventType, OccurredAt: at, Data: ConversationData{
		ID:        c.ID,
		BrandID:   c.BrandID,
		UserID:    c.UserID,
		Editor:    c.Editor,
		SubjectID: c.SubjectID,
		CreatedAt: c.CreatedAt,
	}})
	if err != nil {
		return nil, err
	}
	return &models.OutboxEvent{
		ID:        id,
		Topic:     TopicConversations,
		Key:       c.ID.String(),
		Type:      eventType,
		Payload:   payload,
		CreatedAt: at,
	}, nil
}
