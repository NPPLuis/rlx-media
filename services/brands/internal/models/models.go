// Package models holds the database records of the brands service.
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

// Font is one file of a brand font family. Files with the same name form a
// family. Weight is 100 to 900, or 0 for a variable font that covers every
// weight.
type Font struct {
	Name       string    `json:"name"`
	Weight     int       `json:"weight"`
	ResourceID uuid.UUID `json:"resource_id"`
}

// Fonts is stored as a jsonb array.
type Fonts []Font

// Value implements driver.Valuer.
func (f Fonts) Value() (driver.Value, error) {
	if f == nil {
		f = Fonts{}
	}
	b, err := json.Marshal(f)
	return string(b), err
}

// Scan implements sql.Scanner.
func (f *Fonts) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	case nil:
		*f = Fonts{}
		return nil
	default:
		return errors.New("fonts: unsupported column type")
	}
	return json.Unmarshal(raw, f)
}

// Brand is a brand kit: a name, a logo, a color scheme, fonts, a short
// plain-text description and a long description document.
type Brand struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name             string
	ShortDescription string
	Description      json.RawMessage `gorm:"type:jsonb"`
	Colors           Colors          `gorm:"type:jsonb"`
	Fonts            Fonts           `gorm:"type:jsonb"`
	// LogoKey names the logo file in storage; nil when the brand has no logo.
	LogoKey         *string
	LogoContentType *string
	OwnerID         uuid.UUID `gorm:"type:uuid"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// BrandMember gives a user a role on a brand. The owner is a member too.
type BrandMember struct {
	BrandID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey"`
	Role      string
	CreatedAt time.Time
}

// Resource is a file uploaded to a brand.
type Resource struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	BrandID     uuid.UUID `gorm:"type:uuid"`
	Name        string
	ContentType string
	SizeBytes   int64
	StorageKey  string
	// FolderID is the folder the file sits in; nil at the top of the library.
	FolderID   *uuid.UUID `gorm:"type:uuid"`
	UploadedBy uuid.UUID  `gorm:"type:uuid"`
	CreatedAt  time.Time
	// What FFprobe found in a video, audio or image file. Each is nil when
	// the file was not probed or the value does not apply (a still image
	// has no duration, a sound has no size).
	DurationMS *int64 `gorm:"column:duration_ms"`
	Width      *int
	Height     *int
	HasVideo   *bool
	HasAudio   *bool
	// ThumbnailKey names a JPEG frame of a video in storage.
	ThumbnailKey *string
}

// Folder groups files of a brand. Folders nest; ParentID is nil for a folder
// at the top of the library.
type Folder struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	BrandID   uuid.UUID  `gorm:"type:uuid"`
	ParentID  *uuid.UUID `gorm:"type:uuid"`
	Name      string
	CreatedBy uuid.UUID `gorm:"type:uuid"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ResourceTag puts one lowercase label on a file.
type ResourceTag struct {
	ResourceID uuid.UUID `gorm:"type:uuid;primaryKey"`
	BrandID    uuid.UUID `gorm:"type:uuid"`
	Tag        string    `gorm:"primaryKey"`
	CreatedAt  time.Time
}

// User is the local copy of an auth account, kept in step by the auth.users
// events. It lets the service find collaborators by email and show names.
type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email     string
	Name      string
	AvatarURL string `gorm:"column:avatar_url"`
	UpdatedAt time.Time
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
