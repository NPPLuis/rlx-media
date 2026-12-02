// Package models holds the database records of the designs service.
package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Roles a member can hold on a brand, from most to least powerful.
const (
	RoleOwner  = "owner"
	RoleEditor = "editor"
	RoleViewer = "viewer"
)

// Design is one document of the design editor, made for a brand.
type Design struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	BrandID uuid.UUID `gorm:"type:uuid"`
	Name    string
	Width   int
	Height  int
	// Document is the editor's scene, a JSON object stored as sent.
	Document json.RawMessage `gorm:"type:jsonb"`
	Version  int
	// TemplateID is the gallery template the design was copied from.
	TemplateID *uuid.UUID `gorm:"type:uuid"`
	CreatedBy  uuid.UUID  `gorm:"type:uuid"`
	UpdatedBy  uuid.UUID  `gorm:"type:uuid"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// BrandMember is the local copy of a brand membership from the brands
// service. The owner is a member too.
type BrandMember struct {
	BrandID uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	Role    string
}

// ProcessedEvent records a consumed event so a redelivery is ignored.
type ProcessedEvent struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProcessedAt time.Time
}

// OutboxEvent is an event waiting to be published to Kafka.
type OutboxEvent struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	Topic       string
	Key         string
	Type        string
	Payload     json.RawMessage `gorm:"type:jsonb"`
	CreatedAt   time.Time
	PublishedAt *time.Time
}
