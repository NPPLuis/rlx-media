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

// Kinds of media a brand file can be.
const (
	MediaVideo = "video"
	MediaAudio = "audio"
	MediaImage = "image"
)

// Media is the local copy of a video, audio or image file in a brand's media
// library, as the brands service announced it. The details are what FFprobe
// found there; they are nil when the file was not probed.
type Media struct {
	ResourceID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	BrandID      uuid.UUID `gorm:"type:uuid"`
	Name         string
	ContentType  string
	Kind         string
	SizeBytes    int64
	DurationMS   *int64 `gorm:"column:duration_ms"`
	Width        *int
	Height       *int
	HasVideo     *bool
	HasAudio     *bool
	HasThumbnail bool
	AddedAt      time.Time
	UpdatedAt    time.Time
}

// TableName keeps GORM from pluralizing the table name.
func (Media) TableName() string { return "media" }

// ProcessedEvent records an event a consumer group handled, so a redelivery
// is ignored. Each group keeps its own record.
type ProcessedEvent struct {
	Consumer    string    `gorm:"primaryKey"`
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
