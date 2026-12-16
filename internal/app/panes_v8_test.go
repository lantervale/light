//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the driver is checked against the screen whose tools it drags

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/lantervale/light/pkg/config"
)

// openInspector opens the developer tools on the Inspector over
// WebDriver, a page of the crypt loaded, in light's own window.
func openInspector(t *testing.T, d *driven, address string) {
	t.Helper()
	openNetwork(t, d, address)
	d.ok("POST", "/{s}/element/"+d.find("#dt-tab-inspector")+"/click", "{}")
	d.world.RunFrames(2)
}

// doubleClickOn presses element twice over WebDriver, a double click.
func (d *driven) doubleClickOn(element string) {
	d.t.Helper()
	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"pointer","id":"mouse","actions":[
		{"type":"pointerMove","origin":{"element-6066-11e4-a52e-4f735466cecf":"`+element+`"},"x":0,"y":0},
		{"type":"pointerDown","button":0},{"type":"pause","duration":20},{"type":"pointerUp","button":0},
		{"type":"pause","duration":20},
		{"type":"pointerDown","button":0},{"type":"pause","duration":20},{"type":"pointerUp","button":0}]}]}`)
	d.ok("DELETE", "/{s}/actions", "")
	d.world.RunFrames(2)
}

func TestTheInspectorsPanesAreDraggedOverWebDriverKeptAndReset(t *testing.T) {
	srv, _ := crypt(t)
	dir := t.TempDir()
	d := driveWith(t, Options{Dir: dir, Downloads: t.TempDir()})
	openInspector(t, d, srv.URL+"/")
	styles := round(d.columnWidth("dt-insp-styles"))
	side := round(d.columnWidth("dt-insp-side"))
	markup := d.columnWidth("dt-insp-markup")
	d.dragBy(d.find("#dt-grip-inspector-styles"), -100)
	if got := d.columnWidth("dt-insp-styles"); got != styles+100 {
		t.Fatalf("the divider left of Styles dragged 100 to the left leaves Styles %v wide, was %v", got, styles)
	}
	if got := d.columnWidth("dt-insp-markup"); math.Abs(float64(got-(markup-100))) > 1 {
		t.Fatalf("the HTML pane is %v wide after, was %v", got, markup)
	}
	if got := round(d.columnWidth("dt-insp-side")); got != side {
		t.Fatalf("Computed went from %v to %v while Styles was dragged", side, got)
	}
	markup = d.columnWidth("dt-insp-markup")
	d.dragBy(d.find("#dt-grip-inspector-side"), 60)
	if got := d.columnWidth("dt-insp-side"); got != side-60 {
		t.Fatalf("the divider left of Computed dragged 60 to the right leaves it %v wide, was %v", got, side)
	}
	if got := d.columnWidth("dt-insp-markup"); math.Abs(float64(got-markup)) > 1 {
		t.Fatalf("the HTML pane went from %v to %v while Computed was dragged", markup, got)
	}
	kept := d.config.Width("inspector.styles")
	if kept != int(styles+160) || d.config.Width("inspector.side") != int(side-60) {
		t.Fatalf("the settings keep %q", d.config.ToolsWidths)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	saved, err := config.Load(filepath.Join(dir, configFile))
	if err != nil || saved.Width("inspector.styles") != kept {
		t.Fatalf("the file keeps %q, %v", saved.ToolsWidths, err)
	}

	again := driveWith(t, Options{Dir: dir, Downloads: t.TempDir()})
	openInspector(t, again, srv.URL+"/")
	if got := again.columnWidth("dt-insp-styles"); got != float32(kept) {
		t.Fatalf("the next run shows Styles %v wide, not the %d kept", got, kept)
	}
	again.doubleClickOn(again.find("#dt-grip-inspector-styles"))
	if got := round(again.columnWidth("dt-insp-styles")); got != styles || again.config.Width("inspector.styles") != 0 {
		t.Fatalf("a double click leaves Styles %v wide, not its own %v; the settings keep %q", got, styles,
			again.config.ToolsWidths)
	}
	again.clean()
}

// round is a width as a drag starts from it: in whole points.
func round(width float32) float32 {
	return float32(math.Round(float64(width)))
}
