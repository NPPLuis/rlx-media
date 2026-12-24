package band

import (
	"image/color"
	"math"
	"testing"
)

func TestHex(t *testing.T) {
	tests := []struct {
		in   string
		want color.RGBA
		ok   bool
	}{
		{"#ff8000", color.RGBA{255, 128, 0, 255}, true},
		{"#FF8000", color.RGBA{255, 128, 0, 255}, true},
		{"ff8000", color.RGBA{}, false},
		{"#fff", color.RGBA{}, false},
		{"#ff800", color.RGBA{}, false},
		{"#+f8000", color.RGBA{}, false},
		{"#gg0000", color.RGBA{}, false},
		{"", color.RGBA{}, false},
	}
	for _, tt := range tests {
		got, err := Hex(tt.in)
		if got != tt.want || (err == nil) != tt.ok {
			t.Errorf("Hex(%q) = %v, %v", tt.in, got, err)
		}
	}
}

func TestContrast(t *testing.T) {
	// Ratios as the WCAG formula gives them.
	tests := []struct {
		a, b string
		want float64
	}{
		{"#000000", "#ffffff", 21}, {"#ffffff", "#ffffff", 1}, {"#777777", "#ffffff", 4.48}, {"#ff0000", "#ffffff", 4.00},
	}
	for _, tt := range tests {
		if got := contrast(hex(tt.a), hex(tt.b)); math.Abs(got-tt.want) > 0.005 {
			t.Errorf("contrast(%s, %s) = %.3f, want %.2f", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestReadable(t *testing.T) {
	tests := []struct {
		name, wanted, on, want string
	}{
		{"stands out", "#3b2417", "#f3d9a4", "#3b2417"},
		{"too close on a light stamp", "#ffffff", "#f3d9a4", "#000000"},
		{"too close on a dark stamp", "#101010", "#3b2417", "#ffffff"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := readable(hex(tt.wanted), hex(tt.on)); got != hex(tt.want) {
				t.Errorf("got %v, want %s", got, tt.want)
			}
		})
	}
}
