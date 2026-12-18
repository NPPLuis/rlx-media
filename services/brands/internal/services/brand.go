package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/storage"
)

// BrandDetail is a brand as its members see it.
type BrandDetail struct {
	repositories.BrandRow
	// Owner is the owner's account, nil until it is copied from auth.
	Owner *models.User
	// FontFiles are the library files the brand's fonts use, by ID. A font
	// whose file was deleted is dropped from Fonts.
	FontFiles map[uuid.UUID]models.Resource
}

// BrandUpdate changes only the fields that are set.
type BrandUpdate struct {
	Name             *string
	ShortDescription *string
	Description      *json.RawMessage
	Colors           *models.Colors
	Fonts            *models.Fonts
}

// BrandService manages brands, their logos and their stats.
type BrandService struct {
	store        *repositories.Store
	files        *storage.Files
	maxLogoBytes int64
}

// NewBrandService builds the service. Logos larger than maxLogoBytes are
// rejected.
func NewBrandService(store *repositories.Store, files *storage.Files, maxLogoBytes int64) *BrandService {
	return &BrandService{store: store, files: files, maxLogoBytes: maxLogoBytes}
}

// Stats totals the brands the caller belongs to.
func (s *BrandService) Stats(ctx context.Context, caller Caller) (*repositories.Stats, error) {
	return s.store.Brands.StatsForMember(ctx, caller.ID)
}

// List returns the brands the caller belongs to.
func (s *BrandService) List(ctx context.Context, caller Caller, filter repositories.BrandFilter) ([]repositories.BrandRow, int64, error) {
	return s.store.Brands.ListForMember(ctx, caller.ID, filter)
}

// Create makes a brand owned by the caller.
func (s *BrandService) Create(ctx context.Context, caller Caller, name, shortDescription string, colors models.Colors) (*BrandDetail, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	brand := &models.Brand{
		ID:               id,
		Name:             strings.TrimSpace(name),
		ShortDescription: strings.TrimSpace(shortDescription),
		Description:      json.RawMessage("[]"),
		Colors:           normalizeColors(colors),
		OwnerID:          caller.ID,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := tx.Brands.Create(ctx, brand); err != nil {
			return err
		}
		owner := &models.BrandMember{BrandID: id, UserID: caller.ID, Role: models.RoleOwner, CreatedAt: now}
		if err := tx.Members.Create(ctx, owner); err != nil {
			return err
		}
		return emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.BrandChanged(events.TypeBrandCreated, brand, now)
		})
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, caller, id)
}

// Get returns a brand the caller can see.
func (s *BrandService) Get(ctx context.Context, caller Caller, id uuid.UUID) (*BrandDetail, error) {
	row, err := access(ctx, s.store, caller, id, models.RoleViewer)
	if err != nil {
		return nil, err
	}
	detail := &BrandDetail{BrandRow: *row}
	if err := s.attachFontFiles(ctx, detail); err != nil {
		return nil, err
	}
	owner, err := s.store.Users.FindByID(ctx, row.OwnerID)
	switch {
	case err == nil:
		detail.Owner = owner
	case !errors.Is(err, repositories.ErrNotFound):
		return nil, err
	}
	return detail, nil
}

// attachFontFiles loads the files of the brand's fonts. A file deleted from
// the library takes its font entries with it, so the list never points at
// nothing; the stored list catches up on the next change of the fonts.
func (s *BrandService) attachFontFiles(ctx context.Context, detail *BrandDetail) error {
	ids := make([]uuid.UUID, 0, len(detail.Fonts))
	for _, f := range detail.Fonts {
		ids = append(ids, f.ResourceID)
	}
	files, err := s.store.Resources.FindMany(ctx, detail.ID, ids)
	if err != nil {
		return err
	}
	detail.FontFiles = make(map[uuid.UUID]models.Resource, len(files))
	for _, file := range files {
		detail.FontFiles[file.ID] = file
	}
	kept := make(models.Fonts, 0, len(detail.Fonts))
	for _, f := range detail.Fonts {
		if file, ok := detail.FontFiles[f.ResourceID]; ok && IsFontType(file.ContentType) {
			kept = append(kept, f)
		}
	}
	detail.Fonts = kept
	return nil
}

// checkFonts makes sure every font names a font file of the brand.
func checkFonts(ctx context.Context, tx *repositories.Store, brandID uuid.UUID, fonts models.Fonts) error {
	ids := make([]uuid.UUID, 0, len(fonts))
	for _, f := range fonts {
		ids = append(ids, f.ResourceID)
	}
	files, err := tx.Resources.FindMany(ctx, brandID, ids)
	if err != nil {
		return err
	}
	usable := make(map[uuid.UUID]bool, len(files))
	for _, file := range files {
		usable[file.ID] = IsFontType(file.ContentType)
	}
	for i, f := range fonts {
		if !usable[f.ResourceID] {
			return &FontFileError{Index: i}
		}
	}
	return nil
}

// Update changes the name, the descriptions, the colors or the fonts. Editors and owners may.
func (s *BrandService) Update(ctx context.Context, caller Caller, id uuid.UUID, in BrandUpdate) (*BrandDetail, error) {
	err := s.change(ctx, caller, id, models.RoleEditor, func(brand *models.Brand) error {
		if in.Name != nil {
			brand.Name = strings.TrimSpace(*in.Name)
		}
		if in.ShortDescription != nil {
			brand.ShortDescription = strings.TrimSpace(*in.ShortDescription)
		}
		if in.Description != nil {
			var compact bytes.Buffer
			if err := json.Compact(&compact, *in.Description); err != nil {
				return err
			}
			brand.Description = compact.Bytes()
		}
		if in.Colors != nil {
			brand.Colors = normalizeColors(*in.Colors)
		}
		if in.Fonts != nil {
			fonts := normalizeFonts(*in.Fonts)
			if err := checkFonts(ctx, s.store, id, fonts); err != nil {
				return err
			}
			brand.Fonts = fonts
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, caller, id)
}

// Delete removes the brand with its members and files. Only the owner may.
func (s *BrandService) Delete(ctx context.Context, caller Caller, id uuid.UUID) error {
	var keys []string
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := access(ctx, tx, caller, id, models.RoleOwner); err != nil {
			return err
		}
		brand, err := tx.Brands.FindForUpdate(ctx, id)
		if err != nil {
			return brandErr(err)
		}
		if keys, err = tx.Resources.StorageKeys(ctx, id); err != nil {
			return err
		}
		if brand.LogoKey != nil {
			keys = append(keys, *brand.LogoKey)
		}
		if err := tx.Brands.Delete(ctx, id); err != nil {
			return brandErr(err)
		}
		return emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.BrandDeleted(id, time.Now().UTC())
		})
	})
	if err != nil {
		return err
	}
	s.files.Remove(keys...)
	return nil
}

// SetLogo stores a PNG, JPEG, WebP or SVG image as the brand's logo,
// replacing the previous one.
func (s *BrandService) SetLogo(ctx context.Context, caller Caller, id uuid.UUID, content io.Reader) (*BrandDetail, error) {
	// Check access before reading the upload, so an outsider cannot fill
	// the disk.
	if _, err := access(ctx, s.store, caller, id, models.RoleEditor); err != nil {
		return nil, err
	}
	saved, err := saveUpload(s.files, content, s.maxLogoBytes)
	if err != nil {
		return nil, err
	}
	contentType, ok := LogoContentType(saved.Head)
	if !ok {
		s.files.Remove(saved.Key)
		return nil, ErrUnsupportedFile
	}

	var previous *string
	err = s.change(ctx, caller, id, models.RoleEditor, func(brand *models.Brand) error {
		previous = brand.LogoKey
		brand.LogoKey = &saved.Key
		brand.LogoContentType = &contentType
		return nil
	})
	if err != nil {
		s.files.Remove(saved.Key)
		return nil, err
	}
	if previous != nil {
		s.files.Remove(*previous)
	}
	return s.Get(ctx, caller, id)
}

// RemoveLogo deletes the brand's logo, if it has one.
func (s *BrandService) RemoveLogo(ctx context.Context, caller Caller, id uuid.UUID) (*BrandDetail, error) {
	var previous *string
	err := s.change(ctx, caller, id, models.RoleEditor, func(brand *models.Brand) error {
		previous = brand.LogoKey
		brand.LogoKey = nil
		brand.LogoContentType = nil
		return nil
	})
	if err != nil {
		return nil, err
	}
	if previous != nil {
		s.files.Remove(*previous)
	}
	return s.Get(ctx, caller, id)
}

// OpenLogo returns the logo file and its content type. The caller closes it.
func (s *BrandService) OpenLogo(ctx context.Context, caller Caller, id uuid.UUID) (*os.File, string, error) {
	row, err := access(ctx, s.store, caller, id, models.RoleViewer)
	if err != nil {
		return nil, "", err
	}
	if row.LogoKey == nil || row.LogoContentType == nil {
		return nil, "", ErrLogoNotFound
	}
	file, err := s.files.Open(*row.LogoKey)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, "", ErrLogoNotFound
	}
	return file, *row.LogoContentType, err
}

// change locks the brand, applies mutate and, when something changed, saves
// it and emits brand.updated, all in one transaction.
func (s *BrandService) change(ctx context.Context, caller Caller, id uuid.UUID, need string, mutate func(*models.Brand) error) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := access(ctx, tx, caller, id, need); err != nil {
			return err
		}
		brand, err := tx.Brands.FindForUpdate(ctx, id)
		if err != nil {
			return brandErr(err)
		}
		before := *brand
		if err := mutate(brand); err != nil {
			return err
		}
		if sameBrand(&before, brand) {
			return nil
		}
		brand.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)
		if err := tx.Brands.Save(ctx, brand); err != nil {
			return err
		}
		return emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.BrandChanged(events.TypeBrandUpdated, brand, brand.UpdatedAt)
		})
	})
}

// sameBrand reports whether a change left every editable field as it was,
// so an autosave that sends the same content does not emit an event.
func sameBrand(a, b *models.Brand) bool {
	return a.Name == b.Name &&
		a.ShortDescription == b.ShortDescription &&
		bytes.Equal(a.Description, b.Description) &&
		slices.Equal(a.Colors, b.Colors) &&
		slices.Equal(a.Fonts, b.Fonts) &&
		equalPtr(a.LogoKey, b.LogoKey)
}

func equalPtr(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// normalizeColors trims names and lowercases hex codes.
func normalizeColors(colors models.Colors) models.Colors {
	out := make(models.Colors, len(colors))
	for i, c := range colors {
		out[i] = models.Color{Name: strings.TrimSpace(c.Name), Hex: strings.ToLower(c.Hex)}
	}
	return out
}

// normalizeFonts trims names.
func normalizeFonts(fonts models.Fonts) models.Fonts {
	out := make(models.Fonts, len(fonts))
	for i, f := range fonts {
		out[i] = models.Font{Name: strings.TrimSpace(f.Name), Weight: f.Weight, ResourceID: f.ResourceID}
	}
	return out
}

// saveUpload writes an upload to storage and turns size problems into the
// service errors.
func saveUpload(files *storage.Files, content io.Reader, limit int64) (*storage.Saved, error) {
	saved, err := files.Save(content, limit)
	var tooBig *http.MaxBytesError
	switch {
	case errors.Is(err, storage.ErrTooLarge), errors.As(err, &tooBig):
		return nil, ErrFileTooLarge
	case err != nil:
		return nil, err
	case saved.Size == 0:
		files.Remove(saved.Key)
		return nil, ErrEmptyFile
	}
	return saved, nil
}

func emit(ctx context.Context, tx *repositories.Store, build func() (*models.OutboxEvent, error)) error {
	event, err := build()
	if err != nil {
		return err
	}
	return tx.Outbox.Create(ctx, event)
}

func brandErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrBrandNotFound
	}
	return err
}
