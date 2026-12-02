// Package events defines what the gallery service announces over Kafka and
// what it consumes, relays its own events from the outbox table and reads
// the account, brand and design events of the other services.
package events

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
)

// TopicTemplates carries every change to a template, keyed by template ID so
// the events of one template stay in order.
const TopicTemplates = "gallery.templates"

// Event types published on TopicTemplates.
const (
	TypeTemplatePublished = "template.published"
	TypeTemplateUpdated   = "template.updated"
	TypeTemplateDeleted   = "template.deleted"
	TypeTemplateLiked     = "template.liked"
	TypeTemplateUnliked   = "template.unliked"
)

// Envelope is the JSON value of every message. Delivery is at least once, so
// consumers should ignore an ID they have already handled.
type Envelope struct {
	ID         uuid.UUID `json:"id"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurred_at"`
	Data       any       `json:"data"`
}

// TemplateData is the snapshot sent with template.published, .updated and
// .deleted. The document itself is never sent.
type TemplateData struct {
	ID          uuid.UUID  `json:"id"`
	DesignID    *uuid.UUID `json:"design_id"`
	BrandID     uuid.UUID  `json:"brand_id"`
	AuthorID    uuid.UUID  `json:"author_id"`
	Type        string     `json:"type"`
	Category    string     `json:"category"`
	Title       string     `json:"title"`
	Tags        []string   `json:"tags"`
	Width       int        `json:"width"`
	Height      int        `json:"height"`
	LikesCount  int        `json:"likes_count"`
	CopiesCount int        `json:"copies_count"`
	PublishedAt time.Time  `json:"published_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// LikeData is sent with template.liked and template.unliked.
type LikeData struct {
	TemplateID uuid.UUID `json:"template_id"`
	UserID     uuid.UUID `json:"user_id"`
	LikesCount int       `json:"likes_count"`
}

// TemplateChanged builds the outbox row for a published, updated or deleted
// template.
func TemplateChanged(eventType string, t *models.Template, at time.Time) (*models.OutboxEvent, error) {
	tags := t.Tags
	if tags == nil {
		tags = []string{}
	}
	return newEvent(eventType, t.ID, at, TemplateData{
		ID:          t.ID,
		DesignID:    t.DesignID,
		BrandID:     t.BrandID,
		AuthorID:    t.AuthorID,
		Type:        t.Type,
		Category:    t.Category,
		Title:       t.Title,
		Tags:        tags,
		Width:       t.Width,
		Height:      t.Height,
		LikesCount:  t.LikesCount,
		CopiesCount: t.CopiesCount,
		PublishedAt: t.PublishedAt,
		UpdatedAt:   t.UpdatedAt,
	})
}

// LikeChanged builds the outbox row for template.liked or template.unliked.
func LikeChanged(eventType string, templateID, userID uuid.UUID, likes int, at time.Time) (*models.OutboxEvent, error) {
	return newEvent(eventType, templateID, at, LikeData{TemplateID: templateID, UserID: userID, LikesCount: likes})
}

func newEvent(eventType string, key uuid.UUID, at time.Time, data any) (*models.OutboxEvent, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(Envelope{ID: id, Type: eventType, OccurredAt: at, Data: data})
	if err != nil {
		return nil, err
	}
	return &models.OutboxEvent{
		ID:        id,
		Topic:     TopicTemplates,
		Key:       key.String(),
		Type:      eventType,
		Payload:   payload,
		CreatedAt: at,
	}, nil
}
