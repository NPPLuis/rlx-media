package services

import (
	"context"
	"encoding/json"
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
	store *repositories.Store
	now   func() time.Time
}

// NewBrandSync builds the handler for the brands.brands events.
func NewBrandSync(store *repositories.Store) *BrandSync {
	return &BrandSync{store: store, now: utcNow}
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
			return storeBrand(ctx, tx, event)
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
			return closeBrand(ctx, tx, data.BrandID, s.now())
		}
		// Other event types carry nothing this service needs.
		return nil
	})
}

// storeBrand keeps the brand's name and its owner. brand.updated carries the
// owner too, so a brand whose brand.created Kafka no longer has becomes
// known with its next change.
func storeBrand(ctx context.Context, tx *repositories.Store, event events.Incoming) error {
	var data events.BrandData
	if err := json.Unmarshal(event.Data, &data); err != nil || data.BrandID == uuid.Nil || data.OwnerID == uuid.Nil {
		return fmt.Errorf("%w: brand or owner ID is missing", events.ErrMalformed)
	}
	updated := data.UpdatedAt
	if updated.IsZero() {
		updated = event.OccurredAt
	}
	if err := tx.Brands.Upsert(ctx, &models.Brand{ID: data.BrandID, Name: data.Name, UpdatedAt: updated.UTC()}); err != nil {
		return err
	}
	return tx.Members.Upsert(ctx, &models.BrandMember{BrandID: data.BrandID, UserID: data.OwnerID, Role: models.RoleOwner})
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
func closeBrand(ctx context.Context, tx *repositories.Store, brandID uuid.UUID, at time.Time) error {
	if err := tx.Members.DeleteAllForBrand(ctx, brandID); err != nil {
		return err
	}
	if err := tx.Brands.Delete(ctx, brandID); err != nil {
		return err
	}
	if err := tx.Programs.Close(ctx, brandID, at); err != nil {
		return err
	}
	return tx.Cards.DeleteAllForBrand(ctx, brandID, at)
}
