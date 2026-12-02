package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/repositories"
)

// BrandSync applies the brand events to the local copy of the brands and
// their memberships, removes the jobs of a deleted brand and forgets a
// deleted file a result was saved as.
type BrandSync struct {
	store *repositories.Store
}

// NewBrandSync builds the handler for the brands.brands events.
func NewBrandSync(store *repositories.Store) *BrandSync {
	return &BrandSync{store: store}
}

// HandleBrandEvent applies one event exactly once: the event ID is recorded
// in the same transaction as the change, and a recorded ID is skipped.
func (s *BrandSync) HandleBrandEvent(ctx context.Context, event events.Incoming) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		fresh, err := tx.Processed.Record(ctx, events.GroupBrands, event.ID, time.Now().UTC())
		if err != nil || !fresh {
			return err
		}
		switch event.Type {
		case events.TypeBrandCreated, events.TypeBrandUpdated:
			var data events.BrandData
			if err := json.Unmarshal(event.Data, &data); err != nil || data.BrandID == uuid.Nil || data.OwnerID == uuid.Nil {
				return fmt.Errorf("%w: brand or owner ID is missing", events.ErrMalformed)
			}
			updated := data.UpdatedAt
			if updated.IsZero() {
				updated = event.OccurredAt
			}
			brand := &models.Brand{ID: data.BrandID, Name: data.Name, ShortDescription: data.ShortDescription, Colors: data.Colors, UpdatedAt: updated.UTC()}
			if err := tx.Brands.Upsert(ctx, brand); err != nil {
				return err
			}
			if event.Type == events.TypeBrandUpdated {
				return nil
			}
			return tx.Members.Upsert(ctx, &models.BrandMember{BrandID: data.BrandID, UserID: data.OwnerID, Role: models.RoleOwner})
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
		case events.TypeResourceRemoved:
			var data events.ResourceRemovedData
			if err := json.Unmarshal(event.Data, &data); err != nil || data.ResourceID == uuid.Nil {
				return fmt.Errorf("%w: resource ID is missing", events.ErrMalformed)
			}
			return tx.Jobs.ForgetResource(ctx, data.ResourceID)
		case events.TypeBrandDeleted:
			var data events.BrandDeletedData
			if err := json.Unmarshal(event.Data, &data); err != nil || data.BrandID == uuid.Nil {
				return fmt.Errorf("%w: brand ID is missing", events.ErrMalformed)
			}
			return removeBrand(ctx, tx, data.BrandID)
		}
		// Other event types carry nothing this service needs.
		return nil
	})
}

func collaborator(event events.Incoming) (events.CollaboratorData, error) {
	var data events.CollaboratorData
	if err := json.Unmarshal(event.Data, &data); err != nil || data.BrandID == uuid.Nil || data.UserID == uuid.Nil {
		return data, fmt.Errorf("%w: brand or user ID is missing", events.ErrMalformed)
	}
	return data, nil
}

// removeBrand deletes the brand, its memberships, its jobs and its
// assistant conversations, announcing each one removed. The cleanup
// removes the jobs' files.
func removeBrand(ctx context.Context, tx *repositories.Store, brandID uuid.UUID) error {
	if err := tx.Members.DeleteAllForBrand(ctx, brandID); err != nil {
		return err
	}
	if err := tx.Brands.Delete(ctx, brandID); err != nil {
		return err
	}
	removed, err := tx.Jobs.DeleteAllForBrand(ctx, brandID)
	if err != nil {
		return err
	}
	at := time.Now().UTC()
	for i := range removed {
		if err := emitJob(ctx, tx, events.TypeJobDeleted, &removed[i], at); err != nil {
			return err
		}
	}
	// A turn still running finds its conversation gone and stops there.
	conversations, err := tx.Conversations.DeleteAllForBrand(ctx, brandID)
	if err != nil {
		return err
	}
	for i := range conversations {
		if err := emitConversation(ctx, tx, events.TypeConversationDeleted, &conversations[i], at); err != nil {
			return err
		}
	}
	return nil
}
