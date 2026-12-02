// Package repositories is the only layer that talks to the database.
package repositories

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var (
	ErrNotFound  = errors.New("record not found")
	ErrDuplicate = errors.New("record already exists")
)

// Store groups the repositories over one database handle, so a set of
// changes can run inside a single transaction.
type Store struct {
	db            *gorm.DB
	Users         *UserRepository
	RefreshTokens *RefreshTokenRepository
	Outbox        *OutboxRepository
	Follows       *FollowRepository
}

func NewStore(db *gorm.DB) *Store {
	return &Store{
		db:            db,
		Users:         &UserRepository{db: db},
		RefreshTokens: &RefreshTokenRepository{db: db},
		Outbox:        &OutboxRepository{db: db},
		Follows:       &FollowRepository{db: db},
	}
}

// Transaction runs fn against a Store bound to one transaction. Returning an
// error rolls everything back.
func (s *Store) Transaction(ctx context.Context, fn func(tx *Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(NewStore(tx))
	})
}

func translate(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrDuplicate
	}
	return err
}
