// Package band draws the band of a loyalty card: the wide picture that shows
// how many stamps the card has. The card's web page, Google Wallet (as the
// hero image) and Apple Wallet (as the strip) all show images made here, and
// so does the editor's preview, so there is one drawing of a card everywhere.
//
// A band is drawn bottom to top: the card's color, the background picture, an
// overlay color over that picture, the empty places and the stamps.
package band

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"slices"

	xdraw "golang.org/x/image/draw"
)

// Size is the size of a band in pixels.
type Size struct{ Width, Height int }

// The sizes the wallets take. Google shows the picture as wide as the card, and
// its guide for loyalty cards asks for this one and against a thin strip:
// https://developers.google.com/wallet/retail/loyalty-cards/resources/brand-guidelines
// Apple's strip is the same picture at three densities.
var (
	Google  = Size{1032, 812}
	Apple1x = Size{375, 144}
	Apple2x = Size{750, 288}
	Apple3x = Size{1125, 432}
)

// Shape is the outline of a place for a stamp.
type Shape string

// The shapes. NoShape leaves the stamp's icon or picture on its own.
const (
	Circle  Shape = "circle"
	Rounded Shape = "rounded"
	Square  Shape = "square"
	NoShape Shape = "none"
)

// EmptyKind is how a place without a stamp looks.
type EmptyKind string

// The looks of an empty place.
const (
	// EmptyOutline draws the shape's outline in the empty color. Without a
	// shape it draws the stamp's silhouette in that color instead.
	EmptyOutline EmptyKind = "outline"
	// EmptyFaded draws the stamp itself, nearly transparent.
	EmptyFaded EmptyKind = "faded"
	// EmptyPicture draws Pictures.Empty, as large as the place.
	EmptyPicture EmptyKind = "picture"
)

// Align is where the rows of stamps sit in the band.
type Align string

// The alignments.
const (
	Left   Align = "left"
	Center Align = "center"
	Right  Align = "right"
)

// AutoRows picks the rows, up to three, by the number of stamps and the
// proportions of the band.
const AutoRows = 0

// Style is how a brand wants its band to look.
type Style struct {
	// Background is the card's color, and the band's where no picture covers it.
	Background color.RGBA
	// Stamp fills the shape of a stamp, or draws the icon when there is no
	// shape. It does not show with a picture and no shape.
	Stamp color.RGBA
	// Empty is the color of an EmptyOutline.
	Empty color.RGBA
	// Overlay is laid over the background picture at OverlayOpacity, 0 to 1,
	// so stamps stay readable on it. It does nothing without a picture.
	Overlay        color.RGBA
	OverlayOpacity float64

	Shape Shape
	// Icon is one of Icons. A picture in Pictures.Stamp takes its place.
	Icon      string
	EmptyKind EmptyKind

	// Rows is AutoRows, 1 or 2.
	Rows  int
	Align Align
	// Scale is the size of the stamps as a share of the largest that fits,
	// above 0 and up to 1.
	Scale float64
}

// Pictures are the brand's own images. Each may be nil, except that Empty is
// needed when the style's EmptyKind is EmptyPicture.
type Pictures struct {
	Stamp, Empty, Background image.Image
}

// Band is a style laid out for one size and number of stamps, ready to be
// drawn with any of them filled. It is safe for concurrent use.
type Band struct {
	base   *image.RGBA
	stamp  *image.RGBA
	empty  *image.RGBA
	places []image.Point
}

// New prepares the bands of a card that takes `required` stamps.
func New(size Size, style Style, pictures Pictures, required int) (*Band, error) {
	if err := check(size, style, pictures, required); err != nil {
		return nil, err
	}
	diameter, places := layout(size, required, style.Rows, style.Align, style.Scale)
	stamp, empty, err := sprites(diameter, style, pictures)
	if err != nil {
		return nil, err
	}
	return &Band{base: background(size, style, pictures.Background), stamp: stamp, empty: empty, places: places}, nil
}

// Draw returns the band with the first `filled` places stamped.
func (b *Band) Draw(filled int) *image.RGBA {
	out := image.NewRGBA(b.base.Rect)
	copy(out.Pix, b.base.Pix)
	for i, at := range b.places {
		sprite := b.empty
		if i < filled {
			sprite = b.stamp
		}
		draw.Draw(out, sprite.Rect.Add(at), sprite, image.Point{}, draw.Over)
	}
	return out
}

// Filled is how many places a card shows stamped. A card whose round is over
// starts the next one at 0 stamps, but while the reward it earned waits to be
// used it shows the full band.
func Filled(stamps, required int, reward bool) int {
	if stamps == 0 && reward {
		return required
	}
	return stamps
}

func check(size Size, style Style, pictures Pictures, required int) error {
	switch {
	case size.Width < 1 || size.Height < 1:
		return fmt.Errorf("band: size %dx%d", size.Width, size.Height)
	case required < 1:
		return fmt.Errorf("band: %d stamps", required)
	case !slices.Contains([]Shape{Circle, Rounded, Square, NoShape}, style.Shape):
		return fmt.Errorf("band: unknown shape %q", style.Shape)
	case !slices.Contains([]EmptyKind{EmptyOutline, EmptyFaded, EmptyPicture}, style.EmptyKind):
		return fmt.Errorf("band: unknown empty place %q", style.EmptyKind)
	case style.EmptyKind == EmptyPicture && pictures.Empty == nil:
		return errors.New("band: no picture for the empty places")
	case !slices.Contains([]Align{Left, Center, Right}, style.Align):
		return fmt.Errorf("band: unknown alignment %q", style.Align)
	case style.Rows < AutoRows || style.Rows > 2:
		return fmt.Errorf("band: %d rows", style.Rows)
	case !(style.Scale > 0 && style.Scale <= 1):
		return fmt.Errorf("band: scale %v", style.Scale)
	case !(style.OverlayOpacity >= 0 && style.OverlayOpacity <= 1):
		return fmt.Errorf("band: overlay opacity %v", style.OverlayOpacity)
	}
	for _, picture := range []image.Image{pictures.Stamp, pictures.Empty, pictures.Background} {
		if picture != nil && picture.Bounds().Empty() {
			return errors.New("band: a picture has no pixels")
		}
	}
	return nil
}

// background draws what lies under the stamps.
func background(size Size, style Style, picture image.Image) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, size.Width, size.Height))
	draw.Draw(out, out.Rect, image.NewUniform(style.Background), image.Point{}, draw.Src)
	if picture == nil {
		return out
	}
	cover(out, picture)
	overlay := color.NRGBA{style.Overlay.R, style.Overlay.G, style.Overlay.B, uint8(style.OverlayOpacity*255 + 0.5)}
	draw.Draw(out, out.Rect, image.NewUniform(overlay), image.Point{}, draw.Over)
	return out
}

// cover draws the middle of src over all of dst, cropping the sides that stick
// out and never stretching it.
func cover(dst *image.RGBA, src image.Image) {
	from, to := src.Bounds(), dst.Rect
	if w := from.Dy() * to.Dx() / to.Dy(); w < from.Dx() {
		from.Min.X += (from.Dx() - w) / 2
		from.Max.X = from.Min.X + max(w, 1)
	} else {
		h := from.Dx() * to.Dy() / to.Dx()
		from.Min.Y += (from.Dy() - h) / 2
		from.Max.Y = from.Min.Y + max(h, 1)
	}
	xdraw.CatmullRom.Scale(dst, to, src, from, draw.Over, nil)
}

// contain draws all of src inside box, as large as it fits and centered.
func contain(dst *image.RGBA, box image.Rectangle, src image.Image) {
	from := src.Bounds()
	w, h := box.Dx(), box.Dy()
	if from.Dx()*h > from.Dy()*w {
		h = max(from.Dy()*w/from.Dx(), 1)
	} else {
		w = max(from.Dx()*h/from.Dy(), 1)
	}
	to := image.Rect(0, 0, w, h).Add(box.Min).Add(image.Pt((box.Dx()-w)/2, (box.Dy()-h)/2))
	xdraw.CatmullRom.Scale(dst, to, src, from, draw.Over, nil)
}
