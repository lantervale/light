//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the driver is checked against the screen whose tools it drags

import (
	"bytes"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/google/pprof/profile"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/internal/profiler"
)

// boundary is a divider of the developer tools: the grip dragged, and
// whether it is on the left edge of what it sizes, which a drag to the
// left widens.
type boundary struct {
	grip string
	left bool
}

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

// checkBoundaries drags each boundary by 30 points and checks that what
// it sizes moved by as much.
func (d *driven) checkBoundaries(view string, boundaries ...boundary) {
	d.t.Helper()
	for _, b := range boundaries {
		grip := d.doc.ByID(b.grip)
		if grip == nil {
			d.t.Errorf("%s: no divider %s", view, b.grip)
			continue
		}
		d.doc.ScrollIntoView(grip)
		d.world.RunFrames(2)
		sized := grip.Parent()
		before, _ := d.doc.BoxesOf(sized)
		by := 30
		if b.left {
			by = -30
		}
		d.dragBy(d.find("#"+b.grip), by)
		after, _ := d.doc.BoxesOf(d.doc.ByID(b.grip).Parent())
		if moved := after.Border.W - before.Border.W; math.Abs(float64(moved-30)) > 1 {
			d.t.Errorf("%s: %s dragged 30 points widened what it sizes by %v", view, b.grip, moved)
		}
	}
}

func TestEveryBoundaryOfTheDeveloperToolsIsDragged(t *testing.T) {
	d := drive(t)
	openStorage(t, d, keepingSite(t)+"/")
	d.tools.SetHeight(560)
	d.world.RunFrames(2)

	d.clickOn("#dt-tab-network")
	d.clickOn("#dt-row-" + strconv.Itoa(d.session().log.Rows()[0].ID))
	d.checkBoundaries("Network",
		boundary{grip: "dt-grip-network-status"}, boundary{grip: "dt-grip-network-method"},
		boundary{grip: "dt-grip-network-domain"}, boundary{grip: "dt-grip-network-details", left: true},
		boundary{grip: "dt-grip-network-names"})

	d.clickOn("#dt-tab-inspector")
	d.checkBoundaries("Inspector",
		boundary{grip: "dt-grip-inspector-styles", left: true}, boundary{grip: "dt-grip-inspector-side", left: true})

	d.clickOn("#dt-tab-storage")
	d.checkBoundaries("Local storage",
		boundary{grip: "dt-grip-storage-side"}, boundary{grip: "dt-grip-storage-detail", left: true},
		boundary{grip: "dt-grip-storage-local-key"}, boundary{grip: "dt-grip-storage-local-size"})
	d.clickOn("#dt-storage-side-cookies")
	d.checkBoundaries("Cookies",
		boundary{grip: "dt-grip-storage-cookies-name"}, boundary{grip: "dt-grip-storage-cookies-domain"},
		boundary{grip: "dt-grip-storage-cookies-expires"}, boundary{grip: "dt-grip-storage-cookies-flags"},
		boundary{grip: "dt-grip-storage-cookies-size"}, boundary{grip: "dt-grip-storage-attrs-labels"})
	d.clickOn("#dt-storage-side-idb-notes-db-notes")
	d.checkBoundaries("IndexedDB store",
		boundary{grip: "dt-grip-storage-idb-notes-db-notes-key"},
		boundary{grip: "dt-grip-storage-idb-notes-db-notes-index-byTag"},
		boundary{grip: "dt-grip-storage-attrs-labels"})

	if err := d.profiler.Load(recording(t)); err != nil {
		t.Fatal(err)
	}
	d.clickOn("#dt-tab-performance")
	d.checkBoundaries("Performance overview",
		boundary{grip: "dt-grip-performance-tracks-labels"}, boundary{grip: "dt-grip-performance-costs-where"},
		boundary{grip: "dt-grip-performance-costs-per-frame"}, boundary{grip: "dt-grip-performance-costs-total"},
		boundary{grip: "dt-grip-performance-costs-frames"}, boundary{grip: "dt-grip-performance-pane", left: true},
		boundary{grip: "dt-grip-performance-facts-labels"})
	d.clickOn("#dt-perf-pane-go")
	d.checkBoundaries("Go call tree",
		boundary{grip: "dt-grip-performance-calls-self"}, boundary{grip: "dt-grip-performance-calls-total"},
		boundary{grip: "dt-grip-performance-calls-share"})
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
	d.checkBoundaries("A frame",
		boundary{grip: "dt-grip-performance-lanes-names"}, boundary{grip: "dt-grip-performance-pane", left: true},
		boundary{grip: "dt-grip-performance-facts-labels"})
	d.clean()
}
