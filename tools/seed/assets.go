package main

import (
	"bytes"
	"fmt"
	"html"
	"image"
	stdcolor "image/color"
	"image/png"
	"strconv"
	"strings"
)

// logoSVG draws a simple monogram: the brand's initial on a circle of its
// dark color, with an accent ring.
func logoSVG(b brand) []byte {
	dark := b.Colors[darkColor].Hex
	light := b.Colors[lightColor].Hex
	accent := b.Colors[accentColor].Hex
	return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 256 256" width="256" height="256">
  <title>%s</title>
  <circle cx="128" cy="128" r="120" fill="%s"/>
  <circle cx="128" cy="128" r="100" fill="none" stroke="%s" stroke-width="6"/>
  <text x="128" y="128" dy="0.35em" text-anchor="middle" font-family="Georgia, serif" font-size="112" font-weight="600" fill="%s">%s</text>
</svg>
`, html.EscapeString(b.Name), dark, accent, light, html.EscapeString(b.Initials)))
}

// paletteSVG is a sheet with one swatch per brand color, named and labelled
// with its hex code.
func paletteSVG(b brand) []byte {
	const swatch, gap, label = 160, 24, 56
	width := len(b.Colors)*(swatch+gap) + gap
	height := swatch + label + 2*gap
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d">`+"\n", width, height, width, height)
	fmt.Fprintf(&sb, "  <title>%s colors</title>\n", html.EscapeString(b.Name))
	fmt.Fprintf(&sb, `  <rect width="%d" height="%d" fill="#ffffff"/>`+"\n", width, height)
	for i, c := range b.Colors {
		x := gap + i*(swatch+gap)
		fmt.Fprintf(&sb, `  <rect x="%d" y="%d" width="%d" height="%d" rx="12" fill="%s" stroke="#d4d4d4"/>`+"\n", x, gap, swatch, swatch, c.Hex)
		fmt.Fprintf(&sb, `  <text x="%d" y="%d" font-family="Helvetica, Arial, sans-serif" font-size="18" fill="#171717">%s</text>`+"\n", x, gap+swatch+26, html.EscapeString(c.Name))
		fmt.Fprintf(&sb, `  <text x="%d" y="%d" font-family="Menlo, monospace" font-size="15" fill="#525252">%s</text>`+"\n", x, gap+swatch+48, c.Hex)
	}
	sb.WriteString("</svg>\n")
	return []byte(sb.String())
}

// patternPNG is a 720 by 720 pattern of diagonal stripes and dots in the
// brand's colors.
func patternPNG(b brand) ([]byte, error) {
	const size, stripe, cell = 720, 60, 90
	cols := make([]stdcolor.RGBA, len(b.Colors))
	for i, c := range b.Colors {
		rgba, err := parseHex(c.Hex)
		if err != nil {
			return nil, err
		}
		cols[i] = rgba
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			c := cols[lightColor]
			if ((x+y)/stripe)%3 == 0 {
				c = cols[extraColor%len(cols)]
			}
			// A dot in the middle of every cell.
			dx, dy := x%cell-cell/2, y%cell-cell/2
			if dx*dx+dy*dy <= 14*14 {
				c = cols[accentColor]
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// parseHex reads a color of the form #1a2b3c.
func parseHex(hex string) (stdcolor.RGBA, error) {
	if len(hex) != 7 || hex[0] != '#' {
		return stdcolor.RGBA{}, fmt.Errorf("not a hex color: %q", hex)
	}
	v, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		return stdcolor.RGBA{}, fmt.Errorf("not a hex color: %q", hex)
	}
	return stdcolor.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}, nil
}

// fileContent makes the bytes of a sample file.
func fileContent(b brand, f file) ([]byte, error) {
	switch f.Kind {
	case paletteFile:
		return paletteSVG(b), nil
	case patternFile:
		return patternPNG(b)
	default:
		return []byte(f.Text), nil
	}
}
