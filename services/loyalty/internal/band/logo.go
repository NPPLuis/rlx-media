package band

import (
	"image"
	"image/color"
)

// Logo draws what a wallet shows for the brand as a square: its logo over the
// color `behind`, or the card's icon on the stamp color for a brand without a
// logo. A cut-out logo stays inside the circle Google cuts out of the square.
func Logo(side int, style Style, behind color.RGBA, logo image.Image) (*image.RGBA, error) {
	style.Shape = Square
	return logoOn(side, style, behind, logo)
}

// WideLogo draws the logo for the corner of an Apple pass, `height` pixels high
// and at most `width` wide. A logo that shows on the card itself, because
// `behind` is the card's color, keeps its proportions and see-through parts.
// Any other is a rounded square.
func WideLogo(width, height int, style Style, behind color.RGBA, logo image.Image) (*image.RGBA, error) {
	if logo == nil || behind != style.Background || opaque(logo) {
		style.Shape = Rounded
		return logoOn(height, style, behind, logo)
	}
	from := logo.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, min(max(from.Dx()*height/from.Dy(), 1), width), height))
	contain(out, out.Rect, logo)
	return out, nil
}

// logoOn draws the logo the way a stamp carries a picture.
func logoOn(side int, style Style, behind color.RGBA, logo image.Image) (*image.RGBA, error) {
	if logo != nil {
		style.Stamp = behind
	}
	style.EmptyKind = EmptyOutline
	drawn, _, err := sprites(side, style, Pictures{Stamp: logo})
	return drawn, err
}
