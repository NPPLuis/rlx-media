package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
)

// BrandSync applies the brand events to the local copy of the brands' names
// and memberships, and closes the program of a deleted brand.
type BrandSync struct {
	store   *repositories.Store
	wallets WalletQueue
	now     func() time.Time
}

// NewBrandSync builds the handler for the brands.brands events.
func NewBrandSync(store *repositories.Store, wallets WalletQueue) *BrandSync {
	return &BrandSync{store: store, wallets: wallets, now: utcNow}
}

// HandleBrandEvent applies one event exactly once: the event ID is recorded
// in the same transaction as the change, and a recorded ID is skipped.
func (s *BrandSync) HandleBrandEvent(ctx context.Context, event events.Incoming) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		fresh, err := tx.Processed.Record(ctx, event.ID, s.now())
		if err != nil || !fresh {
			return err
		}
		switch event.Type {
		case events.TypeBrandCreated, events.TypeBrandUpdated:
			return s.storeBrand(ctx, tx, event)
		case events.TypeCollaboratorAdded, events.TypeCollaboratorUpdated:
			data, err := collaborator(event)
			if err != nil {
				return err
			}
			if _, ok := roleRank[data.Role]; !ok {
				return fmt.Errorf("%w: unknown role %q", events.ErrMalformed, data.Role)
			}
			return tx.Members.Upsert(ctx, &models.BrandMember{BrandID: data.BrandID, UserID: data.UserID, Role: data.Role})
		case events.TypeCollaboratorRemoved:
			data, err := collaborator(event)
			if err != nil {
				return err
			}
			return tx.Members.Delete(ctx, data.BrandID, data.UserID)
		case events.TypeBrandDeleted:
			var data events.BrandDeletedData
			if err := json.Unmarshal(event.Data, &data); err != nil || data.BrandID == uuid.Nil {
				return fmt.Errorf("%w: brand ID is missing", events.ErrMalformed)
			}
			return s.closeBrand(ctx, tx, data.BrandID, s.now())
		}
		// Other event types carry nothing this service needs.
		return nil
	})
}

// storeBrand keeps the brand's name and its owner. brand.updated carries the
// owner too, so a brand whose brand.created Kafka no longer has becomes
// known with its next change.
func (s *BrandSync) storeBrand(ctx context.Context, tx *repositories.Store, event events.Incoming) error {
	var data events.BrandData
	if err := json.Unmarshal(event.Data, &data); err != nil || data.BrandID == uuid.Nil || data.OwnerID == uuid.Nil {
		return fmt.Errorf("%w: brand or owner ID is missing", events.ErrMalformed)
	}
	updated := data.UpdatedAt
	if updated.IsZero() {
		updated = event.OccurredAt
	}
	before, err := tx.Brands.Find(ctx, data.BrandID)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		return err
	}
	if err := tx.Brands.Upsert(ctx, &models.Brand{ID: data.BrandID, Name: data.Name, UpdatedAt: updated.UTC()}); err != nil {
		return err
	}
	if before != nil {
		if err := s.renamed(ctx, tx, before); err != nil {
			return err
		}
	}
	return tx.Members.Upsert(ctx, &models.BrandMember{BrandID: data.BrandID, UserID: data.OwnerID, Role: models.RoleOwner})
}

// renamed has the wallets told when a brand has another name than before and
// its card shows that name.
func (s *BrandSync) renamed(ctx context.Context, tx *repositories.Store, before *models.Brand) error {
	brand, err := tx.Brands.Find(ctx, before.ID)
	if err != nil || brand.Name == before.Name {
		return err
	}
	program, err := tx.Programs.FindByBrandForUpdate(ctx, brand.ID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil
	}
	if err != nil || program.DisplayName != nil {
		return err
	}
	now := s.now()
	if err := tx.Programs.Touch(ctx, program.ID, now); err != nil {
		return err
	}
	return s.wallets.programChanged(ctx, tx, program, now)
}

func collaborator(event events.Incoming) (events.CollaboratorData, error) {
	var data events.CollaboratorData
	if err := json.Unmarshal(event.Data, &data); err != nil || data.BrandID == uuid.Nil || data.UserID == uuid.Nil {
		return data, fmt.Errorf("%w: brand or user ID is missing", events.ErrMalformed)
	}
	return data, nil
}

// closeBrand ends the loyalty program of a deleted brand: nobody can open it
// any more, and its customers' first names go at once. The rows stay until
// Retention removes them, so the wallets can still be told.
func (s *BrandSync) closeBrand(ctx context.Context, tx *repositories.Store, brandID uuid.UUID, at time.Time) error {
	if err := tx.Members.DeleteAllForBrand(ctx, brandID); err != nil {
		return err
	}
	if err := tx.Team.DeleteAllForBrand(ctx, brandID); err != nil {
		return err
	}
	if err := tx.Brands.Delete(ctx, brandID); err != nil {
		return err
	}
	if err := tx.Programs.Close(ctx, brandID, at); err != nil {
		return err
	}
	cards, err := tx.Cards.DeleteAllForBrand(ctx, brandID, at)
	if err != nil {
		return err
	}
	return s.wallets.cardsChanged(ctx, tx, cards, false, at)
}
