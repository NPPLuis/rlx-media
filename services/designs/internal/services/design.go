package services

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/repositories"
)

// DesignInput is a new design.
type DesignInput struct {
	Name     string
	Width    int
	Height   int
	Document json.RawMessage // nil means an empty document
	// TemplateID names the gallery template the design is copied from.
	TemplateID *uuid.UUID
}

// DesignUpdate changes only the fields that are set. Version is the version
// the client last saw; the change is refused if the design moved on since.
type DesignUpdate struct {
	Version  int
	Name     *string
	Width    *int
	Height   *int
	Document *json.RawMessage
}

// DesignService manages the designs of the brands.
type DesignService struct {
	store *repositories.Store
}

// NewDesignService builds the service.
func NewDesignService(store *repositories.Store) *DesignService {
	return &DesignService{store: store}
}

// List returns one page of a brand's designs. Any member may.
func (s *DesignService) List(ctx context.Context, caller Caller, brandID uuid.UUID, filter repositories.DesignFilter) ([]models.Design, int64, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer, ErrBrandNotFound); err != nil {
		return nil, 0, err
	}
	return s.store.Designs.List(ctx, brandID, filter)
}

// Create makes a design for the brand. Editors and owners may.
func (s *DesignService) Create(ctx context.Context, caller Caller, brandID uuid.UUID, in DesignInput) (*models.Design, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	document := in.Document
	if len(document) == 0 {
		document = json.RawMessage("{}")
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	design := &models.Design{
		ID:         id,
		BrandID:    brandID,
		Name:       strings.TrimSpace(in.Name),
		Width:      in.Width,
		Height:     in.Height,
		Document:   document,
		Version:    1,
		TemplateID: in.TemplateID,
		CreatedBy:  caller.ID,
		UpdatedBy:  caller.ID,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := access(ctx, tx, caller, brandID, models.RoleEditor, ErrBrandNotFound); err != nil {
			return err
		}
		if err := tx.Designs.Create(ctx, design); err != nil {
			return err
		}
		return emit(ctx, tx, events.TypeDesignCreated, design, now)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Designs.Find(ctx, id)
}

// Get returns a design. Any member of its brand may.
func (s *DesignService) Get(ctx context.Context, caller Caller, id uuid.UUID) (*models.Design, error) {
	design, err := s.store.Designs.Find(ctx, id)
	if err != nil {
		return nil, designErr(err)
	}
	if _, err := access(ctx, s.store, caller, design.BrandID, models.RoleViewer, ErrDesignNotFound); err != nil {
		return nil, err
	}
	return design, nil
}

// Update applies a change made on top of in.Version. Editors and owners may.
// A change that leaves the design as it was keeps its version and emits
// nothing, so an autosave of unchanged content is free.
func (s *DesignService) Update(ctx context.Context, caller Caller, id uuid.UUID, in DesignUpdate) (*models.Design, error) {
	var design *models.Design
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		var err error
		if design, err = tx.Designs.FindForUpdate(ctx, id); err != nil {
			return designErr(err)
		}
		if _, err := access(ctx, tx, caller, design.BrandID, models.RoleEditor, ErrDesignNotFound); err != nil {
			return err
		}
		if design.Version != in.Version {
			return ErrVersionConflict
		}
		changed, err := applyUpdate(design, in)
		if err != nil || !changed {
			return err
		}
		design.Version++
		design.UpdatedBy = caller.ID
		design.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)
		if err := tx.Designs.SaveIfVersion(ctx, design, in.Version); err != nil {
			if errors.Is(err, repositories.ErrStale) {
				return ErrVersionConflict
			}
			return err
		}
		return emit(ctx, tx, events.TypeDesignUpdated, design, design.UpdatedAt)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Designs.Find(ctx, id)
}

// Delete removes a design. Editors and owners may.
func (s *DesignService) Delete(ctx context.Context, caller Caller, id uuid.UUID) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		design, err := tx.Designs.FindForUpdate(ctx, id)
		if err != nil {
			return designErr(err)
		}
		if _, err := access(ctx, tx, caller, design.BrandID, models.RoleEditor, ErrDesignNotFound); err != nil {
			return err
		}
		if err := tx.Designs.Delete(ctx, id); err != nil {
			return designErr(err)
		}
		return emit(ctx, tx, events.TypeDesignDeleted, design, time.Now().UTC())
	})
}

// applyUpdate writes the set fields onto the design and reports whether
// anything changed.
func applyUpdate(design *models.Design, in DesignUpdate) (bool, error) {
	changed := false
	if in.Name != nil {
		if name := strings.TrimSpace(*in.Name); name != design.Name {
			design.Name = name
			changed = true
		}
	}
	if in.Width != nil && *in.Width != design.Width {
		design.Width = *in.Width
		changed = true
	}
	if in.Height != nil && *in.Height != design.Height {
		design.Height = *in.Height
		changed = true
	}
	if in.Document != nil {
		same, err := sameJSON(design.Document, *in.Document)
		if err != nil {
			return false, err
		}
		if !same {
			design.Document = *in.Document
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

func emit(ctx context.Context, tx *repositories.Store, eventType string, design *models.Design, at time.Time) error {
	event, err := events.DesignChanged(eventType, design, at)
	if err != nil {
		return err
	}
	return tx.Outbox.Create(ctx, event)
}

func designErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrDesignNotFound
	}
	return err
}
