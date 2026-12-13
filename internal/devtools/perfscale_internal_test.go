package devtools

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/internal/profiler"
)

func TestATicksStepIsOneTwoOrFiveTimesAPowerOfTenWideEnoughForItsLabels(t *testing.T) {
	for _, c := range []struct {
		span time.Duration
		want time.Duration
	}{
		{20 * time.Millisecond, 2 * time.Millisecond},
		{390 * time.Millisecond, 50 * time.Millisecond},
		{3 * time.Millisecond, 200 * time.Microsecond},
		{2 * time.Second, 200 * time.Millisecond},
	} {
		step := tickStep(c.span, 840)
		if step != c.want {
			t.Errorf("a span of %v steps by %v, want %v", c.span, step, c.want)
		}
		if ticks := float64(c.span) / float64(step); 840/ticks < tickRoom {
			t.Errorf("a span of %v has %.0f ticks, under %v points each", c.span, ticks, tickRoom)
		}
	}
}

func TestATicksLabelShowsAsManyDecimalsAsItsStep(t *testing.T) {
	if got := tickLabel(150*time.Millisecond, 50*time.Millisecond); got != "150" {
		t.Errorf("got %q", got)
	}
	if got := tickLabel(1400*time.Microsecond, 200*time.Microsecond); got != "1.4" {
		t.Errorf("got %q", got)
	}
	if got := tickLabel(1250*time.Microsecond, 50*time.Microsecond); got != "1.25" {
		t.Errorf("got %q", got)
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestAWindowZoomsAroundThePointAndStaysInItsWhole(t *testing.T) {
	w := window{to: 100}
	in := w.zoom(100, 0.25, 0.5)
	if !near(in.from, 12.5) || !near(in.to, 62.5) {
		t.Fatalf("zoomed in to %+v", in)
	}
	out := in.zoom(100, 0, 4)
	if !near(out.from, 0) || !near(out.to, 100) {
		t.Fatalf("zoomed out to %+v, past its whole", out)
	}
	tight := w.zoom(100, 0.5, 0.0001)
	if tight.to-tight.from < 100*minWindow-1e-9 {
		t.Fatalf("zoomed in to %+v, under its least", tight)
	}
}

func TestAWindowPansAndStopsAtItsEnds(t *testing.T) {
	w := window{from: 20, to: 40}
	if moved := w.pan(100, 10); !near(moved.from, 30) || !near(moved.to, 50) {
		t.Fatalf("panned to %+v", moved)
	}
	if moved := w.pan(100, -50); !near(moved.from, 0) || !near(moved.to, 20) {
		t.Fatalf("panned past its start to %+v", moved)
	}
	if moved := w.pan(100, 90); !near(moved.from, 80) || !near(moved.to, 100) {
		t.Fatalf("panned past its end to %+v", moved)
	}
}

func TestAnEmptyWindowIsTheWhole(t *testing.T) {
	if got := (window{}).in(100); got != (window{to: 100}) {
		t.Fatalf("got %+v", got)
	}
	if got := (window{from: 10, to: 300}).in(100); got != (window{from: 10, to: 100}) {
		t.Fatalf("a window past its whole is %+v", got)
	}
}

func TestOneFrameFarSlowerThanTheRestIsCutAtTheChartsTop(t *testing.T) {
	var frames []profiler.Frame
	for range 99 {
		frames = append(frames, profiler.Frame{Took: 30 * time.Millisecond})
	}
	frames = append(frames, profiler.Frame{Took: 390 * time.Millisecond})
	if top := chartScale(frames); top != 45*time.Millisecond {
		t.Fatalf("the chart's top is %v, want 45ms", top)
	}
	if svg := chartSVG(frames, window{to: 100}, -1); !strings.Contains(svg, cutInk) {
		t.Fatal("the frame cut is not marked")
	}
	if top := chartScale([]profiler.Frame{{Took: time.Millisecond}}); top != chartTop {
		t.Fatalf("frames under the budget's twice have a top of %v", top)
	}
}
