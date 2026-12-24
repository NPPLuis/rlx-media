package band

import (
	"fmt"
	"image"
	"testing"
)

func TestLayout(t *testing.T) {
	for _, size := range []Size{Google, Apple1x, Apple2x, Apple3x} {
		for required := 3; required <= 12; required++ {
			for _, rows := range []int{AutoRows, 1, 2} {
				for _, align := range []Align{Left, Center, Right} {
					for _, scale := range []float64{0.4, 1} {
						t.Run(fmt.Sprintf("%dx%d/%d in %d rows %s at %v", size.Width, size.Height, required, rows, align, scale), func(t *testing.T) {
							side, places := layout(size, required, rows, align, scale)
							checkLayout(t, size, required, rows, align, side, places)
						})
					}
				}
			}
		}
	}
}

func checkLayout(t *testing.T, size Size, required, rows int, align Align, side int, places []image.Point) {
	if len(places) != required {
		t.Fatalf("%d places, want %d", len(places), required)
	}
	edge := size.Height / 10
	room := image.Rect(edge, edge, size.Width-edge, size.Height-edge)
	lines := map[int]image.Rectangle{}
	for i, at := range places {
		r := image.Rect(0, 0, side, side).Add(at)
		if !r.In(room) {
			t.Errorf("place %d at %v leaves the margins %v", i, r, room)
		}
		for j, other := range places[:i] {
			if r.Overlaps(image.Rect(0, 0, side, side).Add(other)) {
				t.Errorf("places %d and %d overlap", j, i)
			}
		}
		lines[at.Y] = lines[at.Y].Union(r)
	}

	if rows != AutoRows && len(lines) != rows {
		t.Errorf("%d rows, want %d", len(lines), rows)
	}
	for _, line := range lines {
		before, after := line.Min.X, size.Width-line.Max.X
		switch {
		case align == Left && before != edge, align == Right && after != edge, align == Center && max(before-after, after-before) > 1:
			t.Errorf("row from %d to %d of %d is not aligned %s", line.Min.X, line.Max.X, size.Width, align)
		}
	}
}

// The rows a person would choose for 3 to 12 stamps: full rows where there are
// some, and as few as keep the stamps large.
func TestAutoRows(t *testing.T) {
	tests := []struct {
		sizes []Size
		want  []int
	}{
		{[]Size{Google}, []int{1, 2, 2, 2, 2, 2, 3, 2, 3, 3}},
		// The same at every density, or a card would change with the phone.
		{[]Size{Apple1x, Apple2x, Apple3x}, []int{1, 1, 1, 1, 1, 2, 2, 2, 2, 2}},
	}
	for _, tt := range tests {
		for _, size := range tt.sizes {
			for i, want := range tt.want {
				if got := autoRows(size, i+3); got != want {
					t.Errorf("%dx%d, %d stamps: %d rows, want %d", size.Width, size.Height, i+3, got, want)
				}
			}
		}
	}
}
