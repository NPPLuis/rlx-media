package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/storage"
)

// AccountSync applies the auth account events to the local copy of the
// accounts, and removes what a deleted account leaves behind.
type AccountSync struct {
	store *repositories.Store
	files *storage.Files
}

// NewAccountSync builds the handler for the auth.users events.
func NewAccountSync(store *repositories.Store, files *storage.Files) *AccountSync {
	return &AccountSync{store: store, files: files}
}

// HandleUserEvent applies one event exactly once: the event ID is recorded
// in the same transaction as the change, and a recorded ID is skipped.
func (s *AccountSync) HandleUserEvent(ctx context.Context, event events.Incoming) error {
	var orphans []string
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		fresh, err := tx.Processed.Record(ctx, event.ID, time.Now().UTC())
		if err != nil || !fresh {
			return err
		}
		switch event.Type {
		case events.TypeUserRegistered, events.TypeUserUpdated:
			var data events.UserData
			if err := json.Unmarshal(event.Data, &data); err != nil || data.ID == uuid.Nil || data.Email == "" {
				return fmt.Errorf("%w: account data is missing", events.ErrMalformed)
			}
			return tx.Users.Upsert(ctx, &models.User{
				ID:        data.ID,
				Email:     strings.ToLower(strings.TrimSpace(data.Email)),
				Name:      data.Name,
				AvatarURL: data.AvatarURL,
				UpdatedAt: data.UpdatedAt.UTC(),
			})
		case events.TypeUserDeleted:
			var data events.UserDeletedData
			if err := json.Unmarshal(event.Data, &data); err != nil || data.ID == uuid.Nil {
				return fmt.Errorf("%w: account ID is missing", events.ErrMalformed)
			}
			orphans, err = removeAccount(ctx, tx, data.ID)
			return err
		}
		// Other event types carry nothing this service needs.
		return nil
	})
	if err != nil {
		return err
	}
	s.files.Remove(orphans...)
	return nil
}

// removeAccount deletes the brands the account owned and its memberships
// elsewhere. It returns the stored files to remove once the change commits.
func removeAccount(ctx context.Context, tx *repositories.Store, userID uuid.UUID) ([]string, error) {
	now := time.Now().UTC()
	owned, err := tx.Brands.ListOwnedBy(ctx, userID)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(owned))
	for i, b := range owned {
		ids[i] = b.ID
	}
	files, err := tx.Resources.StorageKeys(ctx, ids...)
	if err != nil {
		return nil, err
	}
	for _, b := range owned {
		if b.LogoKey != nil {
			files = append(files, *b.LogoKey)
		}
		if err := tx.Brands.Delete(ctx, b.ID); err != nil {
			return nil, err
		}
		if err := emit(ctx, tx, func() (*models.OutboxEvent, error) { return events.BrandDeleted(b.ID, now) }); err != nil {
			return nil, err
		}
	}

	removed, err := tx.Members.DeleteAllForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range removed {
		member := &removed[i]
		if err := emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.CollaboratorChanged(events.TypeCollaboratorRemoved, member, now)
		}); err != nil {
			return nil, err
		}
	}
	return files, tx.Users.Delete(ctx, userID)
}
