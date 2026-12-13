package devtools

import (
	"math"
	"strconv"
	"time"
)

// tickRoom is the fewest points between two ticks of a ruler: room for a
// label and a gap.
const tickRoom = 56

// tickStep is the step between the ticks of a ruler of span on width
// points: the least of 1, 2 or 5 times a power of ten that leaves each
// tick tickRoom points.
func tickStep(span time.Duration, width float64) time.Duration {
	ticks := max(width/tickRoom, 1)
	least := float64(span) / ticks
	power := math.Pow(10, math.Floor(math.Log10(least)))
	for _, times := range []float64{1, 2, 5, 10} {
		if step := times * power; step >= least {
			return time.Duration(math.Round(step))
		}
	}
	return time.Duration(10 * power)
}

// tickLabel is the tick at as a number of milliseconds, with as many
// decimals as step needs.
func tickLabel(at, step time.Duration) string {
	stepMs := float64(step) / float64(time.Millisecond)
	decimals := max(0, int(-math.Floor(math.Log10(stepMs)+1e-9)))
	return strconv.FormatFloat(float64(at)/float64(time.Millisecond), 'f', decimals, 64)
}

// minWindow is the least of its whole a window shows.
const minWindow = 0.001

// window is the part of a whole shown, from and to in the whole's units:
// frames on the overview, milliseconds in a frame. An empty window is the
// whole.
type window struct {
	from, to float64
}

// in is w within a whole running from 0: the whole when w is empty.
func (w window) in(whole float64) window {
	if w.to <= w.from {
		return window{to: whole}
	}
	return window{from: max(w.from, 0), to: min(w.to, whole)}
}

// zoomed reports whether w shows less than its whole.
func (w window) zoomed(whole float64) bool {
	shown := w.in(whole)
	return shown.from > 0 || shown.to < whole
}

// zoom is w scaled by factor around the point at its fraction at, held
// within the whole: under 1 zooms in, over it out.
func (w window) zoom(whole, at, factor float64) window {
	shown := w.in(whole)
	width := (shown.to - shown.from) * factor
	width = min(max(width, whole*minWindow), whole)
	point := shown.from + at*(shown.to-shown.from)
	from := point - at*width
	return window{from: from, to: from + width}.held(whole)
}

// pan is w moved by by, held within the whole.
func (w window) pan(whole, by float64) window {
	shown := w.in(whole)
	return window{from: shown.from + by, to: shown.to + by}.held(whole)
}

// held is w moved back within the whole, its width kept.
func (w window) held(whole float64) window {
	width := w.to - w.from
	from := min(max(w.from, 0), whole-width)
	return window{from: from, to: from + width}
}
