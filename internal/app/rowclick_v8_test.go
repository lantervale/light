//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the driver is checked against the screen whose tools it clicks

import (
	"strconv"
	"testing"
)

func TestAPointerClickOverWebDriverSelectsARequestOfTheTools(t *testing.T) {
	srv, _ := crypt(t)
	d := drive(t)
	d.begin("{}")
	d.open(srv.URL + "/")
	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"key","id":"keys","actions":[`+
		`{"type":"keyDown","value":""},{"type":"keyUp","value":""}]}]}`)
	d.ok("DELETE", "/{s}/actions", "")
	d.world.RunFrames(3)
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	id := "dt-row-" + strconv.Itoa(d.session().log.Rows()[1].ID)
	row := d.find("#" + id)
	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"pointer","id":"mouse","actions":[
		{"type":"pointerMove","origin":{"element-6066-11e4-a52e-4f735466cecf":"`+row+`"},"x":0,"y":0},
		{"type":"pointerDown","button":0},{"type":"pause","duration":20},{"type":"pointerUp","button":0}]}]}`)
	d.ok("DELETE", "/{s}/actions", "")
	d.world.RunFrames(3)
	if !d.doc.ByID(id).HasClass("selected") || !d.doc.ByID("dt-details").HasClass("shown") {
		t.Fatalf("a pointer click on a request leaves it %v, its details not shown", attr(d.doc.ByID(id), "class"))
	}
	if page := d.session().pages[d.browser.Tab().Current()]; page.Doc.Selection().Text != "" {
		t.Fatalf("the click selected %q in the page under the tools", page.Doc.Selection().Text)
	}
	d.clean()
}
