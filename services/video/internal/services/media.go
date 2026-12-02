package services

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/timeline"
)

// MediaKind tells which kind of media a file of the given content type is:
// models.MediaVideo, models.MediaAudio, models.MediaImage, or "" for a file a
// timeline cannot use. SVG is left out because the export draws raster
// images only.
func MediaKind(contentType string) string {
	t, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return ""
	}
	major, _, _ := strings.Cut(t, "/")
	switch {
	case major == "video":
		return models.MediaVideo
	// The brands service counts Ogg files as sound.
	case major == "audio", t == "application/ogg":
		return models.MediaAudio
	case major == "image" && t != "image/svg+xml":
		return models.MediaImage
	}
	return ""
}

// MediaSync applies the brand events to the local copy of the brands'
// video, audio and image files.
type MediaSync struct {
	store *repositories.Store
}

// NewMediaSync builds the handler for the brands.brands events read by the
// media consumer group.
func NewMediaSync(store *repositories.Store) *MediaSync {
	return &MediaSync{store: store}
}

// HandleBrandEvent applies one event exactly once: the event ID is recorded
// in the same transaction as the change, and a recorded ID is skipped.
func (s *MediaSync) HandleBrandEvent(ctx context.Context, event events.Incoming) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		fresh, err := tx.Processed.Record(ctx, events.GroupMedia, event.ID, time.Now().UTC())
		if err != nil || !fresh {
			return err
		}
		switch event.Type {
		case events.TypeResourceAdded, events.TypeResourceUpdated:
			media, err := mediaFrom(event)
			if err != nil {
				return err
			}
			if media.Kind == "" {
				// Not a file a timeline can use. A content type never
				// changes, but a stale copy must not linger either way.
				return tx.Media.Delete(ctx, media.ResourceID)
			}
			return tx.Media.Upsert(ctx, media)
		case events.TypeResourceRemoved:
			var data events.ResourceRemovedData
			if err := json.Unmarshal(event.Data, &data); err != nil || data.ResourceID == uuid.Nil {
				return fmt.Errorf("%w: resource ID is missing", events.ErrMalformed)
			}
			// An export saved as this file can be saved again.
			if err := tx.Exports.ForgetResource(ctx, data.ResourceID); err != nil {
				return err
			}
			return tx.Media.Delete(ctx, data.ResourceID)
		case events.TypeBrandDeleted:
			var data events.BrandDeletedData
			if err := json.Unmarshal(event.Data, &data); err != nil || data.BrandID == uuid.Nil {
				return fmt.Errorf("%w: brand ID is missing", events.ErrMalformed)
			}
			return tx.Media.DeleteAllForBrand(ctx, data.BrandID)
		}
		// Other event types carry nothing about files.
		return nil
	})
}

// mediaFrom reads the file of a brand.resource_added or _updated event.
func mediaFrom(event events.Incoming) (*models.Media, error) {
	var d events.ResourceData
	if err := json.Unmarshal(event.Data, &d); err != nil || d.BrandID == uuid.Nil || d.ResourceID == uuid.Nil {
		return nil, fmt.Errorf("%w: brand or resource ID is missing", events.ErrMalformed)
	}
	if d.SizeBytes < 0 || (d.DurationMS != nil && *d.DurationMS < 0) ||
		(d.Width != nil && *d.Width <= 0) || (d.Height != nil && *d.Height <= 0) {
		return nil, fmt.Errorf("%w: size or media details out of range", events.ErrMalformed)
	}
	at := event.OccurredAt.UTC()
	if at.IsZero() {
		at = time.Now().UTC()
	}
	return &models.Media{
		ResourceID:   d.ResourceID,
		BrandID:      d.BrandID,
		Name:         d.Name,
		ContentType:  d.ContentType,
		Kind:         MediaKind(d.ContentType),
		SizeBytes:    d.SizeBytes,
		DurationMS:   d.DurationMS,
		Width:        d.Width,
		Height:       d.Height,
		HasVideo:     d.HasVideo,
		HasAudio:     d.HasAudio,
		HasThumbnail: d.HasThumbnail,
		AddedAt:      at,
		UpdatedAt:    at,
	}, nil
}

// MediaService lists the files a brand's timelines can use.
type MediaService struct {
	store *repositories.Store
}

// NewMediaService builds the service.
func NewMediaService(store *repositories.Store) *MediaService {
	return &MediaService{store: store}
}

// List returns one page of the brand's usable media. Any member may.
func (s *MediaService) List(ctx context.Context, caller Caller, brandID uuid.UUID, filter repositories.MediaFilter) ([]models.Media, int64, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer, ErrBrandNotFound); err != nil {
		return nil, 0, err
	}
	return s.store.Media.List(ctx, brandID, filter)
}

// checkSources checks the document's clips against the brand's files.
func checkSources(ctx context.Context, tx *repositories.Store, brandID uuid.UUID, doc *timeline.Document) error {
	found, err := tx.Media.FindForBrand(ctx, brandID, timeline.ResourceIDs(doc))
	if err != nil {
		return err
	}
	sources := make(map[uuid.UUID]timeline.Source, len(found))
	for id, m := range found {
		sources[id] = timeline.Source{
			Kind:       m.Kind,
			DurationMS: m.DurationMS,
			Width:      m.Width,
			Height:     m.Height,
			HasVideo:   m.HasVideo,
			HasAudio:   m.HasAudio,
		}
	}
	if problems := timeline.CheckSources(doc, sources); problems != nil {
		return &DocumentError{Fields: problems}
	}
	return nil
}
