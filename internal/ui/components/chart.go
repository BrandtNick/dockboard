package components

import (
	"math"
	"strings"
)

// blocks are the eighth-height steps from 1/8 to a full cell.
var blocks = []rune("▁▂▃▄▅▆▇█")

// Ceil is the scale top for a series: its largest value, but never less than
// floor, so idle containers do not render as full bars.
func Ceil(values []float64, floor float64) float64 {
	top := floor
	for _, v := range values {
		top = max(top, v)
	}
	return top
}

// Sparkline renders the newest width values on one line, oldest on the left.
// Shorter series are padded on the left with spaces.
func Sparkline(values []float64, width int, ceil float64) string {
	if width <= 0 {
		return ""
	}
	if len(values) > width {
		values = values[len(values)-width:]
	}
	var b strings.Builder
	b.WriteString(strings.Repeat(" ", width-len(values)))
	for _, v := range values {
		i := int(math.Round(scale(v, ceil) * float64(len(blocks)-1)))
		b.WriteRune(blocks[i])
	}
	return b.String()
}

// AreaChart renders values as filled columns, height rows tall and width
// columns wide, newest on the right.
func AreaChart(values []float64, width, height int, ceil float64) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	if len(values) > width {
		values = values[len(values)-width:]
	}
	pad := width - len(values)
	eighths := make([]int, len(values))
	for i, v := range values {
		eighths[i] = int(math.Round(scale(v, ceil) * float64(height*8)))
	}

	lines := make([]string, height)
	for row := range height {
		floor := (height - 1 - row) * 8 // eighths below this row
		var b strings.Builder
		b.WriteString(strings.Repeat(" ", pad))
		for _, e := range eighths {
			switch fill := e - floor; {
			case fill >= 8:
				b.WriteRune('█')
			case fill <= 0:
				b.WriteRune(' ')
			default:
				b.WriteRune(blocks[fill-1])
			}
		}
		lines[row] = b.String()
	}
	return strings.Join(lines, "\n")
}

// scale maps v into [0, 1] against ceil.
func scale(v, ceil float64) float64 {
	if ceil <= 0 || v <= 0 || math.IsNaN(v) {
		return 0
	}
	return min(v/ceil, 1)
}
