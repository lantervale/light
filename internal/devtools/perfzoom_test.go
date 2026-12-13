package devtools_test

import (
	"strconv"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/internal/profiler"
)

// recordLongFrame records one frame of 390 ms whose GPU drew for 300 ms,
// and opens it.
func (s *shown) recordLongFrame() {
	s.t.Helper()
	s.click(devtools.RecordID)
	s.recorder.Add(profiler.Frame{At: ms(390), Took: ms(390), Paint: ms(2), GPU: ms(300),
		Runs: []profiler.Run{{ID: 1, Kind: "paint", Begin: ms(1), Took: ms(2)}},
		Passes: []profiler.Pass{{Name: "effects backdrop-filter div.hero · blur horizontal, step 4 px", End: ms(300)},
			{Name: "frame", End: ms(300)}}})
	s.click(devtools.RecordID)
	s.clickChart(0.5)
}

// marks are the ruler's ticks: their labels and boxes.
func (s *shown) marks() ([]string, []geom.Rect) {
	var labels []string
	var boxes []geom.Rect
	var walk func(n *ui.Node)
	walk = func(n *ui.Node) {
		if n.HasClass("dt-perf-mark") {
			labels = append(labels, n.Text())
			box, _ := s.doc.BoxOf(n)
			boxes = append(boxes, box)
		}
		for _, c := range n.Children() {
			walk(c)
		}
	}
	walk(s.node("dt-perf-frameview"))
	return labels, boxes
}

// overTracks puts the pointer over the lanes' tracks at fraction of their
// width.
func (s *shown) overTracks(fraction float32) geom.Vec2 {
	s.t.Helper()
	lane, _ := s.doc.BoxOf(s.node("dt-perf-lane-gpu").Children()[1])
	at := geom.V2(lane.X+lane.W*fraction, lane.Y+lane.H/2)
	s.in.SetMouse(at)
	s.frame()
	return at
}

func TestTheRulerOfALongFrameLeavesRoomForEachLabel(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordLongFrame()
	labels, boxes := s.marks()
	if len(labels) < 4 || labels[0] != "0" {
		t.Fatalf("the ruler of 390 ms reads %q", labels)
	}
	for i := 1; i < len(boxes); i++ {
		if boxes[i].X-boxes[i-1].X < float32(len(labels[i-1]))*7 {
			t.Fatalf("the labels %q and %q overlap", labels[i-1], labels[i])
		}
	}
	s.clean()
}

func TestTheWheelZoomsAFrameAroundThePointerAndADragPansIt(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordLongFrame()
	before, _ := s.marks()
	s.overTracks(0.5)
	for range 8 {
		s.in.AddWheel(geom.V2(0, -1))
		s.frame()
	}
	s.frame()
	zoomed, _ := s.marks()
	if first, _ := strconv.ParseFloat(zoomed[0], 64); first <= 0 {
		t.Fatalf("zooming in around the middle still shows the start: %q (before %q)", zoomed, before)
	}
	if !s.visible(devtools.ResetZoomID) {
		t.Fatal("no Reset zoom once zoomed")
	}
	at := s.overTracks(0.5)
	s.in.SetMouseButton(input.MouseLeft, true)
	s.frame()
	s.in.SetMouse(at.Add(geom.V2(-150, 0)))
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, false)
	s.frame()
	s.frame()
	panned, _ := s.marks()
	a, _ := strconv.ParseFloat(zoomed[0], 64)
	b, _ := strconv.ParseFloat(panned[0], 64)
	if b <= a {
		t.Fatalf("a drag to the left does not show later times: %q, then %q", zoomed, panned)
	}
	if !s.node("dt-perf-lane-gpu").Children()[0].HasClass("dt-perf-lane-name") ||
		s.node("dt-perf-lane-gpu").HasClass("dt-chosen") {
		t.Fatal("the drag's release chose the lane under it")
	}
	s.click(devtools.ResetZoomID)
	if again, _ := s.marks(); again[0] != "0" || s.visible(devtools.ResetZoomID) {
		t.Fatalf("Reset zoom shows %q", again)
	}
	s.clean()
}

func TestADoubleClickOnABlockFitsTheViewToIt(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordLongFrame()
	var block *ui.Node
	for _, n := range s.node("dt-perf-lane-paint").Children()[1].Children() {
		if n.HasClass("dt-perf-block") {
			block = n
		}
	}
	box, _ := s.doc.BoxOf(block)
	s.clickAt(box.Center())
	s.clickAt(box.Center())
	labels, _ := s.marks()
	last, _ := strconv.ParseFloat(labels[len(labels)-1], 64)
	if last > 4 {
		t.Fatalf("a double click on a 2 ms block shows %q", labels)
	}
	if !s.visible(devtools.ResetZoomID) {
		t.Fatal("no Reset zoom once fitted")
	}
}
