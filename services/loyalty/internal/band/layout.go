package band

import (
	"image"
	"math"
)

const (
	// margin is kept free on every side, as a share of the band's height. In
	// the Google band that is more than the 20 dp its guide asks for.
	margin = 0.1
	// gap is the space between stamps, as a share of a stamp.
	gap = 0.2
	// worth is how much larger the stamps must get for AutoRows to add a row,
	// and again for every place missing from the last one. Without it a slight
	// gain in size would break up a tidy row.
	worth = 1.125
)

// layout returns the side of a stamp and the top left corner of each place, in
// the order they are stamped: along the first row, then the next. When the
// stamps do not fill the rows evenly, the last one is shorter.
func layout(size Size, required, rows int, align Align, scale float64) (int, []image.Point) {
	if rows == AutoRows {
		rows = autoRows(size, required)
	}
	columns := (required + rows - 1) / rows

	edge := int(margin * float64(size.Height))
	side := max(int(largest(size, rows, columns)*scale), 1)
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

// largest is the side of the largest stamps that fit in so many rows and
// columns.
func largest(size Size, rows, columns int) float64 {
	fit := func(room, n int) float64 {
		return float64(room) / (float64(n) + gap*float64(n-1))
	}
	edge := 2 * int(margin*float64(size.Height))
	return min(fit(size.Width-edge, columns), fit(size.Height-edge, rows))
}

func autoRows(size Size, required int) int {
	best, most := 1, 0.0
	for rows := 1; rows <= 3; rows++ {
		columns := (required + rows - 1) / rows
		missing := rows*columns - required
		if side := largest(size, rows, columns) / math.Pow(worth, float64(rows-1+missing)); side > most {
			best, most = rows, side
		}
	}
	return best
}
