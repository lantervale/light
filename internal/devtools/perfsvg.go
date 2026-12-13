package devtools

import (
	"fmt"
	"strings"
	"time"

	"github.com/lantervale/light/internal/profiler"
)

// The chart's measures, in its own units: each frame's bar is barWidth
// wide, the chart chartHeight high, and it shows up to chartTop.
const (
	barWidth    = 4
	chartHeight = 96
	trackHeight = 8
	chartTop    = 2 * profiler.Budget
)

// The chart's colours: a frame's bar, a slow one's, the budget's line,
// the tracks' marks.
const (
	barInk     = "#9bb4d8"
	slowInk    = "#e22850"
	inputInk   = "#8f8f9d"
	networkInk = "#a7c7f2"
	gcInk      = "#b9a3d6"
)

// chartSVG is the frames as one picture: a bar each, as high as the frame
// took against the slowest or twice the budget, slow ones red, and the
// budget's dotted line.
func chartSVG(frames []profiler.Frame) string {
	top := chartTop
	for _, fr := range frames {
		top = max(top, fr.Took)
	}
	width := max(len(frames), 1) * barWidth
	var b strings.Builder
	b.WriteString(svgOpen(width, chartHeight))
	for i, fr := range frames {
		height := scaled(fr.Took, top, chartHeight)
		ink := barInk
		if fr.Slow() {
			ink = slowInk
		}
		fmt.Fprintf(&b, `<rect x="%d" y="%.2f" width="%d" height="%.2f" fill="%s"/>`,
			i*barWidth, chartHeight-height, barWidth-1, height, ink)
	}
	budget := chartHeight - scaled(profiler.Budget, top, chartHeight)
	fmt.Fprintf(&b, `<line x1="0" y1="%.2f" x2="%d" y2="%.2f" stroke="%s" stroke-dasharray="2 2"/>`,
		budget, width, budget, slowInk)
	b.WriteString("</svg>")
	return b.String()
}

// trackSVG is a track under the chart: a mark for each frame that read
// input, ended requests or collected garbage, as which says.
func trackSVG(frames []profiler.Frame, which string) string {
	width := max(len(frames), 1) * barWidth
	var b strings.Builder
	b.WriteString(svgOpen(width, trackHeight))
	ink := map[string]string{inputTrack: inputInk, "network": networkInk, "gc": gcInk}[which]
	for i, fr := range frames {
		if !marked(fr, which) {
			continue
		}
		fmt.Fprintf(&b, `<rect x="%d" y="0" width="%d" height="%d" fill="%s"/>`, i*barWidth, barWidth-1, trackHeight, ink)
	}
	b.WriteString("</svg>")
	return b.String()
}

// marked reports whether a frame has a mark on the track which.
func marked(fr profiler.Frame, which string) bool {
	switch which {
	case inputTrack:
		return len(fr.Inputs) > 0
	case "network":
		return len(fr.Requests) > 0
	}
	return fr.GC > 0
}

// previewSVG is a picture of bars and lanes as a recording shows them,
// faded behind the choice before one.
func previewSVG() string {
	const bars = 200
	var b strings.Builder
	b.WriteString(svgOpen(bars*barWidth, chartHeight+6*22))
	for i := range bars {
		height := float64(12 + (i*7)%9*2)
		fmt.Fprintf(&b, `<rect x="%d" y="%.0f" width="%d" height="%.0f" fill="#cfcfd8"/>`,
			i*barWidth, chartHeight-height, barWidth-1, height)
	}
	lanes := []struct {
		ink   string
		spans [][2]int
	}{
		{"#e0e0e6", [][2]int{{2, 4}, {40, 41}}},
		{"#f5dc8a", [][2]int{{4, 12}, {46, 51}}},
		{"#d9c5ee", [][2]int{{12, 16}}},
		{"#c9bdf0", [][2]int{{16, 26}}},
		{"#bfe3c6", [][2]int{{26, 38}, {60, 66}}},
		{"#b9d0f2", [][2]int{{38, 68}, {68, 77}}},
	}
	for row, lane := range lanes {
		y := chartHeight + row*22 + 5
		for _, span := range lane.spans {
			x := span[0] * bars * barWidth / 100
			w := (span[1] - span[0]) * bars * barWidth / 100
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="12" fill="%s"/>`, x, y, w, lane.ink)
		}
	}
	b.WriteString("</svg>")
	return b.String()
}

func svgOpen(width, height int) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" `+
		`preserveAspectRatio="none" shape-rendering="crispEdges">`, width, height, width, height)
}

// scaled is d against top as a height of full.
func scaled(d, top time.Duration, full int) float64 {
	if top <= 0 {
		return 0
	}
	return float64(full) * min(float64(d)/float64(top), 1)
}
