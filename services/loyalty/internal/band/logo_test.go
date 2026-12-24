package band

import (
	"image"
	"image/color"
	"testing"
)

func TestLogo(t *testing.T) {
	style := plain()
	cream := style.Stamp
	mark := cutout(color.NRGBA{120, 40, 30, 255})
	clear := color.RGBA{}

	square := func(logo image.Image, behind color.RGBA) *image.RGBA {
		t.Helper()
		out, err := Logo(660, style, behind, logo)
		if err != nil {
			t.Fatal(err)
		}
		if out.Rect != image.Rect(0, 0, 660, 660) || !out.Opaque() {
			t.Fatalf("a wallet logo of %v, opaque %v", out.Rect, out.Opaque())
		}
		return out
	}
	if got := square(mark, cream).RGBAAt(0, 0); got != cream {
		t.Errorf("behind a cut-out logo: %v, want %v", got, cream)
	}
	if got := square(photo(300, 200), cream).RGBAAt(0, 0); got == cream {
		t.Error("a photo does not fill the square")
	}
	if got := square(nil, clear).RGBAAt(0, 0); got != cream {
		t.Errorf("without a logo: %v, want the stamp color %v", got, cream)
	}

	tests := []struct {
		name   string
		logo   image.Image
		behind color.RGBA
		width  int
		corner color.RGBA
	}{
		{"shows on the card", mark, style.Background, 225, clear},
		{"needs a color behind it", mark, cream, 150, clear},
		{"a photo", photo(300, 200), style.Background, 150, clear},
		{"no logo", nil, style.Background, 150, clear},
		{"very wide", image.NewNRGBA(image.Rect(0, 0, 2000, 100)), style.Background, 480, clear},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := WideLogo(480, 150, style, tt.behind, tt.logo)
			if err != nil {
				t.Fatal(err)
			}
			if out.Rect != image.Rect(0, 0, tt.width, 150) {
				t.Errorf("size %v, want %d by 150", out.Rect, tt.width)
			}
			if got := out.RGBAAt(0, 0); got != tt.corner {
				t.Errorf("corner %v, want %v", got, tt.corner)
			}
		})
	}
}
