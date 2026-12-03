// Package repositories is the only layer that talks to the database.
package repositories

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
)

var (
	ErrNotFound  = errors.New("record not found")
	ErrDuplicate = errors.New("record already exists")
	// ErrStale means a conditional update found a newer version.
	ErrStale = errors.New("record was changed concurrently")
)

// Store groups the repositories over one database handle, so a set of
// changes can run inside a single transaction.
type Store struct {
	db        *gorm.DB
	Projects  *ProjectRepository
	Versions  *VersionRepository
	Members   *MemberRepository
	Media     *MediaRepository
	Exports   *ExportRepository
	Processed *ProcessedEventRepository
	Outbox    *OutboxRepository
}

// NewStore wraps db.
func NewStore(db *gorm.DB) *Store {
	return &Store{
		db:        db,
		Projects:  &ProjectRepository{db: db},
		Versions:  &VersionRepository{db: db},
		Members:   &MemberRepository{db: db},
		Media:     &MediaRepository{db: db},
		Exports:   &ExportRepository{db: db},
		Processed: &ProcessedEventRepository{db: db},
		Outbox:    &OutboxRepository{db: db},
	}
}

// Transaction runs fn against a Store bound to one transaction. Returning an
// error rolls everything back.
func (s *Store) Transaction(ctx context.Context, fn func(tx *Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(NewStore(tx))
	})
}

// Page selects one page of a listing.
type Page struct {
	Page    int
	PerPage int
}

func (p Page) offset() int { return (p.Page - 1) * p.PerPage }

func translate(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrDuplicate
	}
	return err
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
