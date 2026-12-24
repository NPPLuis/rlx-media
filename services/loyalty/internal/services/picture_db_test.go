package services

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

// stored lists the files the service keeps.
func (f *fixture) stored(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir(f.dir)
	if err != nil {
		t.Fatal(err)
	}
	return len(entries)
}

// give stores an image and returns the program after it.
func (f *fixture) give(t *testing.T, by Caller, p *models.Program, kind string, picture []byte, design *Design) *models.Program {
	t.Helper()
	p, err := f.pictures.SetImage(context.Background(), by, p.BrandID, kind, p.Version, bytes.NewReader(picture), design)
	if err != nil {
		t.Fatalf("set the %s: %v", kind, err)
	}
	return p
}

func TestImages(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	first, second := pngOf(t, plain(red, 20, 10)), pngOf(t, plain(green, 10, 20))

	_, err := f.pictures.Image(ctx, ana, p.BrandID, models.ImageLogo)
	wantErr(t, err, ErrImageNotFound)
	f.clock.advance(time.Hour)
	p = f.give(t, ana, p, models.ImageLogo, first, nil)
	if p.Version != 2 || p.DesignVersion != 2 || p.LogoKey == nil || !p.UpdatedAt.Equal(f.clock.now()) {
		t.Fatalf("program = %+v", p)
	}
	if got, err := f.pictures.Image(ctx, ana, p.BrandID, models.ImageLogo); err != nil || !bytes.Equal(got, first) {
		t.Fatalf("logo = %d bytes, %v", len(got), err)
	}
	// A new one takes the place of the old, also on the disk.
	p = f.give(t, ana, p, models.ImageLogo, second, nil)
	if got, err := f.pictures.Image(ctx, ana, p.BrandID, models.ImageLogo); err != nil || !bytes.Equal(got, second) || f.stored(t) != 1 {
		t.Fatalf("logo = %d bytes, %v, %d files", len(got), err, f.stored(t))
	}

	// Saving the settings leaves the images alone.
	if saved := f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.Name = "Tea card" }); saved.LogoKey == nil || *saved.LogoKey != *p.LogoKey {
		t.Fatalf("logo = %v after a save", saved.LogoKey)
	}
	p, err = f.pictures.RemoveImage(ctx, ana, p.BrandID, models.ImageLogo, 4)
	if err != nil || p.LogoKey != nil || p.Version != 5 || p.DesignVersion != 5 || f.stored(t) != 0 {
		t.Fatalf("removed = %+v, %v, %d files", p, err, f.stored(t))
	}
	// There is nothing left to remove, so nothing changes.
	if p, err = f.pictures.RemoveImage(ctx, ana, p.BrandID, models.ImageLogo, 5); err != nil || p.Version != 5 {
		t.Fatalf("removed again = %+v, %v", p, err)
	}
}

func TestBackgroundRemembersItsDesign(t *testing.T) {
	f := newFixture(t)
	ana, p := f.shop(t, nil)
	picture := pngOf(t, plain(blue, 30, 20))
	design := &Design{ID: uuid.New(), Version: 7}
	p = f.give(t, ana, p, models.ImageBackground, picture, design)
	stored, err := f.programs.Get(context.Background(), ana, p.BrandID)
	if err != nil || *stored.BackgroundDesignID != design.ID || *stored.BackgroundDesignVersion != 7 {
		t.Fatalf("stored = %+v, %v", stored, err)
	}
	if p = f.give(t, ana, p, models.ImageBackground, picture, nil); p.BackgroundDesignID != nil || p.BackgroundDesignVersion != nil {
		t.Fatal("an uploaded background still names a design")
	}
	p = f.give(t, ana, p, models.ImageBackground, picture, design)
	p, err = f.pictures.RemoveImage(context.Background(), ana, p.BrandID, models.ImageBackground, p.Version)
	if err != nil || p.BackgroundDesignID != nil {
		t.Fatalf("removed = %+v, %v", p, err)
	}
}

func TestImagesRefused(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, cleo, dan := caller(), caller(), caller()
	brand := f.brand(t, "Northwind Coffee", ana, map[Caller]string{cleo: models.RoleViewer})
	good := pngOf(t, plain(red, 10, 10))
	set := func(by Caller, kind string, version int, content io.Reader) error {
		_, err := f.pictures.SetImage(ctx, by, brand, kind, version, content, nil)
		return err
	}
	wantErr(t, set(ana, models.ImageLogo, 1, bytes.NewReader(good)), ErrProgramNotFound)
	f.program(t, ana, brand, nil)

	// Someone who may not is told so before anything is read.
	unread := iotestReader{t}
	wantErr(t, set(cleo, models.ImageLogo, 1, unread), ErrForbidden)
	wantErr(t, set(dan, models.ImageLogo, 1, unread), ErrBrandNotFound)

	huge := image.NewGray(image.Rect(0, 0, 4001, 1000)) // small as a file
	for name, tt := range map[string]struct {
		kind    string
		version int
		content []byte
		want    error
	}{
		"another version": {models.ImageLogo, 2, good, ErrVersionConflict},
		"another kind":    {"cover", 1, good, ErrImageNotFound},
		"a text file":     {models.ImageLogo, 1, []byte("<svg/>"), ErrNotPNG},
		"half a file":     {models.ImageLogo, 1, good[:len(good)/2], ErrNotPNG},
		"too many pixels": {models.ImageLogo, 1, pngOf(t, huge), ErrImageTooLarge},
		"too many bytes":  {models.ImageLogo, 1, append(bytes.Clone(good), make([]byte, MaxImageBytes)...), ErrImageTooLarge},
	} {
		if err := set(ana, tt.kind, tt.version, bytes.NewReader(tt.content)); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", name, err, tt.want)
		}
	}
	if f.stored(t) != 0 {
		t.Fatalf("%d files of refused images are left", f.stored(t))
	}
	if p, err := f.programs.Get(ctx, ana, brand); err != nil || p.Version != 1 {
		t.Fatalf("program = %+v, %v", p, err)
	}
	_, err := f.pictures.RemoveImage(ctx, cleo, brand, models.ImageLogo, 1)
	wantErr(t, err, ErrForbidden)
	_, err = f.pictures.Image(ctx, dan, brand, models.ImageLogo)
	wantErr(t, err, ErrBrandNotFound)
	if err := f.pictures.MayEdit(ctx, cleo, brand); !errors.Is(err, ErrForbidden) {
		t.Fatalf("a viewer may edit: %v", err)
	}
}

// iotestReader fails the test when it is read.
type iotestReader struct{ t *testing.T }

func (r iotestReader) Read([]byte) (int, error) {
	r.t.Error("the upload of someone who may not change the card was read")
	return 0, io.EOF
}

func decodePNG(t *testing.T, data []byte) image.Image {
	t.Helper()
	picture, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return picture
}

func TestPreview(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, cleo := caller(), caller()
	brand := f.brand(t, "Northwind Coffee", ana, map[Caller]string{cleo: models.RoleViewer})
	style := coffee().Style
	style.StampMark = "image"
	draw := func(p Preview) image.Image {
		t.Helper()
		data, err := f.pictures.Preview(ctx, ana, brand, p)
		if err != nil {
			t.Fatal(err)
		}
		return decodePNG(t, data)
	}

	// Before there is a program, and with images nobody has saved.
	unsaved := Preview{Style: style, Google: true, Stamps: 2, StampsRequired: 5, Images: map[string]image.Image{models.ImageStamp: plain(green, 40, 40)}}
	if picture := draw(unsaved); picture.Bounds().Dx() != 1032 || !holds(picture, green) {
		t.Fatal("the new stamp does not show")
	}
	p := f.program(t, ana, brand, nil)
	p = f.give(t, ana, p, models.ImageStamp, pngOf(t, plain(red, 40, 40)), nil)
	saved := Preview{Style: style, Stamps: 2, StampsRequired: 5}
	if picture := draw(saved); picture.Bounds().Dx() != 1125 || !holds(picture, red) {
		t.Fatal("the saved stamp does not show")
	}
	if picture := draw(unsaved); holds(picture, red) || !holds(picture, green) {
		t.Fatal("the saved stamp shows instead of the new one")
	}
	saved.Images = map[string]image.Image{models.ImageStamp: nil}
	if picture := draw(saved); holds(picture, red) {
		t.Fatal("a stamp that was taken away shows")
	}
	if again, err := f.programs.Get(ctx, ana, brand); err != nil || again.Version != p.Version {
		t.Fatalf("a preview changed the program: %+v, %v", again, err)
	}
	_, err := f.pictures.Preview(ctx, cleo, brand, saved)
	wantErr(t, err, ErrForbidden)
	_, err = f.pictures.Preview(ctx, caller(), brand, saved)
	wantErr(t, err, ErrBrandNotFound)
}

func TestPublicPictures(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, func(in *ProgramInput) { in.Status, in.Style.StampMark = models.StatusDraft, "logo" })
	_, err := f.pictures.Public(ctx, p.Slug, 1, PictureLogo)
	wantErr(t, err, ErrProgramNotFound)

	p = f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.Style.StampMark = "logo" })
	before, err := f.pictures.Public(ctx, p.Slug, 1, "strip-2-of-8.png")
	if err != nil || !before.Lasting || holds(decodePNG(t, before.PNG), red) {
		t.Fatalf("before the logo: %v", err)
	}
	p = f.give(t, ana, p, models.ImageLogo, pngOf(t, plain(red, 40, 40)), nil)
	after, err := f.pictures.Public(ctx, p.Slug, 2, "strip-2-of-8.png")
	if err != nil || !after.Lasting || !holds(decodePNG(t, after.PNG), red) {
		t.Fatalf("with the logo: %v", err)
	}
	// Whoever still has the old address sees the card as it is now, but not
	// for good.
	old, err := f.pictures.Public(ctx, p.Slug, 1, "strip-2-of-8.png")
	if err != nil || old.Lasting || !bytes.Equal(old.PNG, after.PNG) {
		t.Fatalf("under the old version: %v", err)
	}
	if picture, err := f.pictures.Public(ctx, p.Slug, 2, PictureLogo); err != nil || !holds(decodePNG(t, picture.PNG), red) {
		t.Fatalf("logo: %v", err)
	}
	for name, want := range map[string]error{"strip-9-of-8.png": ErrPictureNotFound, "logo.svg": ErrPictureNotFound} {
		_, err := f.pictures.Public(ctx, p.Slug, 2, name)
		wantErr(t, err, want)
	}
	_, err = f.pictures.Public(ctx, p.Slug, 3, PictureLogo)
	wantErr(t, err, ErrPictureNotFound)
	_, err = f.pictures.Public(ctx, "no-such-program", 1, PictureLogo)
	wantErr(t, err, ErrProgramNotFound)

	// A file that went missing is an error, not a card without its logo that
	// wallets would then keep.
	f.files.Remove(*p.LogoKey)
	if _, err := f.pictures.Public(ctx, p.Slug, 2, "strip-3-of-8.png"); err == nil || !strings.Contains(err.Error(), "read the logo image") {
		t.Fatalf("without its file: %v", err)
	}
}

func TestImagesOfADeletedBrandGo(t *testing.T) {
	f := newFixture(t)
	ana, p := f.shop(t, nil)
	other, q := f.shop(t, nil)
	p = f.give(t, ana, p, models.ImageLogo, pngOf(t, plain(red, 10, 10)), nil)
	f.give(t, ana, p, models.ImageBackground, pngOf(t, plain(blue, 10, 10)), nil)
	f.give(t, other, q, models.ImageLogo, pngOf(t, plain(green, 10, 10)), nil)
	f.apply(t, brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: p.BrandID}))
	sweep := func(files int) {
		t.Helper()
		if err := f.retention.Sweep(context.Background()); err != nil {
			t.Fatal(err)
		}
		if f.stored(t) != files {
			t.Fatalf("%d files are stored, want %d", f.stored(t), files)
		}
	}
	sweep(3)
	f.clock.advance(31 * 24 * time.Hour)
	sweep(1)
}
