package services

import (
	"context"
	"errors"
	"io"
	"os"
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
	return s.store.Resources.List(ctx, brandID, filter)
}

// Upload stores a file of any type. Editors and owners may. The file is
// written first and removed again if the database change fails.
func (s *ResourceService) Upload(ctx context.Context, caller Caller, brandID uuid.UUID, filename string, content io.Reader) (*repositories.ResourceRow, error) {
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
		UploadedBy:  caller.ID,
		CreatedAt:   time.Now().UTC().Truncate(time.Microsecond),
	}
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		// The role may have changed while the file was uploading.
		if _, err := access(ctx, tx, caller, brandID, models.RoleEditor); err != nil {
			return err
		}
		if err := tx.Resources.Create(ctx, resource); err != nil {
			return err
		}
		if err := touchBrand(ctx, tx, brandID, resource.CreatedAt); err != nil {
			return err
		}
		return emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.ResourceAdded(resource, resource.CreatedAt)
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
