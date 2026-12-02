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

// TopicFollows carries every change to a follow, keyed by the follow's ID.
const TopicFollows = "auth.follows"

// Topics lists every topic the service publishes to.
var Topics = []string{TopicUsers, TopicFollows}

const (
	TypeUserRegistered = "user.registered"
	TypeUserUpdated    = "user.updated"
	TypeUserDeleted    = "user.deleted"

	TypeFollowCreated  = "follow.created"
	TypeFollowAccepted = "follow.accepted"
	TypeFollowDeleted  = "follow.deleted"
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
	return newEvent(eventType, TopicUsers, user.ID, at, UserData{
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
	return newEvent(TypeUserDeleted, TopicUsers, userID, at, UserDeletedData{ID: userID})
}

// FollowData is the follow snapshot sent with every follow event. A deleted
// event carries the follow as it was just before it was removed.
type FollowData struct {
	ID         uuid.UUID  `json:"id"`
	FollowerID uuid.UUID  `json:"follower_id"`
	FolloweeID uuid.UUID  `json:"followee_id"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
}

// FollowChanged builds the outbox row for a created, accepted or deleted
// follow.
func FollowChanged(eventType string, f *models.Follow, at time.Time) (*models.OutboxEvent, error) {
	return newEvent(eventType, TopicFollows, f.ID, at, FollowData{
		ID:         f.ID,
		FollowerID: f.FollowerID,
		FolloweeID: f.FolloweeID,
		Status:     f.Status,
		CreatedAt:  f.CreatedAt,
		AcceptedAt: f.AcceptedAt,
	})
}

func newEvent(eventType, topic string, key uuid.UUID, at time.Time, data any) (*models.OutboxEvent, error) {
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
		Topic:     topic,
		Key:       key.String(),
		Type:      eventType,
		Payload:   payload,
		CreatedAt: at,
	}, nil
}
