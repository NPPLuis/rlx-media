package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
)

const (
	// VersionWindow is how long one person's saves keep updating the same
	// version. The editor autosaves about once a second, and a history with
	// a row per second would be useless to read.
	VersionWindow = 10 * time.Minute
	// MaxVersions is how many versions a project keeps; older ones are
	// deleted as new ones are made.
	MaxVersions = 50
)

// ListVersions returns one page of a project's versions, newest first. Any
// member of its brand may.
func (s *ProjectService) ListVersions(ctx context.Context, caller Caller, projectID uuid.UUID, page repositories.Page) ([]models.ProjectVersion, int64, error) {
	if _, err := s.Get(ctx, caller, projectID); err != nil {
		return nil, 0, err
	}
	return s.store.Versions.List(ctx, projectID, page)
}

// GetVersion returns one version of a project with its document. Any member
// of its brand may.
func (s *ProjectService) GetVersion(ctx context.Context, caller Caller, projectID, versionID uuid.UUID) (*models.ProjectVersion, error) {
	if _, err := s.Get(ctx, caller, projectID); err != nil {
		return nil, err
	}
	v, err := s.store.Versions.Find(ctx, projectID, versionID)
	if err != nil {
		return nil, versionErr(err)
	}
	return v, nil
}

// Restore makes an earlier version's frame size, frame rate and timeline the
// project's current ones, as a save on top of expected. The name is left
// alone. The timeline goes through the same checks as a save, so a version
// whose clips use files deleted since is refused with a DocumentError. The
// restore is a new version of its own, so it can be undone by restoring the
// one before. Editors and owners may.
func (s *ProjectService) Restore(ctx context.Context, caller Caller, projectID, versionID uuid.UUID, expected int) (*models.Project, error) {
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		project, err := tx.Projects.FindForUpdate(ctx, projectID)
		if err != nil {
			return projectErr(err)
		}
		if _, err := access(ctx, tx, caller, project.BrandID, models.RoleEditor, ErrProjectNotFound); err != nil {
			return err
		}
		v, err := tx.Versions.Find(ctx, projectID, versionID)
		if err != nil {
			return versionErr(err)
		}
		if project.Version != expected {
			return ErrVersionConflict
		}
		doc, duration, err := checkDocument(v.Document)
		if err != nil {
			return err
		}
		before := *project
		changed, err := applyUpdate(project, ProjectUpdate{Width: &v.Width, Height: &v.Height, FPS: &v.FPS, Document: &v.Document}, duration)
		if err != nil || !changed {
			return err
		}
		same, err := sameJSON(before.Document, v.Document)
		if err != nil {
			return err
		}
		if !same {
			if err := checkSources(ctx, tx, project.BrandID, doc); err != nil {
				return err
			}
		}
		return save(ctx, tx, caller, &before, project, &v.Version)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Projects.Find(ctx, projectID)
}

// save writes a changed project on top of the state in before, emits
// project.updated and records the new state in the history.
func save(ctx context.Context, tx *repositories.Store, caller Caller, before, project *models.Project, restoredFrom *int) error {
	project.Version = before.Version + 1
	project.UpdatedBy = caller.ID
	project.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)
	if err := tx.Projects.SaveIfVersion(ctx, project, before.Version); err != nil {
		if errors.Is(err, repositories.ErrStale) {
			return ErrVersionConflict
		}
		return err
	}
	if err := recordVersion(ctx, tx, before, project, restoredFrom); err != nil {
		return err
	}
	return emit(ctx, tx, events.TypeProjectUpdated, project, project.UpdatedAt)
}

// recordVersion keeps the history in step with a save that turned before
// into project. A project saved before the history existed has no versions;
// its state before the save is recorded first, so it can be restored.
func recordVersion(ctx context.Context, tx *repositories.Store, before, project *models.Project, restoredFrom *int) error {
	latest, err := tx.Versions.Latest(ctx, project.ID)
	switch {
	case errors.Is(err, repositories.ErrNotFound):
		latest = nil
		if err := createVersion(ctx, tx, before, before.UpdatedBy, nil); err != nil {
			return err
		}
	case err != nil:
		return err
	}
	if restoredFrom == nil && latest != nil && extends(latest, project.UpdatedBy, project.UpdatedAt, project.Version) {
		latest.Version = project.Version
		latest.Width = project.Width
		latest.Height = project.Height
		latest.FPS = project.FPS
		latest.Duration = project.Duration
		latest.Document = project.Document
		latest.SavedAt = project.UpdatedAt
		return tx.Versions.Overwrite(ctx, latest)
	}
	if err := createVersion(ctx, tx, project, project.UpdatedBy, restoredFrom); err != nil {
		return err
	}
	return tx.Versions.Prune(ctx, project.ID, MaxVersions)
}

// extends reports whether a save by savedBy at the given time, producing
// version, belongs to the latest version rather than starting a new one: the
// same person, within VersionWindow of the version's first save, straight
// after it, and the latest one is not a restore (which stays on its own so it
// is easy to find).
func extends(latest *models.ProjectVersion, savedBy uuid.UUID, at time.Time, version int) bool {
	return latest.RestoredFrom == nil &&
		latest.SavedBy == savedBy &&
		latest.Version == version-1 &&
		at.Sub(latest.CreatedAt) < VersionWindow
}

func createVersion(ctx context.Context, tx *repositories.Store, project *models.Project, savedBy uuid.UUID, restoredFrom *int) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	return tx.Versions.Create(ctx, &models.ProjectVersion{
		ID:           id,
		ProjectID:    project.ID,
		Version:      project.Version,
		Width:        project.Width,
		Height:       project.Height,
		FPS:          project.FPS,
		Duration:     project.Duration,
		Document:     project.Document,
		SavedBy:      savedBy,
		RestoredFrom: restoredFrom,
		CreatedAt:    project.UpdatedAt,
		SavedAt:      project.UpdatedAt,
	})
}

func versionErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrVersionNotFound
	}
	return err
}
