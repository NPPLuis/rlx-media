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

	want := rows
	if rows == AutoRows {
		want = 1
		if required > 6 {
			want = 2
		}
	}
	if len(lines) != want {
		t.Errorf("%d rows, want %d", len(lines), want)
	}
	for _, line := range lines {
		before, after := line.Min.X, size.Width-line.Max.X
		switch {
		case align == Left && before != edge, align == Right && after != edge, align == Center && max(before-after, after-before) > 1:
			t.Errorf("row from %d to %d of %d is not aligned %s", line.Min.X, line.Max.X, size.Width, align)
		}
	}
}

// The automatic choice is the one that makes the stamps largest in the Google
// band.
func TestAutoRowsMakesTheLargestStamps(t *testing.T) {
	for required := 3; required <= 12; required++ {
		auto, _ := layout(Google, required, AutoRows, Center, 1)
		one, _ := layout(Google, required, 1, Center, 1)
		two, _ := layout(Google, required, 2, Center, 1)
		if auto != max(one, two) {
			t.Errorf("%d stamps: %d pixels, but one row gives %d and two give %d", required, auto, one, two)
		}
	}
}
