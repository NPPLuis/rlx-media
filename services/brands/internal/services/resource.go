package services

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/media"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/storage"
)

// MediaReader looks inside uploaded media files. *media.Tools implements it
// with FFprobe and FFmpeg.
type MediaReader interface {
	Probe(ctx context.Context, path string) (*media.Info, error)
	Thumbnail(ctx context.Context, path string, at time.Duration) ([]byte, error)
}

// maxThumbnailBytes bounds a thumbnail; a 320 pixel wide JPEG is far smaller.
const maxThumbnailBytes = 2 << 20

// ResourceService manages the files of a brand.
type ResourceService struct {
	store          *repositories.Store
	files          *storage.Files
	media          MediaReader
	maxUploadBytes int64
}

// NewResourceService builds the service. Files larger than maxUploadBytes
// are rejected.
func NewResourceService(store *repositories.Store, files *storage.Files, media MediaReader, maxUploadBytes int64) *ResourceService {
	return &ResourceService{store: store, files: files, media: media, maxUploadBytes: maxUploadBytes}
}

// List returns the brand's files. Any member may.
func (s *ResourceService) List(ctx context.Context, caller Caller, brandID uuid.UUID, filter repositories.ResourceFilter) ([]repositories.ResourceRow, int64, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer); err != nil {
		return nil, 0, err
	}
	if !filter.Folder.All && filter.Folder.ID != nil {
		if _, err := s.store.Folders.Find(ctx, brandID, *filter.Folder.ID); err != nil {
			return nil, 0, folderErr(err)
		}
	}
	return s.store.Resources.List(ctx, brandID, filter)
}

// Tags returns the brand's tags with the number of files carrying each. Any
// member may.
func (s *ResourceService) Tags(ctx context.Context, caller Caller, brandID uuid.UUID, filter repositories.TagFilter) ([]repositories.TagCount, int64, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer); err != nil {
		return nil, 0, err
	}
	return s.store.Resources.ListTags(ctx, brandID, filter)
}

// ResourceUpdate holds the fields to change; nil leaves a field as it is.
type ResourceUpdate struct {
	Name *string
	// Folder moves the file: an invalid NullUUID moves it to the top.
	Folder *uuid.NullUUID
}

// Update renames a file or moves it to another folder. Editors and owners
// may.
func (s *ResourceService) Update(ctx context.Context, caller Caller, brandID, id uuid.UUID, update ResourceUpdate) (*repositories.ResourceRow, error) {
	var name string
	if update.Name != nil {
		var ok bool
		if name, ok = CleanResourceName(*update.Name); !ok {
			return nil, ErrInvalidName
		}
	}
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		brand, err := lockLibrary(ctx, tx, caller, brandID)
		if err != nil {
			return err
		}
		resource, err := tx.Resources.Find(ctx, brandID, id)
		if err != nil {
			return resourceErr(err)
		}
		changed := false
		if update.Name != nil && name != resource.Name {
			resource.Name = name
			changed = true
		}
		if update.Folder != nil {
			var folder *uuid.UUID
			if update.Folder.Valid {
				target := update.Folder.UUID
				if _, err := tx.Folders.Find(ctx, brandID, target); err != nil {
					return folderErr(err)
				}
				folder = &target
			}
			if !sameFolder(folder, resource.FolderID) {
				resource.FolderID = folder
				changed = true
			}
		}
		if !changed {
			return nil
		}
		if err := tx.Resources.Save(ctx, resource); err != nil {
			return err
		}
		return s.changed(ctx, tx, brand, resource)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Resources.FindRow(ctx, brandID, id)
}

// AddTag puts a tag on a file. Adding a tag the file already has changes
// nothing. Editors and owners may.
func (s *ResourceService) AddTag(ctx context.Context, caller Caller, brandID, id uuid.UUID, raw string) (*repositories.ResourceRow, error) {
	tag, ok := NormalizeTag(raw)
	if !ok {
		return nil, ErrInvalidTag
	}
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		brand, err := lockLibrary(ctx, tx, caller, brandID)
		if err != nil {
			return err
		}
		resource, err := tx.Resources.Find(ctx, brandID, id)
		if err != nil {
			return resourceErr(err)
		}
		tags, err := tx.Resources.Tags(ctx, id)
		if err != nil {
			return err
		}
		if slices.Contains(tags, tag) {
			return nil
		}
		if len(tags) >= MaxTagsPerResource {
			return ErrTooManyTags
		}
		now := time.Now().UTC().Truncate(time.Microsecond)
		if err := tx.Resources.AddTag(ctx, &models.ResourceTag{ResourceID: id, BrandID: brandID, Tag: tag, CreatedAt: now}); err != nil {
			return err
		}
		return s.changed(ctx, tx, brand, resource)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Resources.FindRow(ctx, brandID, id)
}

// RemoveTag takes a tag off a file. Editors and owners may.
func (s *ResourceService) RemoveTag(ctx context.Context, caller Caller, brandID, id uuid.UUID, raw string) (*repositories.ResourceRow, error) {
	tag, ok := NormalizeTag(raw)
	if !ok {
		return nil, ErrTagNotFound
	}
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		brand, err := lockLibrary(ctx, tx, caller, brandID)
		if err != nil {
			return err
		}
		resource, err := tx.Resources.Find(ctx, brandID, id)
		if err != nil {
			return resourceErr(err)
		}
		if err := tx.Resources.RemoveTag(ctx, id, tag); err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return ErrTagNotFound
			}
			return err
		}
		return s.changed(ctx, tx, brand, resource)
	})
	if err != nil {
		return nil, err
	}
	return s.store.Resources.FindRow(ctx, brandID, id)
}

// changed marks the brand updated and announces the file as it now is.
func (s *ResourceService) changed(ctx context.Context, tx *repositories.Store, brand *models.Brand, resource *models.Resource) error {
	now := time.Now().UTC().Truncate(time.Microsecond)
	if err := markUpdated(ctx, tx, brand, now); err != nil {
		return err
	}
	tags, err := tx.Resources.Tags(ctx, resource.ID)
	if err != nil {
		return err
	}
	return emit(ctx, tx, func() (*models.OutboxEvent, error) {
		return events.ResourceChanged(events.TypeResourceUpdated, resource, tags, now)
	})
}

// Upload stores a file of any type in folder, or at the top of the library
// when folder is nil. Editors and owners may. The file is written first and
// removed again if the database change fails.
func (s *ResourceService) Upload(ctx context.Context, caller Caller, brandID uuid.UUID, folder *uuid.UUID, filename string, content io.Reader) (*repositories.ResourceRow, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleEditor); err != nil {
		return nil, err
	}
	saved, err := saveUpload(s.files, content, s.maxUploadBytes)
	if err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		s.files.Remove(saved.Key)
		return nil, err
	}
	name := SanitizeFilename(filename)
	resource := &models.Resource{
		ID:          id,
		BrandID:     brandID,
		Name:        name,
		ContentType: SniffContentType(saved.Head, name),
		SizeBytes:   saved.Size,
		StorageKey:  saved.Key,
		FolderID:    folder,
		UploadedBy:  caller.ID,
	}
	if err := s.inspect(ctx, resource); err != nil {
		s.files.Remove(saved.Key)
		return nil, err
	}
	stored := []string{saved.Key}
	if resource.ThumbnailKey != nil {
		stored = append(stored, *resource.ThumbnailKey)
	}
	resource.CreatedAt = time.Now().UTC().Truncate(time.Microsecond)
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		// The role may have changed while the file was uploading.
		if _, err := access(ctx, tx, caller, brandID, models.RoleEditor); err != nil {
			return err
		}
		if folder != nil {
			// Library changes lock the brand first; taking the lock before
			// the check keeps the folder from being deleted in between.
			if _, err := tx.Brands.FindForUpdate(ctx, brandID); err != nil {
				return brandErr(err)
			}
			if _, err := tx.Folders.Find(ctx, brandID, *folder); err != nil {
				return folderErr(err)
			}
		}
		if err := tx.Resources.Create(ctx, resource); err != nil {
			return err
		}
		if err := touchBrand(ctx, tx, brandID, resource.CreatedAt); err != nil {
			return err
		}
		return emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.ResourceChanged(events.TypeResourceAdded, resource, nil, resource.CreatedAt)
		})
	})
	if err != nil {
		s.files.Remove(stored...)
		return nil, err
	}
	return s.store.Resources.FindRow(ctx, brandID, id)
}

// inspect fills in what FFprobe finds in a video, audio or raster image
// file and stores a thumbnail of a video. A video or audio file FFprobe
// cannot read, or one without any duration, is refused; an image it cannot
// read is kept without a size, since images are useful without one.
func (s *ResourceService) inspect(ctx context.Context, resource *models.Resource) error {
	kind := repositories.ResourceKind(resource.ContentType)
	isMedia := kind == repositories.KindVideo || kind == repositories.KindAudio
	if !isMedia && (kind != repositories.KindImage || resource.ContentType == "image/svg+xml") {
		return nil
	}
	path, err := s.files.Path(resource.StorageKey)
	if err != nil {
		return err
	}
	info, err := s.media.Probe(ctx, path)
	if err != nil {
		if !errors.Is(err, media.ErrUnreadable) {
			slog.Warn("could not probe an upload", "resource", resource.ID, "error", err)
		}
		if isMedia {
			return ErrUnreadableMedia
		}
		return nil
	}
	if !isMedia {
		if info.HasVideo {
			resource.Width, resource.Height = &info.Width, &info.Height
		}
		return nil
	}
	if info.Duration <= 0 || !info.HasVideo && !info.HasAudio {
		return ErrUnreadableMedia
	}
	ms := info.Duration.Milliseconds()
	resource.DurationMS = &ms
	resource.HasVideo, resource.HasAudio = &info.HasVideo, &info.HasAudio
	if !info.HasVideo {
		return nil
	}
	resource.Width, resource.Height = &info.Width, &info.Height
	// A missing thumbnail only means the library shows an icon instead.
	jpeg, err := s.media.Thumbnail(ctx, path, media.ThumbnailAt(info.Duration))
	if err != nil {
		slog.Warn("could not draw a thumbnail", "resource", resource.ID, "error", err)
		return nil
	}
	thumb, err := s.files.Save(bytes.NewReader(jpeg), maxThumbnailBytes)
	if err != nil {
		slog.Warn("could not store a thumbnail", "resource", resource.ID, "error", err)
		return nil
	}
	resource.ThumbnailKey = &thumb.Key
	return nil
}

// probeBatch is how many files ProbeExisting reads from the database at a time.
const probeBatch = 100

// ProbeExisting looks inside the stored files FFprobe has not described yet,
// most of all those uploaded before the service probed media, and announces
// what it finds with brand.resource_updated. Without it the video service
// never learns their size or length and leaves them off its timelines. A file
// that still cannot be read stays as it is. It returns how many files gained
// details.
func (s *ResourceService) ProbeExisting(ctx context.Context) (int, error) {
	updated := 0
	after := uuid.Nil
	for {
		batch, err := s.store.Resources.Unprobed(ctx, after, probeBatch)
		if err != nil {
			return updated, err
		}
		for i := range batch {
			if err := ctx.Err(); err != nil {
				return updated, err
			}
			after = batch[i].ID
			ok, err := s.probeExisting(ctx, &batch[i])
			if err != nil {
				return updated, err
			}
			if ok {
				updated++
			}
		}
		if len(batch) < probeBatch {
			return updated, nil
		}
	}
}

// probeExisting probes one stored file and saves what it finds. False when
// there was nothing to learn or the file is gone.
func (s *ResourceService) probeExisting(ctx context.Context, found *models.Resource) (bool, error) {
	probed := *found
	if err := s.inspect(ctx, &probed); err != nil {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		// One bad file must not hold up the others.
		if !errors.Is(err, ErrUnreadableMedia) {
			slog.Warn("could not probe a stored file", "resource", found.ID, "error", err)
		}
		return false, nil
	}
	if probed.DurationMS == nil && probed.Width == nil {
		return false, nil
	}
	// inspect stores a new thumbnail for a video; it stays only if the save
	// below keeps it.
	thumbnail := probed.ThumbnailKey
	if thumbnail == found.ThumbnailKey {
		thumbnail = nil
	}
	kept := false
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		// Library changes lock the brand first, so the file cannot be
		// deleted between the read and the write.
		if _, err := tx.Brands.FindForUpdate(ctx, found.BrandID); err != nil {
			return err
		}
		current, err := tx.Resources.Find(ctx, found.BrandID, found.ID)
		if err != nil {
			return err
		}
		current.DurationMS, current.Width, current.Height = probed.DurationMS, probed.Width, probed.Height
		current.HasVideo, current.HasAudio = probed.HasVideo, probed.HasAudio
		if current.ThumbnailKey == nil && thumbnail != nil {
			current.ThumbnailKey, kept = thumbnail, true
		}
		if err := tx.Resources.Save(ctx, current); err != nil {
			return err
		}
		tags, err := tx.Resources.Tags(ctx, current.ID)
		if err != nil {
			return err
		}
		return emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.ResourceChanged(events.TypeResourceUpdated, current, tags, time.Now().UTC().Truncate(time.Microsecond))
		})
	})
	if thumbnail != nil && (err != nil || !kept) {
		s.files.Remove(*thumbnail)
	}
	if errors.Is(err, repositories.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// OpenThumbnail returns the thumbnail of a video for download. The caller
// closes it.
func (s *ResourceService) OpenThumbnail(ctx context.Context, caller Caller, brandID, id uuid.UUID) (*os.File, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer); err != nil {
		return nil, err
	}
	resource, err := s.store.Resources.Find(ctx, brandID, id)
	if err != nil {
		return nil, resourceErr(err)
	}
	if resource.ThumbnailKey == nil {
		return nil, ErrThumbnailNotFound
	}
	file, err := s.files.Open(*resource.ThumbnailKey)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrThumbnailNotFound
	}
	return file, err
}

// Open returns a file for download with its record. The caller closes it.
func (s *ResourceService) Open(ctx context.Context, caller Caller, brandID, id uuid.UUID) (*os.File, *models.Resource, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer); err != nil {
		return nil, nil, err
	}
	resource, err := s.store.Resources.Find(ctx, brandID, id)
	if err != nil {
		return nil, nil, resourceErr(err)
	}
	file, err := s.files.Open(resource.StorageKey)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil, ErrResourceNotFound
	}
	return file, resource, err
}

// Delete removes a file. Editors and owners may.
func (s *ResourceService) Delete(ctx context.Context, caller Caller, brandID, id uuid.UUID) error {
	var keys []string
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := access(ctx, tx, caller, brandID, models.RoleEditor); err != nil {
			return err
		}
		resource, err := tx.Resources.Find(ctx, brandID, id)
		if err != nil {
			return resourceErr(err)
		}
		keys = append(keys, resource.StorageKey)
		if resource.ThumbnailKey != nil {
			keys = append(keys, *resource.ThumbnailKey)
		}
		if err := tx.Resources.Delete(ctx, brandID, id); err != nil {
			return resourceErr(err)
		}
		now := time.Now().UTC().Truncate(time.Microsecond)
		if err := touchBrand(ctx, tx, brandID, now); err != nil {
			return err
		}
		return emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.ResourceRemoved(brandID, id, now)
		})
	})
	if err != nil {
		return err
	}
	s.files.Remove(keys...)
	return nil
}

// touchBrand moves the brand's updated_at, so the most recently worked on
// brands list first.
func touchBrand(ctx context.Context, tx *repositories.Store, brandID uuid.UUID, at time.Time) error {
	brand, err := tx.Brands.FindForUpdate(ctx, brandID)
	if err != nil {
		return brandErr(err)
	}
	brand.UpdatedAt = at
	return tx.Brands.Save(ctx, brand)
}

func resourceErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrResourceNotFound
	}
	return err
}
