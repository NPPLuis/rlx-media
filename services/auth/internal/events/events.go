// Package events defines what the auth service announces to the other
// services over Kafka, and relays those events from the outbox table.
package events

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
)

// TopicUsers carries every change to a user account, keyed by user ID so the
// events of one user stay in order.
const TopicUsers = "auth.users"

const (
	TypeUserRegistered = "user.registered"
	TypeUserUpdated    = "user.updated"
	TypeUserDeleted    = "user.deleted"
)

// Envelope is the JSON value of every message. Delivery is at least once, so
// consumers should ignore an ID they have already handled.
type Envelope struct {
	ID         uuid.UUID `json:"id"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurred_at"`
	Data       any       `json:"data"`
}

// UserData is the account snapshot sent with registered and updated events.
type UserData struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Bio       string    `json:"bio"`
	AvatarURL string    `json:"avatar_url"`
	IsPrivate bool      `json:"is_private"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserDeletedData is sent with deleted events.
type UserDeletedData struct {
	ID uuid.UUID `json:"id"`
}

// UserChanged builds the outbox row for a registered or updated user.
func UserChanged(eventType string, user *models.User, at time.Time) (*models.OutboxEvent, error) {
	return newEvent(eventType, user.ID, at, UserData{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		Bio:       user.Bio,
		AvatarURL: user.AvatarURL,
		IsPrivate: user.IsPrivate,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
}

// UserDeleted builds the outbox row for a deleted user.
func UserDeleted(userID uuid.UUID, at time.Time) (*models.OutboxEvent, error) {
	return newEvent(TypeUserDeleted, userID, at, UserDeletedData{ID: userID})
}

func newEvent(eventType string, userID uuid.UUID, at time.Time, data any) (*models.OutboxEvent, error) {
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
		Topic:     TopicUsers,
		Key:       userID.String(),
		Type:      eventType,
		Payload:   payload,
		CreatedAt: at,
	}, nil
}
