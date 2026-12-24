package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/band"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/storage"
)

// MaxImageBytes caps one image a brand gives its card.
const MaxImageBytes = band.MaxPictureBytes

// Design names a design of the brand and the version it had when a background
// was made from it.
type Design struct {
	ID      uuid.UUID
	Version int
}

// PictureService keeps the images the brands give their cards and draws the
// pictures of the cards with them.
type PictureService struct {
	store   *repositories.Store
	files   *storage.Files
	wallets WalletQueue
	drawn   *drawnCache
	now     func() time.Time
}

// NewPictureService builds the service.
func NewPictureService(store *repositories.Store, files *storage.Files, wallets WalletQueue) *PictureService {
	return &PictureService{store: store, files: files, wallets: wallets, drawn: newDrawnCache(maxDrawn), now: utcNow}
}

// MayEdit reports, as an error, that the caller may not change the brand's
// card. It is for a handler that has large images to read before anything else
// asks.
func (s *PictureService) MayEdit(ctx context.Context, caller Caller, brandID uuid.UUID) error {
	return mayEdit(ctx, s.store, caller, brandID)
}

// SetImage stores an image of the card in the place of the one before it.
// Editors and owners may. version is the version of the program the client
// last saw, and design is where a background was made from, nil for any other
// image. The content is only read once the caller is known to be allowed.
func (s *PictureService) SetImage(ctx context.Context, caller Caller, brandID uuid.UUID, kind string, version int, content io.Reader, design *Design) (*models.Program, error) {
	if err := mayEdit(ctx, s.store, caller, brandID); err != nil {
		return nil, err
	}
	data, _, err := readImage(content)
	if err != nil {
		return nil, err
	}
	key, err := s.files.Save(data)
	if err != nil {
		return nil, err
	}
	program, err := s.replace(ctx, caller, brandID, kind, version, &key, design)
	if err != nil {
		s.files.Remove(key)
	}
	return program, err
}

// RemoveImage takes an image off the card. Editors and owners may. Taking off
// one that is not there changes nothing.
func (s *PictureService) RemoveImage(ctx context.Context, caller Caller, brandID uuid.UUID, kind string, version int) (*models.Program, error) {
	return s.replace(ctx, caller, brandID, kind, version, nil, nil)
}

func (s *PictureService) replace(ctx context.Context, caller Caller, brandID uuid.UUID, kind string, version int, key *string, design *Design) (*models.Program, error) {
	var program *models.Program
	var old *string
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := mayEdit(ctx, tx, caller, brandID); err != nil {
			return err
		}
		var err error
		if program, err = tx.Programs.FindByBrandForUpdate(ctx, brandID); err != nil {
			return programErr(err)
		}
		if program.Version != version {
			return ErrVersionConflict
		}
		field := program.ImageKey(kind)
		if field == nil {
			return ErrImageNotFound
		}
		before := *program
		old, *field = *field, key
		if kind == models.ImageBackground {
			program.BackgroundDesignID, program.BackgroundDesignVersion = nil, nil
			if design != nil {
				program.BackgroundDesignID, program.BackgroundDesignVersion = &design.ID, &design.Version
			}
		}
		return saveChanged(ctx, tx, s.wallets, before, program, s.now())
	})
	if err != nil {
		return nil, err
	}
	if old != nil {
		s.files.Remove(*old)
	}
	return program, nil
}

// Image returns an image the brand gave its card, as a PNG file. Any member
// may see it.
func (s *PictureService) Image(ctx context.Context, caller Caller, brandID uuid.UUID, kind string) ([]byte, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer, ErrBrandNotFound); err != nil {
		return nil, err
	}
	program, err := s.store.Programs.FindByBrand(ctx, brandID)
	if err != nil {
		return nil, programErr(err)
	}
	key := program.ImageKey(kind)
	if key == nil || *key == nil {
		return nil, ErrImageNotFound
	}
	return s.files.Read(**key)
}

// Preview is a band to draw for an editor, from a style that is not saved.
type Preview struct {
	Style models.Style
	// Google is true for the band of Google Wallet, false for the lower one of
	// the web page and Apple Wallet.
	Google         bool
	Stamps         int
	StampsRequired int
	// Images holds the images that are not saved either, by kind; a nil one
	// was taken away. An image that is not here is the saved one.
	Images map[string]image.Image
}

// Preview draws a band the way it will look once it is saved, as a PNG file.
// Editors and owners may. The brand may not have a program yet.
func (s *PictureService) Preview(ctx context.Context, caller Caller, brandID uuid.UUID, p Preview) ([]byte, error) {
	if err := mayEdit(ctx, s.store, caller, brandID); err != nil {
		return nil, err
	}
	program, err := s.store.Programs.FindByBrand(ctx, brandID)
	if errors.Is(err, repositories.ErrNotFound) {
		program, err = &models.Program{}, nil
	}
	if err != nil {
		return nil, err
	}
	l, err := newLook(p.Style, func(kind string) (image.Image, error) {
		if picture, ok := p.Images[kind]; ok {
			return picture, nil
		}
		return s.open(program, kind)
	})
	if err != nil {
		return nil, err
	}
	size := band.Apple3x
	if p.Google {
		size = band.Google
	}
	return toPNG(func() (image.Image, error) { return l.band(size, p.Stamps, p.StampsRequired) })
}

// Picture returns a picture of the program's cards by its name, for the pages
// of its brand, which show drafts too. Any member may see it.
func (s *PictureService) Picture(ctx context.Context, caller Caller, brandID uuid.UUID, name string) ([]byte, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer, ErrBrandNotFound); err != nil {
		return nil, err
	}
	program, err := s.store.Programs.FindByBrand(ctx, brandID)
	if err != nil {
		return nil, programErr(err)
	}
	if !pictureExists(name) {
		return nil, ErrPictureNotFound
	}
	return s.picture(program, name)
}

// PublicPicture is a picture of a card for anyone to see.
type PublicPicture struct {
	PNG []byte
	// Lasting is true when its address will always show this picture.
	Lasting bool
}

// Public returns a picture of a program's cards by its name. The version in
// its address is the program's design version. An older one shows the card as
// it is now, for a wallet that has not heard of the change yet. Anyone may;
// the pictures of a draft are not found.
func (s *PictureService) Public(ctx context.Context, slug string, version int, name string) (*PublicPicture, error) {
	program, err := s.store.Programs.FindBySlug(ctx, slug)
	if err != nil {
		return nil, programErr(err)
	}
	if program.Status == models.StatusDraft {
		return nil, ErrProgramNotFound
	}
	if version > program.DesignVersion || !pictureExists(name) {
		return nil, ErrPictureNotFound
	}
	data, err := s.picture(program, name)
	if err != nil {
		return nil, err
	}
	return &PublicPicture{PNG: data, Lasting: version == program.DesignVersion}, nil
}

// picture draws a picture of the program's cards, or finds it drawn.
func (s *PictureService) picture(program *models.Program, name string) ([]byte, error) {
	key := fmt.Sprintf("%s/%d/%s", program.ID, program.DesignVersion, name)
	return s.drawn.get(key, func() ([]byte, error) {
		l, err := s.look(program)
		if err != nil {
			return nil, err
		}
		return toPNG(func() (image.Image, error) { return l.draw(name) })
	})
}

// Sizes of the images in an Apple pass, in points: pixels at the lowest of the
// three densities.
const (
	passIconSide   = 38
	passLogoWidth  = 160
	passLogoHeight = 50
)

// passImages draws the images of a card for Apple Wallet, under the names Apple
// gives them, with so many of its places stamped.
func (s *PictureService) passImages(program *models.Program, filled, required int) (map[string][]byte, error) {
	// Only read when something is not drawn yet.
	open := sync.OnceValues(func() (*look, error) { return s.look(program) })
	images := map[string][]byte{}
	for i, strip := range []band.Size{band.Apple1x, band.Apple2x, band.Apple3x} {
		scale := i + 1
		density := []string{"", "@2x", "@3x"}[i]
		for _, part := range []struct {
			name, key string
			draw      func(l *look) (image.Image, error)
		}{
			{"icon", "icon", func(l *look) (image.Image, error) { return band.Logo(passIconSide*scale, l.style, l.behind, l.logo) }},
			{"logo", "logo", func(l *look) (image.Image, error) {
				return band.WideLogo(passLogoWidth*scale, passLogoHeight*scale, l.style, l.behind, l.logo)
			}},
			{"strip", fmt.Sprintf("strip-%d-of-%d", filled, required), func(l *look) (image.Image, error) { return l.band(strip, filled, required) }},
		} {
			key := fmt.Sprintf("%s/%d/pass/%s%s", program.ID, program.DesignVersion, part.key, density)
			data, err := s.drawn.get(key, func() ([]byte, error) {
				l, err := open()
				if err != nil {
					return nil, err
				}
				return toPNG(func() (image.Image, error) { return part.draw(l) })
			})
			if err != nil {
				return nil, err
			}
			images[part.name+density+".png"] = data
		}
	}
	return images, nil
}

// look is how the program's cards look now.
func (s *PictureService) look(program *models.Program) (*look, error) {
	return newLook(program.Style, func(kind string) (image.Image, error) { return s.open(program, kind) })
}

// open reads an image of the program, nil when it has none of that kind.
func (s *PictureService) open(program *models.Program, kind string) (image.Image, error) {
	key := program.ImageKey(kind)
	if key == nil || *key == nil {
		return nil, nil
	}
	data, err := s.files.Read(**key)
	if err != nil {
		return nil, fmt.Errorf("read the %s image of program %s: %w", kind, program.ID, err)
	}
	return png.Decode(bytes.NewReader(data))
}

// ReadImage reads and checks an image that is sent only to be drawn.
func ReadImage(content io.Reader) (image.Image, error) {
	_, picture, err := readImage(content)
	return picture, err
}

func readImage(content io.Reader) ([]byte, image.Image, error) {
	var data bytes.Buffer
	picture, err := band.ReadPicture(io.TeeReader(content, &data))
	switch {
	case errors.Is(err, band.ErrNotPNG):
		return nil, nil, ErrNotPNG
	case errors.Is(err, band.ErrPictureTooLarge):
		return nil, nil, ErrImageTooLarge
	case err != nil:
		return nil, nil, err
	}
	return data.Bytes(), picture, nil
}

func mayEdit(ctx context.Context, store *repositories.Store, caller Caller, brandID uuid.UUID) error {
	_, err := access(ctx, store, caller, brandID, models.RoleEditor, ErrBrandNotFound)
	return err
}
