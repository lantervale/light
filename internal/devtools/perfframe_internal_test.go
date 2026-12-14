package devtools

import (
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/internal/profiler"
)

func TestFunctionsSampledWithTheirTimesArePlacedWhenTheyRan(t *testing.T) {
	ms := func(v float64) time.Duration { return time.Duration(v * float64(time.Millisecond)) }
	shares := []profiler.Share{
		{Name: "next · carousel.js:12", Share: 0.4, Ran: []profiler.Stretch{{Begin: ms(1), Took: ms(2)}},
			Children: []profiler.Share{
				{Name: "slide · carousel.js:30", Share: 0.5, Ran: []profiler.Stretch{{Begin: ms(2), Took: ms(1)}}},
			}},
		{Name: "render · app.js:7", Share: 0.4,
			Ran: []profiler.Stretch{{Begin: ms(4), Took: ms(1)}, {Begin: ms(5.5), Took: ms(0.5)}}},
	}
	lanes := shareLanes("script-0", shares, ms(10), ms(6))
	if len(lanes) != 1 || lanes[0].name != "functions · sampled" {
		t.Fatalf("the functions' lanes are %+v", lanes)
	}
	want := []block{
		{label: "40% next · carousel.js:12", begin: ms(11), took: ms(2)},
		{label: "40% render · app.js:7", begin: ms(14), took: ms(1)},
		{label: "40% render · app.js:7", begin: ms(15.5), took: ms(0.5)},
	}
	if got := lanes[0].blocks; len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("the functions are placed at %+v\nwant %+v", got, want)
	}
	if len(lanes[0].children) != 1 || len(lanes[0].children[0].blocks) != 1 ||
		lanes[0].children[0].blocks[0] != (block{label: "50% slide · carousel.js:30", begin: ms(12), took: ms(1)}) {
		t.Fatalf("what next called is placed at %+v", lanes[0].children)
	}
}

func TestFunctionsOfARecordingWithoutTheirTimesArePlacedByShare(t *testing.T) {
	ms := func(v float64) time.Duration { return time.Duration(v * float64(time.Millisecond)) }
	shares := []profiler.Share{{Name: "next · carousel.js:12", Share: 0.5}}
	lanes := shareLanes("script-0", shares, ms(10), ms(6))
	if len(lanes) != 1 || lanes[0].name != "functions · by share" ||
		lanes[0].blocks[0] != (block{label: "50% next · carousel.js:12", begin: ms(10), took: ms(3), share: true}) {
		t.Fatalf("the functions' lanes are %+v", lanes)
	}
}

func TestTheLegendSaysHowTheFramesFunctionsArePlaced(t *testing.T) {
	timed := profiler.Frame{Entries: []profiler.Entry{{Kind: "tick", Functions: []profiler.Share{
		{Name: "next · carousel.js:12", Share: 1, Ran: []profiler.Stretch{{Took: time.Millisecond}}}}}}}
	if legend := frameLegend(timed).Text(); !strings.Contains(legend, "when V8 sampled them") {
		t.Fatalf("a frame of functions placed when they ran reads %q", legend)
	}
	byShare := profiler.Frame{Entries: []profiler.Entry{{Kind: "tick", Functions: []profiler.Share{
		{Name: "next · carousel.js:12", Share: 1}}}}}
	if legend := frameLegend(byShare).Text(); !strings.Contains(legend, "by their share") {
		t.Fatalf("a frame of functions placed by share reads %q", legend)
	}
}
