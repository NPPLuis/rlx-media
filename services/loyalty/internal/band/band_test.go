package band

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

var update = flag.Bool("update", false, "write the reference images in testdata instead of comparing with them")

func hex(s string) color.RGBA {
	c, err := Hex(s)
	if err != nil {
		panic(err)
	}
	return c
}

// plain is a style with nothing unusual in it, for tests to change.
func plain() Style {
	return Style{
		Background: hex("#3b2417"), Stamp: hex("#f3d9a4"), Empty: hex("#b98d5e"), Overlay: hex("#3b2417"),
		Shape: Circle, Icon: "coffee", EmptyKind: EmptyOutline, Align: Center, Scale: 1,
	}
}

// photo is an opaque picture: a sun over two hills.
func photo(w, h int) image.Image {
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.NRGBA{120, uint8(170 + 60*y/h), 235, 255}
			switch dx, dy := x-w*3/4, y-h/3; {
			case dx*dx+dy*dy < h*h/36:
				c = color.NRGBA{255, 214, 90, 255}
			case y > h*2/3+(x-w/4)*(x-w/4)/(2*w):
				c = color.NRGBA{38, 110, 70, 255}
			case y > h*3/4+(x-w*3/4)*(x-w*3/4)/(2*w):
				c = color.NRGBA{66, 150, 90, 255}
			}
			out.SetNRGBA(x, y, c)
		}
	}
	return out
}

// cutout is a wide logo on a see-through background: a ring and a bar.
func cutout(c color.NRGBA) image.Image {
	const w, h = 240, 160
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			d := (x-80)*(x-80) + (y-80)*(y-80)
			if (d < 80*80 && d > 50*50) || (x > 170 && x < 200) {
				out.SetNRGBA(x, y, c)
			}
		}
	}
	return out
}

type tile struct {
	name     string
	size     Size
	style    Style
	pictures Pictures
	required int
	filled   int
}

// TestReferenceImages compares bands with the sheets in testdata, where every
// tile is one band. After a change to the drawing that is meant, look at the
// sheets that `go test ./internal/band -update` writes before committing them.
func TestReferenceImages(t *testing.T) {
	counts := []struct{ required, filled int }{{3, 1}, {8, 5}, {12, 7}}

	// Google's proportions at a quarter of the size keep the sheets small.
	small := Size{Google.Width / 4, Google.Height / 4}

	var shapes, layouts, tallLayouts, automatic, places []tile
	for _, n := range counts {
		for i, shape := range []Shape{Circle, Rounded, Square, NoShape} {
			s := plain()
			s.Shape, s.Icon = shape, []string{"coffee", "star", "scissors", "heart"}[i]
			shapes = append(shapes, tile{fmt.Sprintf("%d %s", n.required, shape), Apple1x, s, Pictures{}, n.required, n.filled})
		}
		for _, rows := range []int{AutoRows, 1, 2} {
			for _, align := range []Align{Left, Center, Right} {
				s := plain()
				s.Rows, s.Align, s.Scale = rows, align, 0.8
				name := fmt.Sprintf("%d in %d rows %s", n.required, rows, align)
				layouts = append(layouts, tile{name, Apple1x, s, Pictures{}, n.required, n.filled})
				tallLayouts = append(tallLayouts, tile{name, small, s, Pictures{}, n.required, n.filled})
			}
		}
	}
	for required := 3; required <= 12; required++ {
		for _, size := range []Size{small, Apple1x} {
			automatic = append(automatic, tile{fmt.Sprintf("%d in %dx%d", required, size.Width, size.Height), size, plain(), Pictures{}, required, required / 2})
		}
	}

	full, waiting := cutout(color.NRGBA{120, 40, 30, 255}), cutout(color.NRGBA{255, 255, 255, 90})
	for _, stamp := range []struct {
		name    string
		picture image.Image
	}{{"icon", nil}, {"photo", photo(300, 200)}, {"cutout", full}} {
		for _, shape := range []Shape{Circle, NoShape} {
			for _, kind := range []EmptyKind{EmptyOutline, EmptyFaded, EmptyPicture} {
				s := plain()
				s.Shape, s.EmptyKind = shape, kind
				p := Pictures{Stamp: stamp.picture, Empty: waiting}
				places = append(places, tile{fmt.Sprintf("%s %s %s", stamp.name, shape, kind), Apple1x, s, p, 5, 2})
			}
		}
	}

	// One style in every size, with a picture behind it.
	over := plain()
	over.Shape, over.OverlayOpacity = Rounded, 0.55
	behind := Pictures{Background: photo(1125, 885)}
	sizes := []tile{
		{"google", Google, over, behind, 8, 5}, {"apple 3x", Apple3x, over, behind, 8, 5},
		{"apple 2x", Apple2x, over, behind, 8, 5}, {"apple 1x", Apple1x, over, behind, 8, 5},
	}

	for _, sheet := range []struct {
		file    string
		columns int
		tiles   []tile
	}{
		{"shapes.png", 4, shapes}, {"layouts-apple.png", 3, layouts}, {"layouts-google.png", 3, tallLayouts},
		{"automatic.png", 2, automatic}, {"places.png", 3, places}, {"sizes.png", 1, sizes},
	} {
		t.Run(sheet.file, func(t *testing.T) { compare(t, sheet.file, sheet.columns, sheet.tiles) })
	}
}

func compare(t *testing.T, file string, columns int, tiles []tile) {
	path := filepath.Join("testdata", file)
	drawn := make([]*image.RGBA, len(tiles))
	at := make([]image.Point, len(tiles))
	var whole image.Rectangle
	for i, tile := range tiles {
		b, err := New(tile.size, tile.style, tile.pictures, tile.required)
		if err != nil {
			t.Fatalf("%s: %v", tile.name, err)
		}
		drawn[i] = b.Draw(tile.filled)
		if i%columns != 0 {
			at[i] = image.Pt(at[i-1].X+tiles[i-1].size.Width, at[i-1].Y)
		} else if i > 0 {
			at[i] = image.Pt(0, whole.Max.Y)
		}
		whole = whole.Union(drawn[i].Rect.Add(at[i]))
	}

	if *update {
		out := image.NewRGBA(whole)
		for i, d := range drawn {
			draw.Draw(out, d.Rect.Add(at[i]), d, image.Point{}, draw.Src)
		}
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(f, out); err != nil {
			t.Fatal(err)
		}
		return
	}

	want := readPNG(t, path)
	if want.Bounds() != whole {
		t.Fatalf("%s is %v, want %v; run with -update", path, want.Bounds(), whole)
	}
	for i, tile := range tiles {
		t.Run(tile.name, func(t *testing.T) {
			// Processors round differently by a step or two.
			if off, where := furthest(drawn[i], want, at[i]); off > 2 {
				t.Errorf("differs from %s by up to %d of 255, at %v of the band", path, off, where)
			}
		})
	}
}

// furthest is the largest difference in any channel between a band and the
// tile at `at` of a sheet, and where it is.
func furthest(got *image.RGBA, sheet image.Image, at image.Point) (int, image.Point) {
	worst, where := 0, image.Point{}
	for y := range got.Rect.Dy() {
		for x := range got.Rect.Dx() {
			a := got.RGBAAt(x, y)
			b := color.RGBAModel.Convert(sheet.At(at.X+x, at.Y+y)).(color.RGBA)
			for _, d := range []int{int(a.R) - int(b.R), int(a.G) - int(b.G), int(a.B) - int(b.B), int(a.A) - int(b.A)} {
				if d = max(d, -d); d > worst {
					worst, where = d, image.Pt(x, y)
				}
			}
		}
	}
	return worst, where
}

func readPNG(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestDrawFillsThePlacesInOrder(t *testing.T) {
	s := plain()
	s.Shape, s.Icon = Square, "check"
	b, err := New(Google, s, Pictures{}, 8)
	if err != nil {
		t.Fatal(err)
	}
	for _, filled := range []int{-1, 0, 3, 8, 9} {
		img := b.Draw(filled)
		for i, at := range b.places {
			// Just inside the corner a stamp shows its own color and an empty place its outline.
			want := s.Empty
			if i < filled {
				want = s.Stamp
			}
			if got := img.RGBAAt(at.X+1, at.Y+1); got != want {
				t.Errorf("%d filled, place %d: color %v, want %v", filled, i, got, want)
			}
		}
	}
}

func TestFilled(t *testing.T) {
	tests := []struct {
		name             string
		stamps, required int
		reward           bool
		want             int
	}{
		{"new card", 0, 8, false, 0},
		{"some stamps", 3, 8, false, 3},
		{"round over, reward waiting", 0, 8, true, 8},
		{"next round started, reward waiting", 1, 8, true, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Filled(tt.stamps, tt.required, tt.reward); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

// A Loyalty card artboard of the Design app, 1125 by 885, shows whole in the
// Google band. The app draws lines at rows 227 and 658, where Apple's lower
// band ends. See web/src/lib/design/formats.ts.
func TestAppleKeepsTheSafeZoneOfADesign(t *testing.T) {
	red, blue := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}
	design := image.NewNRGBA(image.Rect(0, 0, 1125, 885))
	draw.Draw(design, design.Rect, image.NewUniform(red), image.Point{}, draw.Src)
	// One row more at the top: the band is an even 432 rows of an odd 885.
	draw.Draw(design, image.Rect(0, 226, 1125, 658), image.NewUniform(blue), image.Point{}, draw.Src)

	for _, tt := range []struct {
		size Size
		edge color.RGBA
	}{{Google, color.RGBA{R: 255, A: 255}}, {Apple3x, color.RGBA{B: 255, A: 255}}} {
		img := background(tt.size, plain(), design)
		for _, y := range []int{0, tt.size.Height - 1} {
			if got := img.RGBAAt(tt.size.Width/2, y); got != tt.edge {
				t.Errorf("%v: row %d is %v, want %v", tt.size, y, got, tt.edge)
			}
		}
	}
}

func TestOverlayNeedsAPicture(t *testing.T) {
	s := plain()
	s.Overlay, s.OverlayOpacity = hex("#ffffff"), 1
	if got := background(Google, s, nil).RGBAAt(0, 0); got != s.Background {
		t.Errorf("without a picture the band is %v, want the card's color %v", got, s.Background)
	}
	if got := background(Google, s, photo(30, 10)).RGBAAt(0, 0); got != s.Overlay {
		t.Errorf("under a solid overlay the band is %v, want %v", got, s.Overlay)
	}
}

func TestNewRefusesWhatItCannotDraw(t *testing.T) {
	tests := map[string]func(*Size, *Style, *int){
		"no width":            func(z *Size, _ *Style, _ *int) { z.Width = 0 },
		"no stamps":           func(_ *Size, _ *Style, n *int) { *n = 0 },
		"unknown shape":       func(_ *Size, s *Style, _ *int) { s.Shape = "hexagon" },
		"unknown icon":        func(_ *Size, s *Style, _ *int) { s.Icon = "../band" },
		"unknown empty place": func(_ *Size, s *Style, _ *int) { s.EmptyKind = "" },
		"no empty picture":    func(_ *Size, s *Style, _ *int) { s.EmptyKind = EmptyPicture },
		"unknown alignment":   func(_ *Size, s *Style, _ *int) { s.Align = "top" },
		"three rows":          func(_ *Size, s *Style, _ *int) { s.Rows = 3 },
		"no scale":            func(_ *Size, s *Style, _ *int) { s.Scale = 0 },
		"scale over 1":        func(_ *Size, s *Style, _ *int) { s.Scale = 1.1 },
		"opacity over 1":      func(_ *Size, s *Style, _ *int) { s.OverlayOpacity = 1.5 },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			size, style, required := Google, plain(), 8
			change(&size, &style, &required)
			if _, err := New(size, style, Pictures{}, required); err == nil {
				t.Error("no error")
			}
		})
	}
	if _, err := New(Google, plain(), Pictures{Background: image.NewRGBA(image.Rectangle{})}, 8); err == nil {
		t.Error("no error for a picture without pixels")
	}
}

func TestIcons(t *testing.T) {
	names := Icons()
	if !slices.Contains(names, "coffee") || !slices.IsSorted(names) {
		t.Fatalf("icons = %v", names)
	}
	for _, name := range names {
		icon, err := loadIcon(name)
		if err != nil {
			t.Error(err)
			continue
		}
		if icon.Rect != image.Rect(0, 0, 256, 256) || slices.Max(icon.Pix) < 250 || icon.Pix[0] != 0 {
			t.Errorf("%s is not white on black at 256 pixels: %v", name, icon.Rect)
		}
	}
}
