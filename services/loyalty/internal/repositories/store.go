// Package repositories is the only layer that talks to the database.
package repositories

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	Programs  *ProgramRepository
	Cards     *CardRepository
	Events    *EventRepository
	Rewards   *RewardRepository
	Brands    *BrandRepository
	Members   *MemberRepository
	Processed *ProcessedEventRepository
	Wallet    *WalletJobRepository
	Apple     *AppleRepository
	Team      *TeamRepository
}

// NewStore wraps db.
func NewStore(db *gorm.DB) *Store {
	return &Store{
		db:        db,
		Programs:  &ProgramRepository{db: db},
		Cards:     &CardRepository{db: db},
		Events:    &EventRepository{db: db},
		Rewards:   &RewardRepository{db: db},
		Brands:    &BrandRepository{db: db},
		Members:   &MemberRepository{db: db},
		Processed: &ProcessedEventRepository{db: db},
		Wallet:    &WalletJobRepository{db: db},
		Apple:     &AppleRepository{db: db},
		Team:      &TeamRepository{db: db},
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

// Row locks, held until the transaction ends. A transaction that locks both
// a program and a card must lock the program first, so two of them can never
// wait for each other.
var (
	// forUpdate lets nobody else change or lock the row.
	forUpdate = clause.Locking{Strength: "UPDATE"}
	// forShare lets others read and share it, but not change it.
	forShare = clause.Locking{Strength: "SHARE"}
)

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
