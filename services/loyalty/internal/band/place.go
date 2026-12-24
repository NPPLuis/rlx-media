package band

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

const (
	// inside is the side of an icon, or of a cut-out picture, on a stamp with
	// a shape. Its corners then stay inside a circle.
	inside = 0.62
	// outline is the width of an empty place's outline.
	outline = 0.05
	// corner is the radius of a rounded square's corners.
	corner = 0.24
	// faded is how much of a stamp shows in a place that waits for it, in
	// percent.
	faded = 30
)

// sprites draws one stamp and one empty place, `side` pixels wide and high.
func sprites(side int, style Style, pictures Pictures) (stamp, empty *image.RGBA, err error) {
	var icon *image.Alpha
	if pictures.Stamp == nil {
		if icon, err = loadIcon(style.Icon); err != nil {
			return nil, nil, err
		}
	}
	whole := image.Rect(0, 0, side, side)
	middle := whole
	if style.Shape != NoShape {
		middle = whole.Inset(int(float64(side) * (1 - inside) / 2))
	}
	shape := mask(side, style.Shape, 0)
	// mark draws the icon or the picture, without the shape's color behind it.
	mark := func(dst *image.RGBA, ink color.RGBA) {
		if icon == nil {
			place(dst, middle, pictures.Stamp, style.Shape, shape)
			return
		}
		tint(dst, scaleMask(icon, side, middle), ink)
	}

	stamp = image.NewRGBA(whole)
	if style.Shape == NoShape {
		mark(stamp, style.Stamp)
	} else {
		tint(stamp, shape, style.Stamp)
		mark(stamp, readable(style.Background, style.Stamp))
	}

	empty = image.NewRGBA(whole)
	switch style.EmptyKind {
	case EmptyPicture:
		place(empty, whole, pictures.Empty, style.Shape, shape)
	case EmptyFaded:
		draw.DrawMask(empty, empty.Rect, stamp, image.Point{}, image.NewUniform(color.Alpha{faded * 255 / 100}), image.Point{}, draw.Src)
	case EmptyOutline:
		ring := mask(side, style.Shape, max(outline*float64(side), 1))
		if style.Shape == NoShape {
			ring = silhouette(stamp)
		}
		tint(empty, ring, style.Empty)
	}
	return stamp, empty, nil
}

// place draws a picture in a place. One without see-through parts, such as a
// photo, fills the shape and is cut to it. A cut-out, such as most logos, has
// an outline of its own and is drawn whole, inside box.
func place(dst *image.RGBA, box image.Rectangle, picture image.Image, shape Shape, clip *image.Alpha) {
	if shape == NoShape || !opaque(picture) {
		contain(dst, box, picture)
		return
	}
	layer := image.NewRGBA(dst.Rect)
	cover(layer, picture)
	draw.DrawMask(dst, dst.Rect, layer, image.Point{}, clip, image.Point{}, draw.Over)
}

// opaque tells whether a picture hides everything behind it.
func opaque(picture image.Image) bool {
	o, ok := picture.(interface{ Opaque() bool })
	return ok && o.Opaque()
}

// mask is the area of a shape: all of it, or only an outline `line` pixels
// wide along its inner edge.
func mask(side int, shape Shape, line float64) *image.Alpha {
	out := image.NewAlpha(image.Rect(0, 0, side, side))
	radius := 0.0
	switch shape {
	case Circle:
		radius = float64(side) / 2
	case Rounded:
		radius = corner * float64(side)
	}
	for y := range side {
		for x := range side {
			c := coverage(x, y, side, radius, 0)
			if line > 0 {
				c -= coverage(x, y, side, radius, line)
			}
			out.SetAlpha(x, y, color.Alpha{uint8(c*255 + 0.5)})
		}
	}
	return out
}

// coverage is how much of the pixel at x, y lies in a square with rounded
// corners that fills the place but for `inset` pixels on every side, 0 to 1.
// It goes by the distance from the pixel's center to the square's edge.
func coverage(x, y, side int, radius, inset float64) float64 {
	half := float64(side) / 2
	radius = max(radius-inset, 0)
	dx := math.Abs(float64(x)+0.5-half) - (half - inset - radius)
	dy := math.Abs(float64(y)+0.5-half) - (half - inset - radius)
	distance := math.Hypot(max(dx, 0), max(dy, 0)) + min(max(dx, dy), 0) - radius
	return min(max(0.5-distance, 0), 1)
}

// tint paints the masked area in one color.
func tint(dst *image.RGBA, mask *image.Alpha, ink color.RGBA) {
	draw.DrawMask(dst, dst.Rect, image.NewUniform(ink), image.Point{}, mask, image.Point{}, draw.Over)
}

// silhouette is the area an image covers.
func silhouette(src *image.RGBA) *image.Alpha {
	out := image.NewAlpha(src.Rect)
	draw.Draw(out, out.Rect, src, src.Rect.Min, draw.Src)
	return out
}
