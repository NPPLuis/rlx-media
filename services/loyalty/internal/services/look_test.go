package services

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/band"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

var (
	red   = color.RGBA{255, 0, 0, 255}
	green = color.RGBA{0, 255, 0, 255}
	blue  = color.RGBA{0, 0, 255, 255}
)

// plain is a picture of a single color.
func plain(c color.RGBA, width, height int) image.Image {
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(out, out.Rect, image.NewUniform(c), image.Point{}, draw.Src)
	return out
}

func pngOf(t testing.TB, picture image.Image) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, picture); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// holds reports whether a picture shows a color anywhere.
func holds(picture image.Image, want color.RGBA) bool {
	b := picture.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if color.RGBAModel.Convert(picture.At(x, y)) == want {
				return true
			}
		}
	}
	return false
}

// images opens the given pictures and nothing else.
func images(given map[string]image.Image) func(string) (image.Image, error) {
	return func(kind string) (image.Image, error) { return given[kind], nil }
}

func TestLookUsesTheImagesOfItsStyle(t *testing.T) {
	all := map[string]image.Image{
		models.ImageLogo: plain(red, 60, 60), models.ImageStamp: plain(green, 60, 60), models.ImageEmpty: plain(blue, 60, 60),
		models.ImageBackground: plain(color.RGBA{255, 255, 0, 255}, 1125, 885),
	}
	yellow := color.RGBA{255, 255, 0, 255}
	tests := []struct {
		name   string
		edit   func(*models.Style)
		given  map[string]image.Image
		shows  []color.RGBA
		misses []color.RGBA
	}{
		{"an icon on the card's color", func(*models.Style) {}, all, nil, []color.RGBA{red, green, blue, yellow}},
		{"the logo as the stamp", func(s *models.Style) { s.StampMark = "logo" }, all, []color.RGBA{red}, []color.RGBA{green, blue, yellow}},
		{"own images", func(s *models.Style) { s.StampMark, s.EmptySlot = "image", "image" }, all, []color.RGBA{green, blue}, []color.RGBA{red, yellow}},
		{"a background", func(s *models.Style) { s.Backdrop, s.OverlayOpacity = "image", 0 }, all, []color.RGBA{yellow}, []color.RGBA{red, green, blue}},
		{"images that are not there", func(s *models.Style) { s.StampMark, s.EmptySlot, s.Backdrop = "image", "image", "image" }, nil, nil, []color.RGBA{red, green, blue, yellow}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			style := coffee().Style
			tt.edit(&style)
			l, err := newLook(style, images(tt.given))
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"hero-3-of-8.png", "strip-3-of-8.png"} {
				picture, err := l.draw(name)
				if err != nil {
					t.Fatal(err)
				}
				for _, c := range tt.shows {
					if !holds(picture, c) {
						t.Errorf("%s does not show %v", name, c)
					}
				}
				for _, c := range tt.misses {
					if holds(picture, c) {
						t.Errorf("%s shows %v", name, c)
					}
				}
			}
		})
	}
}

// Every value the API takes has to be one the drawing knows.
func TestEveryStyleCanBeDrawn(t *testing.T) {
	try := func(name string, edit func(*models.Style)) {
		style := coffee().Style
		edit(&style)
		l, err := newLook(style, images(nil))
		if err == nil {
			_, err = l.band(band.Apple1x, 1, 5)
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, v := range []string{"circle", "rounded", "square", "none"} {
		try("shape "+v, func(s *models.Style) { s.Shape = v })
	}
	for _, v := range []string{"outline", "faded", "image"} {
		try("empty slot "+v, func(s *models.Style) { s.EmptySlot = v })
	}
	for _, v := range []string{"left", "center", "right"} {
		try("alignment "+v, func(s *models.Style) { s.Align = v })
	}
	for _, v := range []string{"icon", "logo", "image"} {
		try("mark "+v, func(s *models.Style) { s.StampMark = v })
	}
	for _, v := range band.Icons() {
		try("icon "+v, func(s *models.Style) { s.Icon = v })
	}
	for _, v := range []int{50, 100} {
		try("size", func(s *models.Style) { s.Size = v })
	}

	rows := func(name string) int {
		style := coffee().Style
		style.Rows = name
		l, err := newLook(style, images(nil))
		if err != nil {
			t.Fatal(err)
		}
		return l.style.Rows
	}
	if rows("auto") != band.AutoRows || rows("one") != 1 || rows("two") != 2 {
		t.Error("the rows are mixed up")
	}
}

func TestPictureNames(t *testing.T) {
	l, err := newLook(coffee().Style, images(nil))
	if err != nil {
		t.Fatal(err)
	}
	for name, size := range map[string]image.Point{
		"logo.png": {660, 660}, "wide-logo.png": {150, 150}, "hero-0-of-3.png": {1032, 812}, "hero-12-of-12.png": {1032, 812}, "strip-8-of-8.png": {1125, 432},
		HeroPicture(4, 10): {1032, 812},
	} {
		picture, err := l.draw(name)
		if err != nil || picture.Bounds().Size() != size || !pictureExists(name) {
			t.Errorf("%s: %v, exists %v", name, err, pictureExists(name))
		}
	}
	for _, name := range []string{
		"", "logo", "logo.jpg", "hero-4-of-3.png", "hero-1-of-2.png", "hero-1-of-13.png", "hero-01-of-08.png", "hero--1-of-8.png", "strip-13-of-12.png",
		"hero-1-of-8.png.png", "Hero-1-of-8.png", "hero-1-of-8", "../logo.png", "hero-1-of-8.png\n",
	} {
		if _, err := l.draw(name); !errors.Is(err, ErrPictureNotFound) || pictureExists(name) {
			t.Errorf("%q: %v, exists %v", name, err, pictureExists(name))
		}
	}
}

func TestDrawnCache(t *testing.T) {
	c := newDrawnCache(10)
	var draws atomic.Int32
	get := func(key string, size int) string {
		t.Helper()
		data, err := c.get(key, func() ([]byte, error) {
			draws.Add(1)
			return []byte(strings.Repeat(key, size)), nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	count := func(want int32) {
		t.Helper()
		if n := draws.Swap(0); n != want {
			t.Fatalf("%d were drawn, want %d", n, want)
		}
	}
	get("a", 4)
	get("b", 4)
	if get("a", 4) != "aaaa" {
		t.Fatal("another picture came back")
	}
	count(2)
	// c needs room, and b was used longest ago.
	get("c", 4)
	get("a", 4)
	get("c", 4)
	count(1)
	get("b", 4)
	count(1)
	if c.size > 10 || len(c.items) != c.order.Len() {
		t.Fatalf("the cache holds %d bytes in %d and %d entries", c.size, len(c.items), c.order.Len())
	}
	// One that does not fit at all is made and not kept.
	if len(get("d", 11)) != 11 || c.size != 0 || len(c.items) != 0 {
		t.Fatalf("the cache holds %d bytes in %d entries", c.size, len(c.items))
	}
}

func TestDrawnCacheDrawsOnceForMany(t *testing.T) {
	c := newDrawnCache(100)
	var draws atomic.Int32
	release := make(chan struct{})
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			data, err := c.get("a", func() ([]byte, error) {
				draws.Add(1)
				<-release
				return []byte("x"), nil
			})
			if err != nil || string(data) != "x" {
				t.Errorf("got %q, %v", data, err)
			}
		})
	}
	close(release)
	wg.Wait()
	if draws.Load() != 1 {
		t.Fatalf("drawn %d times", draws.Load())
	}
}

func TestDrawnCacheForgetsFailures(t *testing.T) {
	c := newDrawnCache(100)
	broken := errors.New("broken")
	if _, err := c.get("a", func() ([]byte, error) { return nil, broken }); err != broken {
		t.Fatalf("err = %v", err)
	}
	func() {
		defer func() { recover() }()
		c.get("a", func() ([]byte, error) { panic("broken") })
	}()
	if data, err := c.get("a", func() ([]byte, error) { return []byte("x"), nil }); err != nil || string(data) != "x" {
		t.Fatalf("got %q, %v", data, err)
	}
}
