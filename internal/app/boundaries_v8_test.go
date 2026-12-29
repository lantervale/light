//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the driver is checked against the screen whose tools it drags

import (
	"bytes"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/pprof/profile"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/internal/profiler"
)

// recording is a saved recording of two frames, the second slow, with a
// CPU profile of two calls, as Open recording reads one.
func recording(t *testing.T) []byte {
	t.Helper()
	main := &profile.Function{ID: 1, Name: "app.main"}
	draw := &profile.Function{ID: 2, Name: "ui.draw"}
	at := []*profile.Location{
		{ID: 1, Line: []profile.Line{{Function: draw}}},
		{ID: 2, Line: []profile.Line{{Function: main}}},
	}
	cpu := &profile.Profile{
		SampleType: []*profile.ValueType{{Type: "cpu", Unit: "nanoseconds"}},
		PeriodType: &profile.ValueType{Type: "cpu", Unit: "nanoseconds"},
		Function:   []*profile.Function{main, draw},
		Location:   at,
		Sample: []*profile.Sample{
			{Location: at, Value: []int64{int64(40 * time.Millisecond)}},
			{Location: at[1:], Value: []int64{int64(10 * time.Millisecond)}},
		},
	}
	var written bytes.Buffer
	if err := cpu.Write(&written); err != nil {
		t.Fatal(err)
	}
	frames := []profiler.Frame{
		{At: 16 * time.Millisecond, Took: 9 * time.Millisecond, Paint: time.Millisecond, GPU: 7 * time.Millisecond,
			Passes: []profiler.Pass{{Name: "effects backdrop-filter div.hero", End: 5 * time.Millisecond},
				{Name: "frame", End: 7 * time.Millisecond}}},
		{At: 40 * time.Millisecond, Took: 24 * time.Millisecond, Script: time.Millisecond, Paint: time.Millisecond,
			GPU: 7 * time.Millisecond, Passes: []profiler.Pass{{Name: "effects backdrop-filter div.hero",
				End: 5 * time.Millisecond}, {Name: "frame", End: 5 * time.Millisecond}}},
	}
	saved, err := profiler.Save(written.Bytes(), &profiler.Recording{Frames: frames})
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

// heads are the rows whose cells are the columns of a grid of the
// tools: a table's header, the Performance tab's heads, a list of
// facts and a request's header lines.
//
//nolint:gochecknoglobals // a table
var heads = []string{"dt-thead", "dt-perf-head", "dt-perf-fn-head", "dt-perf-ruler", "dt-perf-chartrow",
	"dt-perf-facts", "dt-storage-attrs", "dt-pair"}

// shownCells are the cells of a head that show, in their order: a list
// of facts' first label and value.
func (d *driven) shownCells(head *ui.Node) []*ui.Node {
	var cells []*ui.Node
	for _, cell := range head.Children() {
		if boxes, ok := d.doc.BoxesOf(cell); ok && boxes.Border.W > 0 && !cell.HasClass("dt-grip") {
			cells = append(cells, cell)
		}
	}
	if head.HasClass("dt-perf-facts") || head.HasClass("dt-storage-attrs") || head.HasClass("dt-pair") {
		cells = cells[:min(len(cells), 2)]
	}
	return cells
}

// dividerOf is the divider on the boundary between two cells: on the
// right edge of the first, or on the left edge of the second.
func dividerOf(left, right *ui.Node) *ui.Node {
	for _, n := range left.Children() {
		if n.HasClass("dt-grip") && !n.HasClass("dt-grip-left") {
			return n
		}
	}
	for _, n := range right.Children() {
		if n.HasClass("dt-grip") && n.HasClass("dt-grip-left") {
			return n
		}
	}
	return nil
}

// edgeAt is where a boundary is: the left edge of the cell after it.
func (d *driven) edgeAt(n *ui.Node) float32 {
	boxes, _ := d.doc.BoxesOf(n)
	return boxes.Border.X
}

// dragStep is how far the walk drags a divider: less than any column is
// wide past its least, 40 points.
const dragStep = 15

// dragged drags a divider by by and reports how far the boundary moved.
func (d *driven) dragged(divider *ui.Node, by int, edge func() float32) float32 {
	d.doc.ScrollIntoView(divider)
	d.world.RunFrames(2)
	before := edge()
	d.dragBy(d.find("#"+divider.ID()), by)
	return edge() - before
}

// toward is how a boundary between two cells is dragged: toward the
// wider, which has the room to give, no further than it keeps its least.
func (d *driven) toward(left, right *ui.Node) int {
	l, _ := d.doc.BoxesOf(left)
	r, _ := d.doc.BoxesOf(right)
	room := int(max(l.Border.W, r.Border.W)) - 41
	by := min(dragStep, room)
	if l.Border.W > r.Border.W {
		return -by
	}
	return by
}

// walkColumns drags every boundary between two adjacent columns of every
// grid shown, one at a time, and checks it follows the drag.
func (d *driven) walkColumns(view string) int {
	d.t.Helper()
	var found []*ui.Node
	walk(d.doc.ByID("devtools"), func(n *ui.Node) bool {
		for _, class := range heads {
			if n.HasClass(class) {
				if _, ok := d.doc.BoxOf(n); ok {
					found = append(found, n)
				}
				return false
			}
		}
		return true
	})
	walked := 0
	for _, head := range found {
		if head.HasClass("dt-pair") && head != firstOf(found, "dt-pair") {
			continue
		}
		cells := d.shownCells(head)
		for k := 0; k+1 < len(cells); k++ {
			name := view + ": " + strings.TrimSpace(cells[k].Text()) + " | " + strings.TrimSpace(cells[k+1].Text())
			divider := dividerOf(cells[k], cells[k+1])
			if divider == nil || divider.ID() == "" {
				d.t.Errorf("%s: no divider", name)
				continue
			}
			after := cells[k+1]
			by := d.toward(cells[k], after)
			if moved := d.dragged(divider, by, func() float32 { return d.edgeAt(after) }); math.Abs(float64(
				moved)-float64(by)) > 1 {
				d.t.Errorf("%s: dragged %d points, the boundary moved %v", name, by, moved)
			}
			walked++
		}
	}
	return walked
}

// firstOf is the first of nodes of class.
func firstOf(nodes []*ui.Node, class string) *ui.Node {
	for _, n := range nodes {
		if n.HasClass(class) {
			return n
		}
	}
	return nil
}

// walkPanes drags each pane split's divider and checks the boundary, the
// pane's left edge, or its right edge for a divider on its right, follows.
func (d *driven) walkPanes(view string, dividers ...string) {
	d.t.Helper()
	for _, id := range dividers {
		divider := d.doc.ByID(id)
		if divider == nil {
			d.t.Errorf("%s: no divider %s", view, id)
			continue
		}
		pane := divider.Parent()
		edge := func() float32 {
			boxes, _ := d.doc.BoxesOf(pane)
			if divider.HasClass("dt-grip-left") {
				return boxes.Border.X
			}
			return boxes.Border.X + boxes.Border.W
		}
		if moved := d.dragged(divider, 30, edge); math.Abs(float64(moved-30)) > 1 {
			d.t.Errorf("%s: %s dragged 30 points, the boundary moved %v", view, id, moved)
		}
	}
}

func TestEveryBoundaryOfTheDeveloperToolsIsDragged(t *testing.T) {
	d := drive(t)
	openStorage(t, d, keepingSite(t)+"/")
	d.ok("POST", "/{s}/window/rect", `{"width":1600,"height":900}`)
	d.tools.SetHeight(600)
	d.world.RunFrames(2)
	walked := 0

	d.clickOn("#dt-tab-network")
	walked += d.walkColumns("Network")
	d.clickOn("#dt-row-" + strconv.Itoa(d.session().log.Rows()[0].ID))
	walked += d.walkColumns("Network, details")
	d.walkPanes("Network", "dt-grip-network-details")

	d.clickOn("#dt-tab-inspector")
	d.walkPanes("Inspector", "dt-grip-inspector-styles", "dt-grip-inspector-side")

	d.clickOn("#dt-tab-storage")
	walked += d.walkColumns("Local storage")
	d.walkPanes("Storage", "dt-grip-storage-side", "dt-grip-storage-detail")
	d.clickOn("#dt-storage-side-session")
	walked += d.walkColumns("Session storage")
	d.clickOn("#dt-storage-side-cookies")
	walked += d.walkColumns("Cookies")
	d.clickOn("#dt-storage-side-idb-notes-db-notes")
	walked += d.walkColumns("IndexedDB store")

	if err := d.profiler.Load(recording(t)); err != nil {
		t.Fatal(err)
	}
	d.clickOn("#dt-tab-performance")
	walked += d.walkColumns("Performance overview")
	d.walkPanes("Performance overview", "dt-grip-performance-pane")
	d.clickOn("#dt-perf-pane-go")
	walked += d.walkColumns("Go call tree")
	d.clickOn("#dt-perf-pane-details")
	chart := d.find("#dt-perf-chartbox")
	box, _ := d.doc.BoxOf(d.doc.ByID("dt-perf-chartbox"))
	right := strconv.Itoa(int(box.W / 4))
	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"pointer","id":"mouse","actions":[
		{"type":"pointerMove","origin":{"element-6066-11e4-a52e-4f735466cecf":"`+chart+`"},"x":`+right+`,"y":0},
		{"type":"pointerDown","button":0},{"type":"pause","duration":20},{"type":"pointerUp","button":0}]}]}`)
	d.ok("DELETE", "/{s}/actions", "")
	d.world.RunFrames(2)
	d.clickOn("#" + devtools.OpenFrameID)
	d.clickOn("#dt-perf-pane-frame")
	walked += d.walkColumns("A frame")
	d.walkPanes("A frame", "dt-grip-performance-pane")
	if walked < 40 {
		t.Errorf("the walk dragged %d boundaries between columns", walked)
	}
	d.clean()
}
