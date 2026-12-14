package devtools_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/internal/profiler"
)

// recordMany records n frames of 10 ms, the frames of the second half
// running a script entry "late", and stops.
func (s *shown) recordMany(n int) {
	s.t.Helper()
	s.click(devtools.RecordID)
	for i := range n {
		f := profiler.Frame{At: ms(float64(10 * (i + 1))), Took: ms(10), GPU: ms(4)}
		if i >= n/2 {
			f.Entries = []profiler.Entry{{Kind: "tick", Name: "late", Took: ms(1)}}
		}
		s.recorder.Add(f)
	}
	s.click(devtools.RecordID)
}

func TestTheFrameUnderThePointerIsMarkedAndTold(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordMany(10)
	if !s.node("dt-perf-tip").HasClass("dt-hidden") {
		t.Fatal("a tip shows with the pointer away from the chart")
	}
	s.in.SetMouse(s.chartAt(0.35))
	s.frame()
	s.frame()
	if s.node("dt-perf-tip").HasClass("dt-hidden") || s.node("dt-perf-hover").HasClass("dt-hidden") {
		t.Fatal("the frame under the pointer is not marked")
	}
	if tip := s.node("dt-perf-tip").Text(); tip != "Frame 4 · 10.0 ms · CPU 0.0 ms · GPU 4.0 ms" {
		t.Fatalf("the tip reads %q", tip)
	}
	s.clean()
}

func TestAClickChoosesAFrameAndADoubleClickOpensIt(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordMany(10)
	s.chooseChart(0.55)
	if s.visible("dt-perf-frameview") {
		t.Fatal("a single click opens the frame")
	}
	if details := s.node("dt-perf-details").Text(); !strings.HasPrefix(details, "Frame 6 at") {
		t.Fatalf("the details of the frame chosen read %q", details)
	}
	src, _ := s.node(devtools.ChartID).Attr("src")
	if picture, _ := s.served.get(src); !strings.Contains(string(picture), "#ffc94d") {
		t.Fatal("the bar of the frame chosen is not marked")
	}
	s.click(devtools.OpenFrameID)
	if title := s.node("dt-perf-frame-title").Text(); !strings.HasPrefix(title, "Frame 6") {
		t.Fatalf("Open frame opens %q", title)
	}
	s.click(devtools.AllFramesID)
	s.openChart(0.25)
	if title := s.node("dt-perf-frame-title").Text(); !strings.HasPrefix(title, "Frame 3") {
		t.Fatalf("a double click opens %q", title)
	}
}

// lateFrames is how many frames the costs count the late entry in.
func (s *shown) lateFrames() int {
	for _, row := range s.node("dt-perf-costs").Children()[1:] {
		if strings.Contains(row.Text(), "late") {
			n, _ := strconv.Atoi(row.Children()[4].Text())
			return n
		}
	}
	return 0
}

func TestTheWheelZoomsTheFramesAndTheCostsFollowWhatShows(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordMany(100)
	if got := s.lateFrames(); got != 50 {
		t.Fatalf("the whole recording counts the late entry in %d frames", got)
	}
	s.in.SetMouse(s.chartAt(0.1))
	s.frame()
	for range 12 {
		s.in.AddWheel(geom.V2(0, -1))
		s.frame()
	}
	s.frame()
	zoomed := s.node("dt-perf-range").Text()
	if !strings.HasPrefix(zoomed, "Frames ") || !strings.Contains(zoomed, " of 100 · ") {
		t.Fatalf("zoomed around the start, the bar reads %q", zoomed)
	}
	if got := s.lateFrames(); got != 0 {
		t.Fatalf("zoomed on the first frames, the costs count the late entry in %d", got)
	}
	at := s.chartAt(0.5)
	s.in.SetMouse(at)
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, true)
	s.frame()
	s.in.SetMouse(at.Add(geom.V2(-400, 0)))
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, false)
	s.frame()
	s.frame()
	if r := s.node("dt-perf-range").Text(); firstShown(r) <= firstShown(zoomed) {
		t.Fatalf("a drag to the left does not show later frames: %q, then %q", zoomed, r)
	}
	if strings.HasPrefix(s.node("dt-perf-details").Text(), "Frame") {
		t.Fatal("the drag's release chose a frame")
	}
	s.click(devtools.ResetZoomID)
	if got := s.lateFrames(); got != 50 || s.visible(devtools.ResetZoomID) {
		t.Fatalf("Reset zoom counts the late entry in %d frames", got)
	}
	s.clean()
}

// firstShown is the first frame a range of the overview's bar names.
func firstShown(r string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(strings.Split(r, "–")[0], "Frames "))
	return n
}
