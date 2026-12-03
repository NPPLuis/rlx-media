package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/repositories"
)

const (
	// VersionWindow is how long one person's saves keep updating the same
	// version. The editor autosaves about once a second, and a history with
	// a row per second would be useless to read.
	VersionWindow = 10 * time.Minute
	// MaxVersions is how many versions a design keeps; older ones are
	// deleted as new ones are made.
	MaxVersions = 50
)

// ListVersions returns one page of a design's versions, newest first. Any
// member of its brand may.
func (s *DesignService) ListVersions(ctx context.Context, caller Caller, designID uuid.UUID, page repositories.Page) ([]models.DesignVersion, int64, error) {
	if _, err := s.Get(ctx, caller, designID); err != nil {
		return nil, 0, err
	}
	return s.store.Versions.List(ctx, designID, page)
}

// GetVersion returns one version of a design with its document. Any member
// of its brand may.
func (s *DesignService) GetVersion(ctx context.Context, caller Caller, designID, versionID uuid.UUID) (*models.DesignVersion, error) {
	if _, err := s.Get(ctx, caller, designID); err != nil {
		return nil, err
	}
	v, err := s.store.Versions.Find(ctx, designID, versionID)
	if err != nil {
		return nil, versionErr(err)
	}
	return v, nil
}

// Restore makes an earlier version's size and document the design's current
// ones, as a save on top of expected. The name is left alone. The restore is
// a new version of its own, so it can be undone by restoring the one before.
// Editors and owners may.
func (s *DesignService) Restore(ctx context.Context, caller Caller, designID, versionID uuid.UUID, expected int) (*models.Design, error) {
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		design, err := tx.Designs.FindForUpdate(ctx, designID)
		if err != nil {
			return designErr(err)
		}
		if _, err := access(ctx, tx, caller, design.BrandID, models.RoleEditor, ErrDesignNotFound); err != nil {
			return err
		}
		v, err := tx.Versions.Find(ctx, designID, versionID)
		if err != nil {
			return versionErr(err)
		}
		if design.Version != expected {
			return ErrVersionConflict
		}
		before := *design
		changed, err := applyUpdate(design, DesignUpdate{Width: &v.Width, Height: &v.Height, Document: &v.Document})
		if err != nil || !changed {
			return err
		}
		return save(ctx, tx, caller, &before, design, &v.Version)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Designs.Find(ctx, designID)
}

// save writes a changed design on top of the state in before, emits
// design.updated and records the new state in the history.
func save(ctx context.Context, tx *repositories.Store, caller Caller, before, design *models.Design, restoredFrom *int) error {
	design.Version = before.Version + 1
	design.UpdatedBy = caller.ID
	design.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)
	if err := tx.Designs.SaveIfVersion(ctx, design, before.Version); err != nil {
		if errors.Is(err, repositories.ErrStale) {
			return ErrVersionConflict
		}
		return err
	}
	if err := recordVersion(ctx, tx, before, design, restoredFrom); err != nil {
		return err
	}
	return emit(ctx, tx, events.TypeDesignUpdated, design, design.UpdatedAt)
}

// recordVersion keeps the history in step with a save that turned before
// into design. A design saved before the history existed has no versions;
// its state before the save is recorded first, so it can be restored.
func recordVersion(ctx context.Context, tx *repositories.Store, before, design *models.Design, restoredFrom *int) error {
	latest, err := tx.Versions.Latest(ctx, design.ID)
	switch {
	case errors.Is(err, repositories.ErrNotFound):
		latest = nil
		if err := createVersion(ctx, tx, before, before.UpdatedBy, nil); err != nil {
			return err
		}
	case err != nil:
		return err
	}
	if restoredFrom == nil && latest != nil && extends(latest, design.UpdatedBy, design.UpdatedAt, design.Version) {
		latest.Version = design.Version
		latest.Width = design.Width
		latest.Height = design.Height
		latest.Document = design.Document
		latest.SavedAt = design.UpdatedAt
		return tx.Versions.Overwrite(ctx, latest)
	}
	if err := createVersion(ctx, tx, design, design.UpdatedBy, restoredFrom); err != nil {
		return err
	}
	return tx.Versions.Prune(ctx, design.ID, MaxVersions)
}

// extends reports whether a save by savedBy at the given time, producing
// version, belongs to the latest version rather than starting a new one: the
// same person, within VersionWindow of the version's first save, straight
// after it, and the latest one is not a restore (which stays on its own so it
// is easy to find).
func extends(latest *models.DesignVersion, savedBy uuid.UUID, at time.Time, version int) bool {
	return latest.RestoredFrom == nil &&
		latest.SavedBy == savedBy &&
		latest.Version == version-1 &&
		at.Sub(latest.CreatedAt) < VersionWindow
}

func createVersion(ctx context.Context, tx *repositories.Store, design *models.Design, savedBy uuid.UUID, restoredFrom *int) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	return tx.Versions.Create(ctx, &models.DesignVersion{
		ID:           id,
		DesignID:     design.ID,
		Version:      design.Version,
		Width:        design.Width,
		Height:       design.Height,
		Document:     design.Document,
		SavedBy:      savedBy,
		RestoredFrom: restoredFrom,
		CreatedAt:    design.UpdatedAt,
		SavedAt:      design.UpdatedAt,
	})
}

func versionErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrVersionNotFound
	}
	return err
}
