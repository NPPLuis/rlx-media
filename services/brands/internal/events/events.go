// Package events defines what the brands service announces over Kafka and
// what it consumes, relays its own events from the outbox table and reads
// the account events of the auth service.
package events

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
)

// TopicBrands carries every change to a brand, keyed by brand ID so the
// events of one brand stay in order.
const TopicBrands = "brands.brands"

// Event types published on TopicBrands.
const (
	TypeBrandCreated        = "brand.created"
	TypeBrandUpdated        = "brand.updated"
	TypeBrandDeleted        = "brand.deleted"
	TypeCollaboratorAdded   = "brand.collaborator_added"
	TypeCollaboratorUpdated = "brand.collaborator_updated"
	TypeCollaboratorRemoved = "brand.collaborator_removed"
	TypeResourceAdded       = "brand.resource_added"
	TypeResourceUpdated     = "brand.resource_updated"
	TypeResourceRemoved     = "brand.resource_removed"
	TypeFolderCreated       = "brand.folder_created"
	TypeFolderUpdated       = "brand.folder_updated"
	TypeFolderDeleted       = "brand.folder_deleted"
)

// Envelope is the JSON value of every message. Delivery is at least once, so
// consumers should ignore an ID they have already handled.
type Envelope struct {
	ID         uuid.UUID `json:"id"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurred_at"`
	Data       any       `json:"data"`
}

// BrandData is the snapshot sent with brand.created and brand.updated.
type BrandData struct {
	BrandID          uuid.UUID     `json:"brand_id"`
	Name             string        `json:"name"`
	ShortDescription string        `json:"short_description"`
	OwnerID          uuid.UUID     `json:"owner_id"`
	Colors           models.Colors `json:"colors"`
	HasLogo          bool          `json:"has_logo"`
	UpdatedAt        time.Time     `json:"updated_at"`
}

// BrandDeletedData is sent with brand.deleted.
type BrandDeletedData struct {
	BrandID uuid.UUID `json:"brand_id"`
}

// CollaboratorData is sent with brand.collaborator_added,
// brand.collaborator_updated and brand.collaborator_removed.
type CollaboratorData struct {
	BrandID uuid.UUID `json:"brand_id"`
	UserID  uuid.UUID `json:"user_id"`
	Role    string    `json:"role"`
}

// ResourceData is sent with brand.resource_added and brand.resource_updated.
type ResourceData struct {
	BrandID     uuid.UUID  `json:"brand_id"`
	ResourceID  uuid.UUID  `json:"resource_id"`
	Name        string     `json:"name"`
	ContentType string     `json:"content_type"`
	SizeBytes   int64      `json:"size_bytes"`
	UploadedBy  uuid.UUID  `json:"uploaded_by"`
	FolderID    *uuid.UUID `json:"folder_id"`
	Tags        []string   `json:"tags"`
	// What FFprobe found, as in the API; null when not probed.
	DurationMS   *int64 `json:"duration_ms"`
	Width        *int   `json:"width"`
	Height       *int   `json:"height"`
	HasVideo     *bool  `json:"has_video"`
	HasAudio     *bool  `json:"has_audio"`
	HasThumbnail bool   `json:"has_thumbnail"`
}

// FolderData is sent with brand.folder_created and brand.folder_updated.
type FolderData struct {
	BrandID  uuid.UUID  `json:"brand_id"`
	FolderID uuid.UUID  `json:"folder_id"`
	Name     string     `json:"name"`
	ParentID *uuid.UUID `json:"parent_id"`
}

// FolderDeletedData is sent with brand.folder_deleted.
type FolderDeletedData struct {
	BrandID  uuid.UUID `json:"brand_id"`
	FolderID uuid.UUID `json:"folder_id"`
}

// ResourceRemovedData is sent with brand.resource_removed.
type ResourceRemovedData struct {
	BrandID    uuid.UUID `json:"brand_id"`
	ResourceID uuid.UUID `json:"resource_id"`
}

// BrandChanged builds the outbox row for a created or updated brand.
func BrandChanged(eventType string, b *models.Brand, at time.Time) (*models.OutboxEvent, error) {
	return newEvent(eventType, b.ID, at, BrandData{
		BrandID:          b.ID,
		Name:             b.Name,
		ShortDescription: b.ShortDescription,
		OwnerID:          b.OwnerID,
		Colors:           b.Colors,
		HasLogo:          b.LogoKey != nil,
		UpdatedAt:        b.UpdatedAt,
	})
}

// BrandDeleted builds the outbox row for a deleted brand.
func BrandDeleted(brandID uuid.UUID, at time.Time) (*models.OutboxEvent, error) {
	return newEvent(TypeBrandDeleted, brandID, at, BrandDeletedData{BrandID: brandID})
}

// CollaboratorChanged builds the outbox row for an added, updated or
// removed member.
func CollaboratorChanged(eventType string, m *models.BrandMember, at time.Time) (*models.OutboxEvent, error) {
	return newEvent(eventType, m.BrandID, at, CollaboratorData{BrandID: m.BrandID, UserID: m.UserID, Role: m.Role})
}

// ResourceChanged builds the outbox row for an uploaded file
// (brand.resource_added) or one renamed, moved or tagged
// (brand.resource_updated). tags is the full set after the change.
func ResourceChanged(eventType string, r *models.Resource, tags []string, at time.Time) (*models.OutboxEvent, error) {
	if tags == nil {
		tags = []string{}
	}
	return newEvent(eventType, r.BrandID, at, ResourceData{
		BrandID:      r.BrandID,
		ResourceID:   r.ID,
		Name:         r.Name,
		ContentType:  r.ContentType,
		SizeBytes:    r.SizeBytes,
		UploadedBy:   r.UploadedBy,
		FolderID:     r.FolderID,
		Tags:         tags,
		DurationMS:   r.DurationMS,
		Width:        r.Width,
		Height:       r.Height,
		HasVideo:     r.HasVideo,
		HasAudio:     r.HasAudio,
		HasThumbnail: r.ThumbnailKey != nil,
	})
}

// FolderChanged builds the outbox row for a created or updated folder.
func FolderChanged(eventType string, f *models.Folder, at time.Time) (*models.OutboxEvent, error) {
	return newEvent(eventType, f.BrandID, at, FolderData{BrandID: f.BrandID, FolderID: f.ID, Name: f.Name, ParentID: f.ParentID})
}

// FolderDeleted builds the outbox row for a deleted folder.
func FolderDeleted(brandID, folderID uuid.UUID, at time.Time) (*models.OutboxEvent, error) {
	return newEvent(TypeFolderDeleted, brandID, at, FolderDeletedData{BrandID: brandID, FolderID: folderID})
}

// ResourceRemoved builds the outbox row for a deleted file.
func ResourceRemoved(brandID, resourceID uuid.UUID, at time.Time) (*models.OutboxEvent, error) {
	return newEvent(TypeResourceRemoved, brandID, at, ResourceRemovedData{BrandID: brandID, ResourceID: resourceID})
}

func newEvent(eventType string, brandID uuid.UUID, at time.Time, data any) (*models.OutboxEvent, error) {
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
		Topic:     TopicBrands,
		Key:       brandID.String(),
		Type:      eventType,
		Payload:   payload,
		CreatedAt: at,
	}, nil
}
