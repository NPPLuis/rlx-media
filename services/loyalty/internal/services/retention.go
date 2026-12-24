package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
)

const (
	// unstampedDays is how long a card that was never stamped is kept.
	unstampedDays = 30
	// unusedYears is how long a card is kept after it was last used.
	unusedYears = 2
	// deletedDays is how long the row of a deleted card or a closed program
	// stays, without the customer's name, so the wallets can be told.
	deletedDays = 30

	retentionInterval = 24 * time.Hour
)

// Retention deletes the cards nobody uses and removes the rows of what was
// deleted some time ago.
type Retention struct {
	store *repositories.Store
	now   func() time.Time
}

// NewRetention builds the job.
func NewRetention(store *repositories.Store) *Retention {
	return &Retention{store: store, now: utcNow}
}

// Run runs Sweep now and then once a day until the context ends.
func (r *Retention) Run(ctx context.Context) {
	ticker := time.NewTicker(retentionInterval)
	defer ticker.Stop()
	for {
		if err := r.Sweep(ctx); err != nil && ctx.Err() == nil {
			slog.Error("card retention failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Sweep applies the retention rules once.
func (r *Retention) Sweep(ctx context.Context) error {
	now := r.now()
	unstamped, err := r.store.Cards.DeleteUnstamped(ctx, now.AddDate(0, 0, -unstampedDays), now)
	if err != nil {
		return err
	}
	unused, err := r.store.Cards.DeleteUnused(ctx, now.AddDate(-unusedYears, 0, 0), now)
	if err != nil {
		return err
	}
	gone := now.AddDate(0, 0, -deletedDays)
	cards, err := r.store.Cards.Purge(ctx, gone)
	if err != nil {
		return err
	}
	programs, err := r.store.Programs.Purge(ctx, gone)
	if err != nil {
		return err
	}
	if unstamped+unused+cards+programs > 0 {
		slog.Info("applied card retention", "unstamped", unstamped, "unused", unused, "purged_cards", cards, "purged_programs", programs)
	}
	return nil
}
