package band

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
)

// Hex reads a color written as #rrggbb.
func Hex(s string) (color.RGBA, error) {
	if len(s) == 7 && s[0] == '#' {
		if n, err := strconv.ParseUint(s[1:], 16, 24); err == nil {
			return color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}, nil
		}
	}
	return color.RGBA{}, fmt.Errorf("band: %q is not a #rrggbb color", s)
}

// readable is the color an icon takes on a stamp: the wanted one, so the icon
// looks cut out of the stamp, unless it is too close to the stamp's color to
// be seen. Then it is black or white, whichever stands out more.
func readable(wanted, on color.RGBA) color.RGBA {
	// 3 to 1 is what WCAG asks of graphics.
	if contrast(wanted, on) >= 3 {
		return wanted
	}
	black, white := color.RGBA{A: 255}, color.RGBA{255, 255, 255, 255}
	if contrast(black, on) > contrast(white, on) {
		return black
	}
	return white
}

// contrast is the WCAG contrast ratio of two colors, 1 to 21.
func contrast(a, b color.RGBA) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func luminance(c color.RGBA) float64 {
	channel := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}
