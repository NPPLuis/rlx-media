// Package models holds the database records of the AI service.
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

// BrandMember is the local copy of a brand membership from the brands
// service. The owner is a member too.
type BrandMember struct {
	BrandID uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	Role    string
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
	switch v := src.(type) {
	case []byte:
		return json.Unmarshal(v, c)
	case string:
		return json.Unmarshal([]byte(v), c)
	case nil:
		*c = Colors{}
		return nil
	}
	return errors.New("colors: unsupported column type")
}

// Brand is the local copy of what the brands service announced about a
// brand: what a prompt needs to follow its look.
type Brand struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name             string
	ShortDescription string
	Colors           Colors `gorm:"type:jsonb"`
	UpdatedAt        time.Time
}

// Kinds of generation.
const (
	KindImage = "image"
	KindVideo = "video"
	KindVoice = "voice"
	// KindSubtitles transcribes a brand's video or sound file.
	KindSubtitles = "subtitles"
)

// Kinds lists every kind of generation, in the order they are shown.
var Kinds = []string{KindImage, KindVideo, KindVoice, KindSubtitles}

// Statuses of a job, in the order they are reached.
const (
	// JobWaiting is a subtitle job whose file has not been handed over yet.
	JobWaiting = "waiting"
	JobQueued  = "queued"
	JobRunning = "running"
	JobDone    = "done"
	JobFailed  = "failed"
)

// JobOptions are the settings of a job. Only those of its kind are set.
type JobOptions struct {
	// Size of an image: square, portrait or landscape.
	Size string `json:"size,omitempty"`
	// Orientation of a video: landscape or portrait.
	Orientation string `json:"orientation,omitempty"`
	// Seconds of a video.
	Seconds int `json:"seconds,omitempty"`
	// Voice that reads a voice job's text.
	Voice string `json:"voice,omitempty"`
	// Format of subtitles: srt or vtt.
	Format string `json:"format,omitempty"`
	// Language spoken in the file transcribed, as an ISO 639-1 code, or
	// empty to let the provider tell.
	Language string `json:"language,omitempty"`
}

// Value implements driver.Valuer.
func (o JobOptions) Value() (driver.Value, error) {
	b, err := json.Marshal(o)
	return string(b), err
}

// Scan implements sql.Scanner.
func (o *JobOptions) Scan(src any) error {
	switch v := src.(type) {
	case []byte:
		return json.Unmarshal(v, o)
	case string:
		return json.Unmarshal([]byte(v), o)
	case nil:
		*o = JobOptions{}
		return nil
	}
	return errors.New("options: unsupported column type")
}

// Job is one generation: a prompt sent to a provider and the file it
// returned.
type Job struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	BrandID uuid.UUID `gorm:"type:uuid"`
	Kind    string
	// Prompt is what the person asked for; FullPrompt is what was sent to
	// the provider, with the brand added.
	Prompt     string
	FullPrompt string
	Options    JobOptions `gorm:"type:jsonb"`
	Provider   string
	Status     string
	// Progress is how far the provider got, from 0 to 1.
	Progress float64
	// Error says why a failed job failed, for the person who asked.
	Error       *string
	ContentType *string
	SizeBytes   *int64
	// ResourceID is the brands file the result was saved as.
	ResourceID *uuid.UUID `gorm:"type:uuid"`
	// The brands file a subtitle job transcribes, as it was when the job
	// was made. Unset for the other kinds.
	SourceResourceID *uuid.UUID `gorm:"type:uuid"`
	SourceName       *string
	SourceSizeBytes  *int64
	CreatedBy        uuid.UUID `gorm:"type:uuid"`
	CreatedAt        time.Time
	StartedAt        *time.Time
	FinishedAt       *time.Time
}

// ProcessedEvent records an event a consumer group handled, so a redelivery
// is ignored.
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
