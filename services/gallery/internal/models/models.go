// Package models holds the database records of the gallery service.
package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Roles a member can hold on a brand, from most to least powerful.
const (
	RoleOwner  = "owner"
	RoleEditor = "editor"
	RoleViewer = "viewer"
)

// TypeDesign is a template made in the design editor, the only type so far.
const TypeDesign = "design"

// Categories a template can be filed under, in the order they are shown.
var Categories = []string{"post", "story", "banner", "presentation", "print", "other"}

// Template is a published snapshot of a design that anyone can view and
// members can copy into their brands.
type Template struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`
	// DesignID is the design it came from, nil once that design is deleted.
	DesignID    *uuid.UUID `gorm:"type:uuid"`
	BrandID     uuid.UUID  `gorm:"type:uuid"`
	AuthorID    uuid.UUID  `gorm:"type:uuid"`
	Type        string
	Category    string
	Title       string
	Description string
	Width       int
	Height      int
	// Document is the editor's scene as it was published.
	Document    json.RawMessage `gorm:"type:jsonb"`
	LikesCount  int
	CopiesCount int
	PublishedAt time.Time
	UpdatedAt   time.Time
	// Tags are loaded separately; they live in template_tags.
	Tags []string `gorm:"-"`
}

// TemplateTag labels a template.
type TemplateTag struct {
	TemplateID uuid.UUID `gorm:"type:uuid;primaryKey"`
	Tag        string    `gorm:"primaryKey"`
}

// TemplateLike is one member liking one template.
type TemplateLike struct {
	TemplateID uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	CreatedAt  time.Time
}

// TemplateCopy is a design made from a template.
type TemplateCopy struct {
	DesignID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	TemplateID uuid.UUID `gorm:"type:uuid"`
	UserID     uuid.UUID `gorm:"type:uuid"`
	CreatedAt  time.Time
}

// User is the local copy of an account from the auth service.
type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string
	AvatarURL string
	UpdatedAt time.Time
}

// Color is one named entry of a brand's color scheme.
type Color struct {
	Name string `json:"name"`
	Hex  string `json:"hex"`
}

// Colors is stored as a jsonb array.
type Colors []Color

// Value implements driver.Valuer.
func (c Colors) Value() (driver.Value, error) {
	if c == nil {
		c = Colors{}
	}
	b, err := json.Marshal(c)
	return string(b), err
}

// Scan implements sql.Scanner.
func (c *Colors) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	case nil:
		*c = Colors{}
		return nil
	default:
		return errors.New("colors: unsupported column type")
	}
	return json.Unmarshal(raw, c)
}

// Brand is the local copy of a brand's name and colors from the brands
// service.
type Brand struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string
	Colors    Colors `gorm:"type:jsonb"`
	UpdatedAt time.Time
}

// BrandMember is the local copy of a brand membership from the brands
// service. The owner is a member too.
type BrandMember struct {
	BrandID uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	Role    string
}

// Design is the local copy of which brand a design belongs to.
type Design struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	BrandID uuid.UUID `gorm:"type:uuid"`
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
