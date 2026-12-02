package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
)

// MembershipSync applies the brand events to the local copy of the brand
// memberships, and removes the projects of a deleted brand.
type MembershipSync struct {
	store *repositories.Store
}

// NewMembershipSync builds the handler for the brands.brands events.
func NewMembershipSync(store *repositories.Store) *MembershipSync {
	return &MembershipSync{store: store}
}

// HandleBrandEvent applies one event exactly once: the event ID is recorded
// in the same transaction as the change, and a recorded ID is skipped.
func (s *MembershipSync) HandleBrandEvent(ctx context.Context, event events.Incoming) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		fresh, err := tx.Processed.Record(ctx, events.GroupMembers, event.ID, time.Now().UTC())
		if err != nil || !fresh {
			return err
		}
		switch event.Type {
		case events.TypeBrandCreated:
			var data events.BrandData
			if err := json.Unmarshal(event.Data, &data); err != nil || data.BrandID == uuid.Nil || data.OwnerID == uuid.Nil {
				return fmt.Errorf("%w: brand or owner ID is missing", events.ErrMalformed)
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

// removeBrand deletes the brand's memberships and projects, announcing each
// removed project.
func removeBrand(ctx context.Context, tx *repositories.Store, brandID uuid.UUID) error {
	if err := tx.Members.DeleteAllForBrand(ctx, brandID); err != nil {
		return err
	}
	removed, err := tx.Projects.DeleteAllForBrand(ctx, brandID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for i := range removed {
		if err := emit(ctx, tx, events.TypeProjectDeleted, &removed[i], now); err != nil {
			return err
		}
	}
	return nil
}
