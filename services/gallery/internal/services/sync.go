package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/repositories"
)

// EventSync applies the account, brand and design events: it keeps the
// local copies of accounts, brands, memberships and designs, counts copies
// of templates, and removes what a deleted account or brand leaves behind.
type EventSync struct {
	store *repositories.Store
}

// NewEventSync builds the handler for the consumed topics.
func NewEventSync(store *repositories.Store) *EventSync {
	return &EventSync{store: store}
}

// HandleEvent applies one event exactly once: the event ID is recorded in
// the same transaction as the change, and a recorded ID is skipped.
func (s *EventSync) HandleEvent(ctx context.Context, topic string, event events.Incoming) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		fresh, err := tx.Processed.Record(ctx, event.ID, time.Now().UTC())
		if err != nil || !fresh {
			return err
		}
		switch topic {
		case events.TopicUsers:
			return applyUserEvent(ctx, tx, event)
		case events.TopicBrands:
			return applyBrandEvent(ctx, tx, event)
		case events.TopicDesigns:
			return applyDesignEvent(ctx, tx, event)
		}
		return nil
	})
}

func applyUserEvent(ctx context.Context, tx *repositories.Store, event events.Incoming) error {
	switch event.Type {
	case events.TypeUserRegistered, events.TypeUserUpdated:
		var data events.UserData
		if err := json.Unmarshal(event.Data, &data); err != nil || data.ID == uuid.Nil {
			return fmt.Errorf("%w: account data is missing", events.ErrMalformed)
		}
		return tx.Users.Upsert(ctx, &models.User{
			ID:        data.ID,
			Name:      data.Name,
			AvatarURL: data.AvatarURL,
			UpdatedAt: data.UpdatedAt.UTC(),
		})
	case events.TypeUserDeleted:
		var data events.UserDeletedData
		if err := json.Unmarshal(event.Data, &data); err != nil || data.ID == uuid.Nil {
			return fmt.Errorf("%w: account ID is missing", events.ErrMalformed)
		}
		return removeAccount(ctx, tx, data.ID)
	}
	// Other event types carry nothing this service needs.
	return nil
}

// removeAccount deletes the account's templates and likes and its copy.
// Its brand memberships go with the brand events the brands service sends.
func removeAccount(ctx context.Context, tx *repositories.Store, userID uuid.UUID) error {
	now := time.Now().UTC()
	removed, err := tx.Templates.DeleteForAuthor(ctx, userID)
	if err != nil {
		return err
	}
	for i := range removed {
		if err := emitTemplate(ctx, tx, events.TypeTemplateDeleted, &removed[i], now); err != nil {
			return err
		}
	}
	liked, err := tx.Likes.DeleteForUser(ctx, userID)
	if err != nil {
		return err
	}
	for _, id := range liked {
		count, err := tx.Templates.AddLikes(ctx, id, -1)
		if err != nil {
			return err
		}
		event, err := events.LikeChanged(events.TypeTemplateUnliked, id, userID, count, now)
		if err != nil {
			return err
		}
		if err := tx.Outbox.Create(ctx, event); err != nil {
			return err
		}
	}
	return tx.Users.Delete(ctx, userID)
}

func applyBrandEvent(ctx context.Context, tx *repositories.Store, event events.Incoming) error {
	switch event.Type {
	case events.TypeBrandCreated, events.TypeBrandUpdated:
		var data events.BrandData
		if err := json.Unmarshal(event.Data, &data); err != nil || data.BrandID == uuid.Nil {
			return fmt.Errorf("%w: brand ID is missing", events.ErrMalformed)
		}
		if err := tx.Brands.Upsert(ctx, &models.Brand{
			ID:        data.BrandID,
			Name:      data.Name,
			Colors:    data.Colors,
			UpdatedAt: data.UpdatedAt.UTC(),
		}); err != nil {
			return err
		}
		if event.Type == events.TypeBrandUpdated {
			return nil
		}
		if data.OwnerID == uuid.Nil {
			return fmt.Errorf("%w: owner ID is missing", events.ErrMalformed)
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
	return nil
}

func collaborator(event events.Incoming) (events.CollaboratorData, error) {
	var data events.CollaboratorData
	if err := json.Unmarshal(event.Data, &data); err != nil || data.BrandID == uuid.Nil || data.UserID == uuid.Nil {
		return data, fmt.Errorf("%w: brand or user ID is missing", events.ErrMalformed)
	}
	return data, nil
}

// removeBrand deletes the brand's copy, memberships, designs and templates,
// announcing each removed template.
func removeBrand(ctx context.Context, tx *repositories.Store, brandID uuid.UUID) error {
	if err := tx.Members.DeleteAllForBrand(ctx, brandID); err != nil {
		return err
	}
	if err := tx.Designs.DeleteAllForBrand(ctx, brandID); err != nil {
		return err
	}
	if err := tx.Brands.Delete(ctx, brandID); err != nil {
		return err
	}
	removed, err := tx.Templates.DeleteForBrand(ctx, brandID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for i := range removed {
		if err := emitTemplate(ctx, tx, events.TypeTemplateDeleted, &removed[i], now); err != nil {
			return err
		}
	}
	return nil
}

func applyDesignEvent(ctx context.Context, tx *repositories.Store, event events.Incoming) error {
	var data events.DesignData
	if err := json.Unmarshal(event.Data, &data); err != nil || data.ID == uuid.Nil {
		return fmt.Errorf("%w: design ID is missing", events.ErrMalformed)
	}
	switch event.Type {
	case events.TypeDesignCreated, events.TypeDesignUpdated:
		if data.BrandID == uuid.Nil {
			return fmt.Errorf("%w: brand ID is missing", events.ErrMalformed)
		}
		if err := tx.Designs.Upsert(ctx, &models.Design{ID: data.ID, BrandID: data.BrandID}); err != nil {
			return err
		}
		if event.Type == events.TypeDesignCreated && data.TemplateID != nil {
			return countCopy(ctx, tx, data, event.OccurredAt)
		}
		return nil
	case events.TypeDesignDeleted:
		if err := tx.Designs.Delete(ctx, data.ID); err != nil {
			return err
		}
		return tx.Templates.ClearDesign(ctx, data.ID)
	}
	return nil
}

// countCopy records a design made from a template. A template that does not
// exist (any more) is not counted.
func countCopy(ctx context.Context, tx *repositories.Store, data events.DesignData, at time.Time) error {
	exists, err := tx.Templates.Exists(ctx, *data.TemplateID)
	if err != nil || !exists {
		return err
	}
	if at.IsZero() {
		at = time.Now()
	}
	added, err := tx.Copies.Add(ctx, &models.TemplateCopy{
		DesignID:   data.ID,
		TemplateID: *data.TemplateID,
		UserID:     data.CreatedBy,
		CreatedAt:  at.UTC(),
	})
	if err != nil || !added {
		return err
	}
	_, err = tx.Templates.AddCopies(ctx, *data.TemplateID, 1)
	return err
}
