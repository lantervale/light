package devtools_test

import (
	"strings"
	"testing"
	"time"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/internal/profiler"
)

func ms(v float64) time.Duration { return time.Duration(v * float64(time.Millisecond)) }

// tall gives the panel the room the Performance tab is drawn for.
func (s *shown) tall() {
	s.panel.SetHeight(600)
	s.frame()
	s.frame()
}

// chartAt is the point of the overview's chart at fraction of its
// width: over the bar of the frame there.
func (s *shown) chartAt(fraction float32) geom.Vec2 {
	s.t.Helper()
	box, ok := s.doc.BoxOf(s.node("dt-perf-chartbox"))
	if !ok {
		s.t.Fatal("the chart is not shown")
	}
	return geom.V2(box.X+box.W*fraction, box.Y+box.H/2)
}

// chooseChart clicks the overview's chart once at fraction of its width,
// choosing the frame there.
func (s *shown) chooseChart(fraction float32) {
	s.t.Helper()
	s.clickAt(s.chartAt(fraction))
}

// openChart clicks the overview's chart twice at fraction of its width,
// opening the frame there.
func (s *shown) openChart(fraction float32) {
	s.t.Helper()
	at := s.chartAt(fraction)
	s.clickAt(at)
	s.clickAt(at)
}

// texts are the texts of the children of the element named id.
func (s *shown) texts(id string) []string {
	var out []string
	for _, n := range s.node(id).Children() {
		out = append(out, n.Text())
	}
	return out
}

// recordFrames records two frames of a page with a backdrop blur, the
// second slow, as the screen would, and stops.
func (s *shown) recordFrames() {
	s.t.Helper()
	s.click(devtools.RecordID)
	if !s.recorder.Recording() {
		s.t.Fatal("Record does not start a recording")
	}
	s.recorder.Add(profiler.Frame{At: ms(16), Took: ms(9), Paint: ms(0.5), GPU: ms(7),
		Runs: []profiler.Run{{ID: 1, Kind: "paint", Begin: ms(1), Took: ms(0.5)},
			{ID: 2, Parent: 1, Kind: "paint", Name: "div.hero", Begin: ms(1.1), Took: ms(0.3)}},
		Passes: []profiler.Pass{{Name: "effects backdrop-filter div.hero", End: ms(5)},
			{Name: "2d window", Begin: ms(5), End: ms(7)}, {Name: "frame", End: ms(7)}}})
	s.recorder.Add(profiler.Frame{At: ms(40), Took: ms(24), Script: ms(1), Paint: ms(0.5), GPU: ms(7),
		Pictures: 1, Inputs: []string{"wheel"},
		Runs: []profiler.Run{{ID: 1, Kind: "decode", Name: "poster.jpg", Begin: ms(0.5), Took: ms(3)},
			{ID: 2, Kind: "paint", Begin: ms(4), Took: ms(0.5)}},
		Passes:  []profiler.Pass{{Name: "effects backdrop-filter div.hero", End: ms(5)}, {Name: "frame", End: ms(5)}},
		Entries: []profiler.Entry{{Kind: "tick", Begin: ms(0.1), Took: ms(1)}}})
	s.click(devtools.RecordID)
	if s.recorder.Recording() {
		s.t.Fatal("Stop does not end the recording")
	}
}

func TestBeforeARecordingThePerformanceTabOffersToRecordAndItsDetail(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	if !s.visible(devtools.RecordID) || !s.visible("dt-perf-empty") {
		t.Fatal("the empty tab shows no Record")
	}
	levels := s.texts("dt-perf-levels")
	if len(levels) != 3 || !strings.HasPrefix(levels[1], "Frames and what they touched") {
		t.Fatalf("the levels read %q", levels)
	}
	if !s.node("dt-perf-level-1").HasClass("dt-chosen") {
		t.Fatal("Frames and what they touched is not the default")
	}
	if !strings.Contains(levels[2], "scripts a little slower") || !strings.Contains(levels[1], "for timing") {
		t.Fatalf("the levels do not say JS functions slow the scripts a little, and what they touched is for timing: %q",
			levels)
	}
	s.click("dt-perf-level-2")
	if !s.node("dt-perf-level-2").HasClass("dt-chosen") || s.node("dt-perf-level-1").HasClass("dt-chosen") {
		t.Fatal("a click does not pick a level")
	}
	s.click("dt-perf-open")
	if s.opens != 1 {
		t.Fatal("Open a .pprof does not ask the screen for a file")
	}
	s.click(devtools.ReloadRecordID)
	if s.reloads != 1 || !s.recorder.Recording() {
		t.Fatal("Reload and record does not reload and record")
	}
	if got := s.recorder.Shown().Level; got != profiler.Functions {
		t.Fatalf("the recording keeps level %d, the one picked is %d", got, profiler.Functions)
	}
	s.clean()
}

func TestAfterARecordingTheOverviewChartsTheFramesAndListsTheCosts(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordFrames()
	chart := s.node(devtools.ChartID)
	src, _ := chart.Attr("src")
	if _, served := s.served.get(src); !served || !strings.HasSuffix(src, ".svg") {
		t.Fatalf("the chart's picture %q is not served", src)
	}
	rows := s.texts("dt-perf-costs")
	if len(rows) < 3 || !strings.Contains(rows[1], "backdrop-filter div.hero") || !strings.HasPrefix(rows[1], "GPU") {
		t.Fatalf("the costs read %q", rows)
	}
	if details := s.node("dt-perf-details").Text(); !strings.Contains(details, "backdrop-filter div.hero") {
		t.Fatalf("the details of the costliest read %q", details)
	}
	second := s.node("dt-perf-costs").Children()[2]
	box, _ := s.doc.BoxOf(second)
	s.in.SetMouse(box.Center())
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, true)
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, false)
	s.frame()
	s.frame()
	if details := s.node("dt-perf-details").Text(); strings.Contains(details, "backdrop-filter div.hero") {
		t.Fatalf("a click on another row leaves the details on the first: %q", details)
	}
	if foot := s.node("dt-foot").Text(); !strings.Contains(foot, "1 frame over 16.7 ms") {
		t.Fatalf("the status bar reads %q", foot)
	}
	s.click(devtools.SaveID)
	if s.profiles != 1 {
		t.Fatal("Save .pprof does not ask the screen to save")
	}
	s.clean()
}

func TestASlowFrameOpensIntoLanesThatOpenIntoWhatTheyHold(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordFrames()
	s.openChart(0.75)
	if title := s.node("dt-perf-frame-title").Text(); !strings.Contains(title, "Frame 2") {
		t.Fatalf("the slow frame opened is %q", title)
	}
	lanes := s.texts("dt-perf-lanes")
	for _, lane := range []string{"Input", "Script", "Picture", "Paint", "GPU"} {
		if !slicesHasPrefix(lanes, lane) {
			t.Errorf("no %s lane among %q", lane, lanes)
		}
	}
	s.click("dt-perf-lane-gpu")
	if opened := s.texts("dt-perf-lanes"); !slicesHasPrefix(opened, "backdrop-filter div.hero") {
		t.Fatalf("the GPU lane opens into %q", opened)
	}
	s.click(devtools.AllFramesID)
	if !s.visible(devtools.ChartID) {
		t.Fatal("All frames does not go back to the overview")
	}
	s.clean()
}

func TestAClearedRecordingIsOfferedAgain(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordFrames()
	s.click(devtools.ClearID)
	if !s.visible("dt-perf-empty") || !strings.Contains(s.node("dt-perf-last").Text(), "2 frames") {
		t.Fatal("the empty tab does not offer the last recording")
	}
	s.click("dt-perf-reopen")
	if !s.visible(devtools.ChartID) {
		t.Fatal("Open it again does not show it")
	}
}

// slicesHasPrefix reports whether a row of all, its arrow left out,
// begins with prefix.
func slicesHasPrefix(all []string, prefix string) bool {
	for _, s := range all {
		if strings.HasPrefix(strings.TrimLeft(s, "▸▾"), prefix) {
			return true
		}
	}
	return false
}

func TestSpaceRecordsWhileThePointerIsOverThePanel(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	box := s.doc.BorderBox(s.panel.Node())
	s.in.SetMouse(geom.V2(box.X+box.W/2, box.Y+box.H/2))
	s.frame()
	s.press(input.KeySpace)
	if !s.recorder.Recording() {
		t.Fatal("Space over the panel does not record")
	}
	s.press(input.KeySpace)
	if s.recorder.Recording() {
		t.Fatal("Space over the panel does not stop")
	}
	s.in.SetMouse(geom.V2(box.X+box.W/2, 10))
	s.frame()
	s.press(input.KeySpace)
	if s.recorder.Recording() {
		t.Fatal("Space over the page records: it is the page's")
	}
}

func TestEachPassOfACauseIsNamedByWhatItDoesAndATinyBlockByNothing(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.click(devtools.RecordID)
	s.recorder.Add(profiler.Frame{At: ms(16), Took: ms(10), Style: ms(0.05),
		Runs: []profiler.Run{{ID: 1, Kind: "style", Begin: ms(1), Took: ms(0.05)}},
		Passes: []profiler.Pass{
			{Name: "effects backdrop-filter div.hero · blur horizontal, step 4 px", End: ms(4)},
			{Name: "effects backdrop-filter div.hero · blur vertical, step 4 px", Begin: ms(4), End: ms(7)},
			{Name: "effects backdrop-filter div.hero", Begin: ms(7), End: ms(8)},
			{Name: "effects backdrop-filter div.hero", Begin: ms(8), End: ms(9)},
			{Name: "frame", End: ms(9)}}})
	s.click(devtools.RecordID)
	s.openChart(0.5)
	s.click("dt-perf-lane-gpu")
	if lanes := s.texts("dt-perf-lanes"); slicesHasPrefix(lanes, "blur") {
		t.Fatalf("the passes show before their cause is opened: %q", lanes)
	}
	s.click("dt-perf-lane-gpu-0")
	lanes := s.texts("dt-perf-lanes")
	for _, pass := range []string{"blur horizontal, step 4 px", "blur vertical, step 4 px",
		"effect (1 of 2)", "effect (2 of 2)"} {
		if !slicesHasPrefix(lanes, pass) {
			t.Errorf("no pass %q among %q", pass, lanes)
		}
	}
	if !slicesHasPrefix(lanes, "backdrop-filter div.herobackdrop-filter div.hero") {
		t.Fatalf("the cause's row reads %q", lanes)
	}
	block := s.node("dt-perf-lane-gpu-0-1").Children()[1].Children()[1]
	if title, _ := block.Attr("title"); !strings.HasPrefix(title, "blur vertical, step 4 px · 3.0 ms") {
		t.Fatalf("a pass's block tells %q", title)
	}
	hint, _ := s.node("dt-perf-lane-gpu-0-1").Children()[0].Attr("title")
	if !strings.HasPrefix(hint, "A GPU pass:") {
		t.Fatalf("a pass's name tells %q with the pointer over it", hint)
	}
	if style := s.node("dt-perf-lane-style").Text(); style != "Style" {
		t.Fatalf("a block too small for its label shows it: %q", style)
	}
	s.clean()
}

func TestEachColumnOfTheCostsSortsThemByAClickOnItsHead(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordFrames()
	if head := s.node("dt-perf-head").Text(); !strings.Contains(head, "Per frame ▾") {
		t.Fatalf("the costs are not in the order of their time a frame: %q", head)
	}
	whats := func() []string {
		var out []string
		for _, row := range s.node("dt-perf-costs").Children()[1:] {
			out = append(out, row.Children()[1].Text())
		}
		return out
	}
	first := whats()[0]
	s.click("dt-perf-sort-1")
	sorted := whats()
	for i := 1; i < len(sorted); i++ {
		if sorted[i-1] > sorted[i] {
			t.Fatalf("a click on What does not sort A first: %q", sorted)
		}
	}
	if head := s.node("dt-perf-sort-1").Text(); head != "What ▴" {
		t.Fatalf("the head sorted by reads %q", head)
	}
	if details := s.node("dt-perf-details").Text(); !strings.Contains(details, first) {
		t.Fatalf("sorting changes the cost chosen: %q", details)
	}
	s.click("dt-perf-sort-1")
	if again := whats(); again[0] != sorted[len(sorted)-1] {
		t.Fatalf("a second click does not turn the order round: %q", again)
	}
	s.click("dt-perf-sort-4")
	if head := s.node("dt-perf-sort-4").Text(); head != "Frames ▾" {
		t.Fatalf("a number's column sorts %q first", head)
	}
	s.clean()
}

func TestADoubleClickOnTheChartIsCountedOnTheFramesClock(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordFrames()
	at := s.chartAt(0.75)
	s.clickAt(at)
	time.Sleep(time.Second)
	s.clickAt(at)
	if title := s.node("dt-perf-frame-title").Text(); !strings.Contains(title, "Frame 2") {
		t.Fatalf("a double click slowed down on the wall clock opens %q", title)
	}
	s.clean()
}
