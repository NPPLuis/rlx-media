package services

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/timeline"
)

// DefaultFPS is the frame rate of a project created without one.
const DefaultFPS = 30

// ProjectInput is a new project.
type ProjectInput struct {
	Name     string
	Width    int
	Height   int
	FPS      int             // 0 means DefaultFPS
	Document json.RawMessage // nil means an empty timeline
}

// ProjectUpdate changes only the fields that are set. Version is the version
// the client last saw; the change is refused if the project moved on since.
type ProjectUpdate struct {
	Version  int
	Name     *string
	Width    *int
	Height   *int
	FPS      *int
	Document *json.RawMessage
}

// ProjectService manages the video projects of the brands.
type ProjectService struct {
	store *repositories.Store
}

// NewProjectService builds the service.
func NewProjectService(store *repositories.Store) *ProjectService {
	return &ProjectService{store: store}
}

// List returns one page of a brand's projects. Any member may.
func (s *ProjectService) List(ctx context.Context, caller Caller, brandID uuid.UUID, filter repositories.ProjectFilter) ([]models.Project, int64, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer, ErrBrandNotFound); err != nil {
		return nil, 0, err
	}
	return s.store.Projects.List(ctx, brandID, filter)
}

// Create makes a project for the brand. Editors and owners may.
func (s *ProjectService) Create(ctx context.Context, caller Caller, brandID uuid.UUID, in ProjectInput) (*models.Project, error) {
	document := in.Document
	if len(document) == 0 {
		document = timeline.Empty
	}
	doc, duration, err := checkDocument(document)
	if err != nil {
		return nil, err
	}
	fps := in.FPS
	if fps == 0 {
		fps = DefaultFPS
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	project := &models.Project{
		ID:        id,
		BrandID:   brandID,
		Name:      strings.TrimSpace(in.Name),
		Width:     in.Width,
		Height:    in.Height,
		FPS:       fps,
		Duration:  duration,
		Document:  document,
		Version:   1,
		CreatedBy: caller.ID,
		UpdatedBy: caller.ID,
		CreatedAt: now,
		UpdatedAt: now,
	}
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := access(ctx, tx, caller, brandID, models.RoleEditor, ErrBrandNotFound); err != nil {
			return err
		}
		if err := checkSources(ctx, tx, brandID, doc); err != nil {
			return err
		}
		if err := tx.Projects.Create(ctx, project); err != nil {
			return err
		}
		return emit(ctx, tx, events.TypeProjectCreated, project, now)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Projects.Find(ctx, id)
}

// Get returns a project. Any member of its brand may.
func (s *ProjectService) Get(ctx context.Context, caller Caller, id uuid.UUID) (*models.Project, error) {
	project, err := s.store.Projects.Find(ctx, id)
	if err != nil {
		return nil, projectErr(err)
	}
	if _, err := access(ctx, s.store, caller, project.BrandID, models.RoleViewer, ErrProjectNotFound); err != nil {
		return nil, err
	}
	return project, nil
}

// Update applies a change made on top of in.Version. Editors and owners may.
// A change that leaves the project as it was keeps its version and emits
// nothing, so an autosave of an unchanged timeline is free.
func (s *ProjectService) Update(ctx context.Context, caller Caller, id uuid.UUID, in ProjectUpdate) (*models.Project, error) {
	var doc *timeline.Document
	var duration int64
	if in.Document != nil {
		var err error
		if doc, duration, err = checkDocument(*in.Document); err != nil {
			return nil, err
		}
	}
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		project, err := tx.Projects.FindForUpdate(ctx, id)
		if err != nil {
			return projectErr(err)
		}
		if _, err := access(ctx, tx, caller, project.BrandID, models.RoleEditor, ErrProjectNotFound); err != nil {
			return err
		}
		if project.Version != in.Version {
			return ErrVersionConflict
		}
		before := project.Document
		changed, err := applyUpdate(project, in, duration)
		if err != nil || !changed {
			return err
		}
		// Only a changed timeline is checked against the files, so a file
		// deleted since the last save does not block a rename or an
		// unchanged autosave.
		if doc != nil {
			same, err := sameJSON(before, *in.Document)
			if err != nil {
				return err
			}
			if !same {
				if err := checkSources(ctx, tx, project.BrandID, doc); err != nil {
					return err
				}
			}
		}
		project.Version++
		project.UpdatedBy = caller.ID
		project.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)
		if err := tx.Projects.SaveIfVersion(ctx, project, in.Version); err != nil {
			if errors.Is(err, repositories.ErrStale) {
				return ErrVersionConflict
			}
			return err
		}
		return emit(ctx, tx, events.TypeProjectUpdated, project, project.UpdatedAt)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Projects.Find(ctx, id)
}

// Delete removes a project. Editors and owners may.
func (s *ProjectService) Delete(ctx context.Context, caller Caller, id uuid.UUID) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		project, err := tx.Projects.FindForUpdate(ctx, id)
		if err != nil {
			return projectErr(err)
		}
		if _, err := access(ctx, tx, caller, project.BrandID, models.RoleEditor, ErrProjectNotFound); err != nil {
			return err
		}
		if err := tx.Projects.Delete(ctx, id); err != nil {
			return projectErr(err)
		}
		return emit(ctx, tx, events.TypeProjectDeleted, project, time.Now().UTC())
	})
}

// checkDocument applies the timeline rules and returns the timeline and its
// length. The files the clips use are checked by checkSources.
func checkDocument(raw json.RawMessage) (*timeline.Document, int64, error) {
	doc, duration, problems := timeline.Parse(raw)
	if problems != nil {
		return nil, 0, &DocumentError{Fields: problems}
	}
	return doc, duration, nil
}

// applyUpdate writes the set fields onto the project and reports whether
// anything changed. duration is the length of in.Document, when set.
func applyUpdate(project *models.Project, in ProjectUpdate, duration int64) (bool, error) {
	changed := false
	if in.Name != nil {
		if name := strings.TrimSpace(*in.Name); name != project.Name {
			project.Name = name
			changed = true
		}
	}
	for _, f := range []struct {
		value *int
		field *int
	}{{in.Width, &project.Width}, {in.Height, &project.Height}, {in.FPS, &project.FPS}} {
		if f.value != nil && *f.value != *f.field {
			*f.field = *f.value
			changed = true
		}
	}
	if in.Document != nil {
		same, err := sameJSON(project.Document, *in.Document)
		if err != nil {
			return false, err
		}
		if !same {
			project.Document = *in.Document
			project.Duration = duration
			changed = true
		}
	}
	return changed, nil
}

// sameJSON compares two JSON values by meaning. PostgreSQL stores jsonb in
// its own formatting, so the bytes of an unchanged document differ.
func sameJSON(a, b json.RawMessage) (bool, error) {
	var va, vb any
	if err := json.Unmarshal(a, &va); err != nil {
		return false, err
	}
	if err := json.Unmarshal(b, &vb); err != nil {
		return false, err
	}
	return reflect.DeepEqual(va, vb), nil
}

func emit(ctx context.Context, tx *repositories.Store, eventType string, project *models.Project, at time.Time) error {
	event, err := events.ProjectChanged(eventType, project, at)
	if err != nil {
		return err
	}
	return tx.Outbox.Create(ctx, event)
}

func projectErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrProjectNotFound
	}
	return err
}
