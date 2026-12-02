package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
)

// FolderService manages the folders of a brand's library.
type FolderService struct {
	store *repositories.Store
}

// NewFolderService builds the service.
func NewFolderService(store *repositories.Store) *FolderService {
	return &FolderService{store: store}
}

// FolderDetail is a folder with its path from the top of the library,
// outermost first and ending with the folder itself.
type FolderDetail struct {
	repositories.FolderRow
	Path []models.Folder
}

// FolderUpdate holds the fields to change; nil leaves a field as it is.
type FolderUpdate struct {
	Name *string
	// Parent moves the folder: an invalid NullUUID moves it to the top.
	Parent *uuid.NullUUID
}

// List returns folders of the brand. Any member may.
func (s *FolderService) List(ctx context.Context, caller Caller, brandID uuid.UUID, filter repositories.FolderFilter) ([]repositories.FolderRow, int64, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer); err != nil {
		return nil, 0, err
	}
	if !filter.Parent.All && filter.Parent.ID != nil {
		if _, err := s.store.Folders.Find(ctx, brandID, *filter.Parent.ID); err != nil {
			return nil, 0, folderErr(err)
		}
	}
	return s.store.Folders.List(ctx, brandID, filter)
}

// Get returns one folder with its path. Any member may.
func (s *FolderService) Get(ctx context.Context, caller Caller, brandID, id uuid.UUID) (*FolderDetail, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer); err != nil {
		return nil, err
	}
	return s.detail(ctx, s.store, brandID, id)
}

// Create adds a folder at the top of the library or inside parent. Editors
// and owners may.
func (s *FolderService) Create(ctx context.Context, caller Caller, brandID uuid.UUID, name string, parent *uuid.UUID) (*FolderDetail, error) {
	name, ok := CleanFolderName(name)
	if !ok {
		return nil, ErrInvalidName
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	folder := &models.Folder{
		ID: id, BrandID: brandID, ParentID: parent, Name: name,
		CreatedBy: caller.ID, CreatedAt: now, UpdatedAt: now,
	}
	var out *FolderDetail
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		brand, err := lockLibrary(ctx, tx, caller, brandID)
		if err != nil {
			return err
		}
		if parent != nil {
			if _, err := tx.Folders.Find(ctx, brandID, *parent); err != nil {
				return folderErr(err)
			}
		}
		if err := tx.Folders.Create(ctx, folder); err != nil {
			return folderErr(err)
		}
		if err := markUpdated(ctx, tx, brand, now); err != nil {
			return err
		}
		if err := emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.FolderChanged(events.TypeFolderCreated, folder, now)
		}); err != nil {
			return err
		}
		out, err = s.detail(ctx, tx, brandID, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Update renames or moves a folder. Editors and owners may. A folder cannot
// move into itself or below itself.
func (s *FolderService) Update(ctx context.Context, caller Caller, brandID, id uuid.UUID, update FolderUpdate) (*FolderDetail, error) {
	var name string
	if update.Name != nil {
		var ok bool
		if name, ok = CleanFolderName(*update.Name); !ok {
			return nil, ErrInvalidName
		}
	}
	var out *FolderDetail
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		now := time.Now().UTC().Truncate(time.Microsecond)
		brand, err := lockLibrary(ctx, tx, caller, brandID)
		if err != nil {
			return err
		}
		folder, err := tx.Folders.Find(ctx, brandID, id)
		if err != nil {
			return folderErr(err)
		}
		changed := false
		if update.Name != nil && name != folder.Name {
			folder.Name = name
			changed = true
		}
		if update.Parent != nil {
			var parent *uuid.UUID
			if update.Parent.Valid {
				target := update.Parent.UUID
				// The brand is locked, so no other move can run between this
				// check and the save.
				path, err := tx.Folders.Path(ctx, brandID, target)
				if err != nil {
					return folderErr(err)
				}
				for _, p := range path {
					if p.ID == id {
						return ErrFolderCycle
					}
				}
				parent = &target
			}
			if !sameFolder(parent, folder.ParentID) {
				folder.ParentID = parent
				changed = true
			}
		}
		if changed {
			folder.UpdatedAt = now
			if err := tx.Folders.Save(ctx, folder); err != nil {
				return folderErr(err)
			}
			if err := markUpdated(ctx, tx, brand, now); err != nil {
				return err
			}
			if err := emit(ctx, tx, func() (*models.OutboxEvent, error) {
				return events.FolderChanged(events.TypeFolderUpdated, folder, now)
			}); err != nil {
				return err
			}
		}
		out, err = s.detail(ctx, tx, brandID, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes an empty folder. Editors and owners may. Folders that still
// hold files or folders are refused, so nothing is deleted by surprise.
func (s *FolderService) Delete(ctx context.Context, caller Caller, brandID, id uuid.UUID) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		now := time.Now().UTC().Truncate(time.Microsecond)
		brand, err := lockLibrary(ctx, tx, caller, brandID)
		if err != nil {
			return err
		}
		if _, err := tx.Folders.Find(ctx, brandID, id); err != nil {
			return folderErr(err)
		}
		empty, err := tx.Folders.IsEmpty(ctx, id)
		if err != nil {
			return err
		}
		if !empty {
			return ErrFolderNotEmpty
		}
		if err := tx.Folders.Delete(ctx, brandID, id); err != nil {
			return folderErr(err)
		}
		if err := markUpdated(ctx, tx, brand, now); err != nil {
			return err
		}
		return emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.FolderDeleted(brandID, id, now)
		})
	})
}

func (s *FolderService) detail(ctx context.Context, store *repositories.Store, brandID, id uuid.UUID) (*FolderDetail, error) {
	row, err := store.Folders.FindRow(ctx, brandID, id)
	if err != nil {
		return nil, folderErr(err)
	}
	path, err := store.Folders.Path(ctx, brandID, id)
	if err != nil {
		return nil, folderErr(err)
	}
	return &FolderDetail{FolderRow: *row, Path: path}, nil
}

// lockLibrary checks the caller may edit the brand and locks it for the
// rest of the transaction. Every change to the library takes this lock
// first, so concurrent moves cannot build a folder cycle.
func lockLibrary(ctx context.Context, tx *repositories.Store, caller Caller, brandID uuid.UUID) (*models.Brand, error) {
	if _, err := access(ctx, tx, caller, brandID, models.RoleEditor); err != nil {
		return nil, err
	}
	brand, err := tx.Brands.FindForUpdate(ctx, brandID)
	if err != nil {
		return nil, brandErr(err)
	}
	return brand, nil
}

// markUpdated moves the brand's updated_at after a change to its library.
func markUpdated(ctx context.Context, tx *repositories.Store, brand *models.Brand, at time.Time) error {
	brand.UpdatedAt = at
	return tx.Brands.Save(ctx, brand)
}

func sameFolder(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func folderErr(err error) error {
	switch {
	case errors.Is(err, repositories.ErrNotFound):
		return ErrFolderNotFound
	case errors.Is(err, repositories.ErrDuplicate):
		return ErrFolderExists
	}
	return err
}
