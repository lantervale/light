//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the driver is checked against the screen whose tools it drags

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/light/pkg/config"
)

// openNetwork opens the developer tools on Network over WebDriver, a
// page of the crypt loaded, and turns to light's own window.
func openNetwork(t *testing.T, d *driven, address string) {
	t.Helper()
	d.begin("{}")
	d.open(address)
	d.ok("POST", "/{s}/light/devtools", `{"open":true}`)
	d.world.RunFrames(2)
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
}

// dragBy drags element by dx over WebDriver: pressed in its middle,
// moved and let go.
func (d *driven) dragBy(element string, dx int) {
	d.t.Helper()
	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"pointer","id":"mouse","actions":[
		{"type":"pointerMove","origin":{"element-6066-11e4-a52e-4f735466cecf":"`+element+`"},"x":0,"y":0},
		{"type":"pointerDown","button":0},{"type":"pause","duration":20},
		{"type":"pointerMove","origin":"pointer","x":`+strconv.Itoa(dx/2)+`,"y":2},
		{"type":"pointerMove","origin":"pointer","x":`+strconv.Itoa(dx-dx/2)+`,"y":0},
		{"type":"pause","duration":20},{"type":"pointerUp","button":0}]}]}`)
	d.ok("DELETE", "/{s}/actions", "")
	d.world.RunFrames(2)
}

// columnWidth is the width a column of the developer tools' table has,
// border box.
func (d *driven) columnWidth(id string) float32 {
	d.t.Helper()
	boxes, ok := d.doc.BoxesOf(d.doc.ByID(id))
	if !ok {
		d.t.Fatalf("%s is not shown", id)
	}
	return boxes.Border.W
}

func TestANetworkColumnIsDraggedOverWebDriverAndKeptForTheNextRun(t *testing.T) {
	srv, _ := crypt(t)
	dir := t.TempDir()
	d := driveWith(t, Options{Dir: dir, Downloads: t.TempDir()})
	openNetwork(t, d, srv.URL+"/")
	before := d.columnWidth("dt-column-network-domain")
	d.dragBy(d.find("#dt-grip-network-domain"), 80)
	after := d.columnWidth("dt-column-network-domain")
	if after != before+80 {
		t.Fatalf("dragged 80 to the right the Domain column went from %v to %v", before, after)
	}
	if kept := d.config.Width("network.domain"); kept != int(after) {
		t.Fatalf("the settings keep %d for the Domain column, not %v", kept, after)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	saved, err := config.Load(filepath.Join(dir, configFile))
	if err != nil || saved.Width("network.domain") != int(after) {
		t.Fatalf("the file keeps %q, %v", saved.ToolsWidths, err)
	}

	again := driveWith(t, Options{Dir: dir, Downloads: t.TempDir()})
	openNetwork(t, again, srv.URL+"/")
	if got := again.columnWidth("dt-column-network-domain"); got != after {
		t.Fatalf("the next run shows the Domain column %v wide, not the %v kept", got, after)
	}
	again.clean()
}

func TestANetworkHeaderClickedOverWebDriverSortsBySizeAndASecondReverses(t *testing.T) {
	srv, _ := crypt(t)
	d := drive(t)
	openNetwork(t, d, srv.URL+"/")
	sizes := func() []int {
		var shown []int
		for _, row := range d.doc.ByID("dt-rows").Children()[1:] {
			id := strings.TrimPrefix(row.ID(), "dt-row-")
			for _, r := range d.session().log.Rows() {
				if strconv.Itoa(r.ID) == id {
					shown = append(shown, int(r.Size))
				}
			}
		}
		return shown
	}
	if len(sizes()) < 3 {
		t.Fatalf("the page's load lists %v", sizes())
	}
	d.ok("POST", "/{s}/element/"+d.find("#dt-column-network-size")+"/click", "{}")
	d.world.RunFrames(2)
	if got := sizes(); !slices.IsSorted(got) {
		t.Fatalf("sorted by size the rows read %v", got)
	}
	d.ok("POST", "/{s}/element/"+d.find("#dt-column-network-size")+"/click", "{}")
	d.world.RunFrames(2)
	got := sizes()
	slices.Reverse(got)
	if !slices.IsSorted(got) || !d.doc.ByID("dt-column-network-size").HasClass("descending") {
		t.Fatalf("a second click leaves the sizes %v", sizes())
	}
	d.clean()
}
