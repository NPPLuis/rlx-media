// Package events defines what the designs service announces over Kafka and
// what it consumes, relays its own events from the outbox table and reads
// the brand events of the brands service.
package events

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/models"
)

// TopicDesigns carries every change to a design, keyed by design ID so the
// events of one design stay in order.
const TopicDesigns = "designs.designs"

// Event types published on TopicDesigns.
const (
	TypeDesignCreated = "design.created"
	TypeDesignUpdated = "design.updated"
	TypeDesignDeleted = "design.deleted"
)

// Envelope is the JSON value of every message. Delivery is at least once, so
// consumers should ignore an ID they have already handled.
type Envelope struct {
	ID         uuid.UUID `json:"id"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurred_at"`
	Data       any       `json:"data"`
}

// DesignData is the snapshot sent with every design event. The document
// itself is never sent. TemplateID is set for a design copied from a
// gallery template, so the gallery can count the copy.
type DesignData struct {
	ID         uuid.UUID  `json:"id"`
	BrandID    uuid.UUID  `json:"brand_id"`
	Name       string     `json:"name"`
	Width      int        `json:"width"`
	Height     int        `json:"height"`
	Version    int        `json:"version"`
	TemplateID *uuid.UUID `json:"template_id"`
	CreatedBy  uuid.UUID  `json:"created_by"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// DesignChanged builds the outbox row for a created, updated or deleted
// design.
func DesignChanged(eventType string, d *models.Design, at time.Time) (*models.OutboxEvent, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(Envelope{ID: id, Type: eventType, OccurredAt: at, Data: DesignData{
		ID:         d.ID,
		BrandID:    d.BrandID,
		Name:       d.Name,
		Width:      d.Width,
		Height:     d.Height,
		Version:    d.Version,
		TemplateID: d.TemplateID,
		CreatedBy:  d.CreatedBy,
		UpdatedAt:  d.UpdatedAt,
	}})
	if err != nil {
		return nil, err
	}
	return &models.OutboxEvent{
		ID:        id,
		Topic:     TopicDesigns,
		Key:       d.ID.String(),
		Type:      eventType,
		Payload:   payload,
		CreatedAt: at,
	}, nil
}
