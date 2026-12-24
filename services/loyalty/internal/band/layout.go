package band

import "image"

const (
	// margin is kept free on every side, as a share of the band's height.
	margin = 0.1
	// gap is the space between stamps, as a share of a stamp.
	gap = 0.2
	// oneRow is the most stamps AutoRows puts in one row. In the Google band,
	// the narrower of the two, a seventh stamp makes two rows the larger
	// choice. The rule goes by the count alone so a card has the same rows in
	// every wallet.
	oneRow = 6
)

// layout returns the side of a stamp and the top left corner of each place, in
// the order they are stamped: along the first row, then the second. With an
// odd number of stamps in two rows the first row has one more.
func layout(size Size, required, rows int, align Align, scale float64) (int, []image.Point) {
	if rows == AutoRows {
		rows = 1
		if required > oneRow {
			rows = 2
		}
	}
	columns := (required + rows - 1) / rows

	edge := int(margin * float64(size.Height))
	fit := func(room, n int) float64 { return float64(room-2*edge) / (float64(n) + gap*float64(n-1)) }
	side := max(int(min(fit(size.Width, columns), fit(size.Height, rows))*scale), 1)
	space := int(gap * float64(side))
	length := func(n int) int { return n*side + (n-1)*space }

	places := make([]image.Point, required)
	top := (size.Height - length(rows)) / 2
	for i := range places {
		row, column := i/columns, i%columns
		width := length(min(columns, required-row*columns))
		x := edge
		switch align {
		case Center:
			x = (size.Width - width) / 2
		case Right:
			x = size.Width - edge - width
		}
		places[i] = image.Pt(x+column*(side+space), top+row*(side+space))
	}
	return side, places
}
