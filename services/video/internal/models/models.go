// Package models holds the database records of the video service.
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

// Project is one video of the video editor, made for a brand.
type Project struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	BrandID uuid.UUID `gorm:"type:uuid"`
	Name    string
	Width   int
	Height  int
	FPS     int `gorm:"column:fps"`
	// Duration is where the timeline's last item ends, in milliseconds.
	Duration int64
	// Document is the timeline, checked before it is stored.
	Document  json.RawMessage `gorm:"type:jsonb"`
	Version   int
	CreatedBy uuid.UUID `gorm:"type:uuid"`
	UpdatedBy uuid.UUID `gorm:"type:uuid"`
	CreatedAt time.Time
	UpdatedAt time.Time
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
