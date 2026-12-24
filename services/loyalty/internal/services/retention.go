package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/storage"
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
	store   *repositories.Store
	files   *storage.Files
	wallets WalletQueue
	now     func() time.Time
}

// NewRetention builds the job.
func NewRetention(store *repositories.Store, files *storage.Files, wallets WalletQueue) *Retention {
	return &Retention{store: store, files: files, wallets: wallets, now: utcNow}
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
	var unstamped, unused []models.Card
	err := r.store.Transaction(ctx, func(tx *repositories.Store) (err error) {
		if unstamped, err = tx.Cards.DeleteUnstamped(ctx, now.AddDate(0, 0, -unstampedDays), now); err != nil {
			return err
		}
		if unused, err = tx.Cards.DeleteUnused(ctx, now.AddDate(-unusedYears, 0, 0), now); err != nil {
			return err
		}
		return r.wallets.cardsChanged(ctx, tx, append(unstamped, unused...), false, now)
	})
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
	for _, program := range programs {
		r.files.Remove(program.ImageKeys()...)
	}
	if err := r.store.Apple.ForgetIdle(ctx); err != nil {
		return err
	}
	if err := r.store.Team.PurgeInvites(ctx, now); err != nil {
		return err
	}
	if len(unstamped)+len(unused)+int(cards)+len(programs) > 0 {
		slog.Info("applied card retention", "unstamped", len(unstamped), "unused", len(unused), "purged_cards", cards, "purged_programs", len(programs))
	}
	return nil
}
