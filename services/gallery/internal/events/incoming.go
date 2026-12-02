package events

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
)

// Topics of the other services that this service reads.
const (
	TopicUsers   = "auth.users"
	TopicBrands  = "brands.brands"
	TopicDesigns = "designs.designs"
)

// ConsumedTopics lists every topic the consumer reads.
var ConsumedTopics = []string{TopicUsers, TopicBrands, TopicDesigns}

// Account event types this service applies.
const (
	TypeUserRegistered = "user.registered"
	TypeUserUpdated    = "user.updated"
	TypeUserDeleted    = "user.deleted"
)

// Brand event types this service applies. The others are skipped.
const (
	TypeBrandCreated        = "brand.created"
	TypeBrandUpdated        = "brand.updated"
	TypeBrandDeleted        = "brand.deleted"
	TypeCollaboratorAdded   = "brand.collaborator_added"
	TypeCollaboratorUpdated = "brand.collaborator_updated"
	TypeCollaboratorRemoved = "brand.collaborator_removed"
)

// Design event types this service applies.
const (
	TypeDesignCreated = "design.created"
	TypeDesignUpdated = "design.updated"
	TypeDesignDeleted = "design.deleted"
)

// ErrMalformed marks an event that can never be applied. The consumer logs
// and skips it instead of retrying forever.
var ErrMalformed = errors.New("malformed event")

// Incoming is a consumed event with its data still encoded.
type Incoming struct {
	ID         uuid.UUID       `json:"id"`
	Type       string          `json:"type"`
	OccurredAt time.Time       `json:"occurred_at"`
	Data       json.RawMessage `json:"data"`
}

// UserData is the part of the account snapshot this service needs.
type UserData struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserDeletedData is the data of user.deleted.
type UserDeletedData struct {
	ID uuid.UUID `json:"id"`
}

// BrandData is the part of the brand.created and brand.updated snapshot this
// service needs.
type BrandData struct {
	BrandID   uuid.UUID     `json:"brand_id"`
	Name      string        `json:"name"`
	OwnerID   uuid.UUID     `json:"owner_id"`
	Colors    models.Colors `json:"colors"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// BrandDeletedData is the data of brand.deleted.
type BrandDeletedData struct {
	BrandID uuid.UUID `json:"brand_id"`
}

// CollaboratorData is the data of the brand.collaborator_* events.
type CollaboratorData struct {
	BrandID uuid.UUID `json:"brand_id"`
	UserID  uuid.UUID `json:"user_id"`
	Role    string    `json:"role"`
}

// DesignData is the part of the design snapshot this service needs.
// TemplateID is set when the design was made from a template.
type DesignData struct {
	ID         uuid.UUID  `json:"id"`
	BrandID    uuid.UUID  `json:"brand_id"`
	TemplateID *uuid.UUID `json:"template_id"`
	CreatedBy  uuid.UUID  `json:"created_by"`
}
