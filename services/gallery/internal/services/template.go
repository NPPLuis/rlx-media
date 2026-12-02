package services

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/repositories"
)

// PublishInput is a design to publish as a template. The document is the
// design's content as the caller read it from the designs service.
type PublishInput struct {
	DesignID    uuid.UUID
	Title       string
	Description string
	Category    string
	Tags        []string
	Width       int
	Height      int
	Document    json.RawMessage
}

// TemplateUpdate changes only the fields that are set. Width, Height and
// Document replace the content together, to publish a newer state of the
// design.
type TemplateUpdate struct {
	Title       *string
	Description *string
	Category    *string
	Tags        *[]string
	Width       *int
	Height      *int
	Document    *json.RawMessage
}

// TemplateView is a template with what a reader needs around it. Brand and
// Author are nil while their events have not arrived.
type TemplateView struct {
	models.Template
	Brand  *models.Brand
	Author *models.User
	// Liked and CanEdit describe the caller; both are false for a visitor.
	Liked   bool
	CanEdit bool
}

// CategoryCount is a category with the number of templates in it.
type CategoryCount struct {
	Name  string
	Count int64
}

// LikeState is a template's likes after a like or unlike.
type LikeState struct {
	Liked      bool
	LikesCount int
}

// Visitor is the caller of a request without a token.
var Visitor = Caller{}

// TemplateService manages the templates of the public gallery.
type TemplateService struct {
	store *repositories.Store
}

// NewTemplateService builds the service.
func NewTemplateService(store *repositories.Store) *TemplateService {
	return &TemplateService{store: store}
}

// Publish makes a template from a design. Editors and owners of the
// design's brand may, once per design.
func (s *TemplateService) Publish(ctx context.Context, caller Caller, in PublishInput) (*TemplateView, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		design, err := tx.Designs.Find(ctx, in.DesignID)
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrDesignNotFound
		}
		if err != nil {
			return err
		}
		if _, err := access(ctx, tx, caller, design.BrandID, models.RoleEditor, ErrDesignNotFound, ErrPublishForbidden); err != nil {
			return err
		}
		if _, err := tx.Templates.IDForDesign(ctx, design.ID); err == nil {
			return ErrAlreadyPublished
		} else if !errors.Is(err, repositories.ErrNotFound) {
			return err
		}
		designID := design.ID
		t := &models.Template{
			ID:          id,
			DesignID:    &designID,
			BrandID:     design.BrandID,
			AuthorID:    caller.ID,
			Type:        models.TypeDesign,
			Category:    in.Category,
			Title:       strings.TrimSpace(in.Title),
			Description: strings.TrimSpace(in.Description),
			Width:       in.Width,
			Height:      in.Height,
			Document:    in.Document,
			PublishedAt: now,
			UpdatedAt:   now,
			Tags:        normalizeTags(in.Tags),
		}
		if err := tx.Templates.Create(ctx, t); err != nil {
			// Two publishes of one design at the same moment.
			if errors.Is(err, repositories.ErrDuplicate) {
				return ErrAlreadyPublished
			}
			return err
		}
		return emitTemplate(ctx, tx, events.TypeTemplatePublished, t, now)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, caller, id)
}

// Get returns a template with its document. Anyone may.
func (s *TemplateService) Get(ctx context.Context, caller Caller, id uuid.UUID) (*TemplateView, error) {
	t, err := s.store.Templates.Find(ctx, id)
	if err != nil {
		return nil, templateErr(err)
	}
	views, err := s.views(ctx, caller, []models.Template{*t})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

// List returns one page of templates, without their documents. Anyone may.
func (s *TemplateService) List(ctx context.Context, caller Caller, filter repositories.TemplateFilter) ([]TemplateView, int64, error) {
	templates, total, err := s.store.Templates.List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	views, err := s.views(ctx, caller, templates)
	return views, total, err
}

// PublishedFrom returns the template published from the design. The caller
// must be a member of the design's brand.
func (s *TemplateService) PublishedFrom(ctx context.Context, caller Caller, designID uuid.UUID) (*TemplateView, error) {
	design, err := s.store.Designs.Find(ctx, designID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrDesignNotFound
	}
	if err != nil {
		return nil, err
	}
	if _, err := access(ctx, s.store, caller, design.BrandID, models.RoleViewer, ErrDesignNotFound, ErrDesignNotFound); err != nil {
		return nil, err
	}
	id, err := s.store.Templates.IDForDesign(ctx, designID)
	if err != nil {
		return nil, templateErr(err)
	}
	return s.Get(ctx, caller, id)
}

// Update changes a template. Its author, the editors and owners of its brand
// and administrators may. A change that leaves it as it was emits nothing.
func (s *TemplateService) Update(ctx context.Context, caller Caller, id uuid.UUID, in TemplateUpdate) (*TemplateView, error) {
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		t, err := tx.Templates.FindForUpdate(ctx, id)
		if err != nil {
			return templateErr(err)
		}
		if ok, err := canManage(ctx, tx, caller, t); err != nil || !ok {
			if err == nil {
				err = ErrForbidden
			}
			return err
		}
		changed, err := applyUpdate(t, in)
		if err != nil || !changed {
			return err
		}
		t.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)
		if err := tx.Templates.Save(ctx, t); err != nil {
			return err
		}
		return emitTemplate(ctx, tx, events.TypeTemplateUpdated, t, t.UpdatedAt)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, caller, id)
}

// Delete removes a template. Whoever may update it may delete it.
func (s *TemplateService) Delete(ctx context.Context, caller Caller, id uuid.UUID) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		t, err := tx.Templates.FindForUpdate(ctx, id)
		if err != nil {
			return templateErr(err)
		}
		if ok, err := canManage(ctx, tx, caller, t); err != nil || !ok {
			if err == nil {
				err = ErrForbidden
			}
			return err
		}
		if err := tx.Templates.Delete(ctx, id); err != nil {
			return templateErr(err)
		}
		return emitTemplate(ctx, tx, events.TypeTemplateDeleted, t, time.Now().UTC())
	})
}

// Like records that the caller likes the template. Liking twice is the same
// as liking once.
func (s *TemplateService) Like(ctx context.Context, caller Caller, id uuid.UUID) (*LikeState, error) {
	return s.setLike(ctx, caller, id, true)
}

// Unlike takes the caller's like back. Unliking a template the caller does
// not like changes nothing.
func (s *TemplateService) Unlike(ctx context.Context, caller Caller, id uuid.UUID) (*LikeState, error) {
	return s.setLike(ctx, caller, id, false)
}

func (s *TemplateService) setLike(ctx context.Context, caller Caller, id uuid.UUID, like bool) (*LikeState, error) {
	var state LikeState
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		// Locking the row keeps the count in step with the likes table.
		t, err := tx.Templates.FindForUpdate(ctx, id)
		if err != nil {
			return templateErr(err)
		}
		now := time.Now().UTC().Truncate(time.Microsecond)
		var changed bool
		if like {
			changed, err = tx.Likes.Add(ctx, &models.TemplateLike{TemplateID: id, UserID: caller.ID, CreatedAt: now})
		} else {
			changed, err = tx.Likes.Remove(ctx, id, caller.ID)
		}
		if err != nil {
			return err
		}
		state = LikeState{Liked: like, LikesCount: t.LikesCount}
		if !changed {
			return nil
		}
		delta, eventType := 1, events.TypeTemplateLiked
		if !like {
			delta, eventType = -1, events.TypeTemplateUnliked
		}
		if state.LikesCount, err = tx.Templates.AddLikes(ctx, id, delta); err != nil {
			return err
		}
		event, err := events.LikeChanged(eventType, id, caller.ID, state.LikesCount, now)
		if err != nil {
			return err
		}
		return tx.Outbox.Create(ctx, event)
	})
	if err != nil {
		return nil, err
	}
	return &state, nil
}

// Categories returns every category with its number of templates, in the
// order of models.Categories.
func (s *TemplateService) Categories(ctx context.Context) ([]CategoryCount, error) {
	counts, err := s.store.Templates.CategoryCounts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]CategoryCount, len(models.Categories))
	for i, name := range models.Categories {
		out[i] = CategoryCount{Name: name, Count: counts[name]}
	}
	return out, nil
}

// Tags returns one page of the tags in use with their counts.
func (s *TemplateService) Tags(ctx context.Context, filter repositories.TagFilter) ([]repositories.TagCount, int64, error) {
	return s.store.Templates.Tags(ctx, filter)
}

// views adds the brand, the author and what the caller may do to each
// template.
func (s *TemplateService) views(ctx context.Context, caller Caller, templates []models.Template) ([]TemplateView, error) {
	var brandIDs, authorIDs, ids []uuid.UUID
	for _, t := range templates {
		ids = append(ids, t.ID)
		if !slices.Contains(brandIDs, t.BrandID) {
			brandIDs = append(brandIDs, t.BrandID)
		}
		if !slices.Contains(authorIDs, t.AuthorID) {
			authorIDs = append(authorIDs, t.AuthorID)
		}
	}
	brands, err := s.store.Brands.FindMany(ctx, brandIDs)
	if err != nil {
		return nil, err
	}
	authors, err := s.store.Users.FindMany(ctx, authorIDs)
	if err != nil {
		return nil, err
	}
	liked := map[uuid.UUID]bool{}
	if caller != Visitor {
		if liked, err = s.store.Likes.LikedAmong(ctx, caller.ID, ids); err != nil {
			return nil, err
		}
	}
	views := make([]TemplateView, len(templates))
	for i := range templates {
		v := TemplateView{Template: templates[i], Liked: liked[templates[i].ID]}
		for j := range brands {
			if brands[j].ID == v.BrandID {
				v.Brand = &brands[j]
			}
		}
		for j := range authors {
			if authors[j].ID == v.AuthorID {
				v.Author = &authors[j]
			}
		}
		if caller != Visitor {
			if v.CanEdit, err = canManage(ctx, s.store, caller, &v.Template); err != nil {
				return nil, err
			}
		}
		views[i] = v
	}
	return views, nil
}

// applyUpdate writes the set fields onto the template and reports whether
// anything changed.
func applyUpdate(t *models.Template, in TemplateUpdate) (bool, error) {
	changed := false
	set := func(dst *string, src *string) {
		if src != nil {
			if v := strings.TrimSpace(*src); v != *dst {
				*dst = v
				changed = true
			}
		}
	}
	set(&t.Title, in.Title)
	set(&t.Description, in.Description)
	set(&t.Category, in.Category)
	if in.Tags != nil {
		if tags := normalizeTags(*in.Tags); !slices.Equal(tags, t.Tags) {
			t.Tags = tags
			changed = true
		}
	}
	if in.Width != nil && *in.Width != t.Width {
		t.Width = *in.Width
		changed = true
	}
	if in.Height != nil && *in.Height != t.Height {
		t.Height = *in.Height
		changed = true
	}
	if in.Document != nil {
		same, err := sameJSON(t.Document, *in.Document)
		if err != nil {
			return false, err
		}
		if !same {
			t.Document = *in.Document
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

func emitTemplate(ctx context.Context, tx *repositories.Store, eventType string, t *models.Template, at time.Time) error {
	event, err := events.TemplateChanged(eventType, t, at)
	if err != nil {
		return err
	}
	return tx.Outbox.Create(ctx, event)
}

func templateErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrTemplateNotFound
	}
	return err
}
