package services

import (
	"context"
	"errors"
	"io"
	"os"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/storage"
)

// ResourceService manages the files of a brand.
type ResourceService struct {
	store          *repositories.Store
	files          *storage.Files
	maxUploadBytes int64
}

// NewResourceService builds the service. Files larger than maxUploadBytes
// are rejected.
func NewResourceService(store *repositories.Store, files *storage.Files, maxUploadBytes int64) *ResourceService {
	return &ResourceService{store: store, files: files, maxUploadBytes: maxUploadBytes}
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
		CreatedAt:   time.Now().UTC().Truncate(time.Microsecond),
	}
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
		s.files.Remove(saved.Key)
		return nil, err
	}
	return s.store.Resources.FindRow(ctx, brandID, id)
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
	var key string
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := access(ctx, tx, caller, brandID, models.RoleEditor); err != nil {
			return err
		}
		resource, err := tx.Resources.Find(ctx, brandID, id)
		if err != nil {
			return resourceErr(err)
		}
		key = resource.StorageKey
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
	s.files.Remove(key)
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
