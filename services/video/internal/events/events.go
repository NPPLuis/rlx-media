// Package events defines what the video service announces over Kafka and
// what it consumes, relays its own events from the outbox table and reads
// the brand events of the brands service.
package events

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
)

// TopicProjects carries every change to a video project, keyed by project
// ID so the events of one project stay in order.
const TopicProjects = "video.projects"

// Event types published on TopicProjects.
const (
	TypeProjectCreated = "project.created"
	TypeProjectUpdated = "project.updated"
	TypeProjectDeleted = "project.deleted"
)

// Envelope is the JSON value of every message. Delivery is at least once, so
// consumers should ignore an ID they have already handled.
type Envelope struct {
	ID         uuid.UUID `json:"id"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurred_at"`
	Data       any       `json:"data"`
}

// ProjectData is the snapshot sent with every project event. The timeline
// itself is never sent.
type ProjectData struct {
	ID        uuid.UUID `json:"id"`
	BrandID   uuid.UUID `json:"brand_id"`
	Name      string    `json:"name"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	FPS       int       `json:"fps"`
	Duration  int64     `json:"duration"`
	Version   int       `json:"version"`
	CreatedBy uuid.UUID `json:"created_by"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ProjectChanged builds the outbox row for a created, updated or deleted
// project.
func ProjectChanged(eventType string, p *models.Project, at time.Time) (*models.OutboxEvent, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(Envelope{ID: id, Type: eventType, OccurredAt: at, Data: ProjectData{
		ID:        p.ID,
		BrandID:   p.BrandID,
		Name:      p.Name,
		Width:     p.Width,
		Height:    p.Height,
		FPS:       p.FPS,
		Duration:  p.Duration,
		Version:   p.Version,
		CreatedBy: p.CreatedBy,
		UpdatedAt: p.UpdatedAt,
	}})
	if err != nil {
		return nil, err
	}
	return &models.OutboxEvent{
		ID:        id,
		Topic:     TopicProjects,
		Key:       p.ID.String(),
		Type:      eventType,
		Payload:   payload,
		CreatedAt: at,
	}, nil
}

// TopicExports carries the life of every export, keyed by export ID.
const TopicExports = "video.exports"

// Topics are the topics the service publishes to.
var Topics = []string{TopicProjects, TopicExports}

// Event types published on TopicExports.
const (
	TypeExportCreated  = "export.created"
	TypeExportFinished = "export.finished"
	TypeExportSaved    = "export.saved"
	TypeExportDeleted  = "export.deleted"
)

// ExportData is the snapshot sent with every export event. The timeline is
// never sent.
type ExportData struct {
	ID         uuid.UUID  `json:"id"`
	ProjectID  uuid.UUID  `json:"project_id"`
	BrandID    uuid.UUID  `json:"brand_id"`
	Name       string     `json:"name"`
	Status     string     `json:"status"`
	Width      int        `json:"width"`
	Height     int        `json:"height"`
	FPS        int        `json:"fps"`
	Duration   int64      `json:"duration"`
	SizeBytes  *int64     `json:"size_bytes"`
	ResourceID *uuid.UUID `json:"resource_id"`
	CreatedBy  uuid.UUID  `json:"created_by"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

// ExportChanged builds the outbox row for an export event.
func ExportChanged(eventType string, e *models.Export, at time.Time) (*models.OutboxEvent, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(Envelope{ID: id, Type: eventType, OccurredAt: at, Data: ExportData{
		ID:         e.ID,
		ProjectID:  e.ProjectID,
		BrandID:    e.BrandID,
		Name:       e.Name,
		Status:     e.Status,
		Width:      e.Width,
		Height:     e.Height,
		FPS:        e.FPS,
		Duration:   e.Duration,
		SizeBytes:  e.SizeBytes,
		ResourceID: e.ResourceID,
		CreatedBy:  e.CreatedBy,
		CreatedAt:  e.CreatedAt,
		FinishedAt: e.FinishedAt,
	}})
	if err != nil {
		return nil, err
	}
	return &models.OutboxEvent{
		ID:        id,
		Topic:     TopicExports,
		Key:       e.ID.String(),
		Type:      eventType,
		Payload:   payload,
		CreatedAt: at,
	}, nil
}
