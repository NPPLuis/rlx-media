// Package models holds the database records of the auth service.
package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	RoleMember = "member"
	RoleAdmin  = "admin"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email        string
	PasswordHash string
	Name         string
	Bio          string
	AvatarURL    string `gorm:"column:avatar_url"`
	IsPrivate    bool
	Role         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// RefreshToken stores only the hash of the token handed to the client.
type RefreshToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid"`
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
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

const (
	FollowPending  = "pending"
	FollowAccepted = "accepted"
)

// Follow is one member following another. AcceptedAt is set exactly when the
// status is accepted.
type Follow struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	FollowerID uuid.UUID `gorm:"type:uuid"`
	FolloweeID uuid.UUID `gorm:"type:uuid"`
	Status     string
	CreatedAt  time.Time
	AcceptedAt *time.Time
}
