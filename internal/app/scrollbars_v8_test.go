//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the driver is checked against the screen whose tools it scrolls

import (
	"strconv"
	"strings"
	"testing"
)

// crowdedSite is a site whose page asks for sixty pictures, keeps sixty
// keys and a long JSON value, and says sixty lines in the console: every
// area of the tools that lists them overflows.
func crowdedSite(t *testing.T) string {
	t.Helper()
	var pictures strings.Builder
	page := map[string]answer{}
	for i := range 60 {
		name := "/picture-" + strconv.Itoa(i) + ".png"
		pictures.WriteString(`<img src="` + name + `" alt="">`)
		page[name] = typed("image/png", string(picture(t, 2, 2)))
	}
	page["/"] = typed("text/html", `<title>Crowded</title>`+pictures.String()+`<script>
		for (let i = 0; i < 60; i++) {
			localStorage.setItem("key-" + i, "value " + i);
			console.log("line " + i);
		}
		const items = [];
		for (let i = 0; i < 400; i++) items.push({ id: i, name: "item " + i });
		localStorage.setItem("aaa-long", JSON.stringify({ items: items }));
		document.title = "Kept";
	</script>`)
	srv, _ := answers(t, page)
	return srv.URL
}

// overlayBar is how far in from its edge a bar over the content is
// pressed: ember draws one in the last 10 points.
const overlayBar = 5

// scrollsByItsBar checks the area named id overflows on axis ("y" or
// "x") and scrolls when its bar, beside or over the content, is dragged.
func (d *driven) scrollsByItsBar(view, id, axis string) {
	d.t.Helper()
	area := d.doc.ByID(id)
	if area == nil {
		d.t.Errorf("%s: no %s", view, id)
		return
	}
	boxes, _ := d.doc.BoxesOf(area)
	view += " " + id + " " + axis
	pad := boxes.Padding
	scroll := d.doc.Scroll(area)
	content, length, at, room := boxes.Scrollable.Y, pad.H, scroll.Y, boxes.Scrollbar.X
	if axis == "x" {
		content, length, at, room = boxes.Scrollable.X, pad.W, scroll.X, boxes.Scrollbar.Y
	}
	if content <= length {
		d.t.Errorf("%s: holds %v in %v: it does not overflow", view, boxes.Scrollable, pad)
		return
	}
	along := (at + length/2) / content * length
	by := float32(40)
	if at > 0 {
		by = -40
	}
	across := max(room/2, overlayBar)
	point := func(shift float32) string {
		if axis == "x" {
			return strconv.Itoa(int(pad.X+along+shift)) + `,"y":` + strconv.Itoa(int(pad.Y+pad.H-across))
		}
		return strconv.Itoa(int(pad.X+pad.W-across)) + `,"y":` + strconv.Itoa(int(pad.Y+along+shift))
	}
	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"pointer","id":"mouse","actions":[
		{"type":"pointerMove","x":`+point(0)+`},{"type":"pointerDown","button":0},{"type":"pause","duration":20},
		{"type":"pointerMove","x":`+point(by)+`},{"type":"pause","duration":20},{"type":"pointerUp","button":0}]}]}`)
	d.ok("DELETE", "/{s}/actions", "")
	d.world.RunFrames(2)
	after := d.doc.Scroll(area)
	moved := after.Y - scroll.Y
	if axis == "x" {
		moved = after.X - scroll.X
	}
	if moved*by <= 0 {
		d.t.Errorf("%s: its thumb dragged %v leaves it scrolled from %v to %v", view, by, scroll, after)
	}
}

func TestEveryAreaOfTheToolsThatOverflowsShowsItsBarAndScrollsByIt(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(crowdedSite(t) + "/")
	d.until("the page kept its keys", func() bool { return d.text("/{s}/title") == "Kept" })
	d.ok("POST", "/{s}/light/devtools", `{"open":true,"height":300}`)
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	d.world.RunFrames(2)

	d.clickOn("#dt-tab-network")
	d.clickOn("#dt-row-" + strconv.Itoa(d.session().log.Rows()[0].ID))
	d.scrollsByItsBar("Network beside its details", "dt-rows", "x")
	d.scrollsByItsBar("Network beside its details", "dt-rows", "y")
	d.scrollsByItsBar("Network's details", "dt-detail", "y")

	d.clickOn("#dt-tab-console")
	d.scrollsByItsBar("Console", "dt-console", "y")

	d.clickOn("#dt-tab-inspector")
	d.scrollsByItsBar("Inspector", "dt-insp-tree", "y")

	d.clickOn("#dt-tab-storage")
	d.scrollsByItsBar("Storage", "dt-storage-table", "y")
	d.scrollsByItsBar("Storage", "dt-storage-table", "x")
	d.scrollsByItsBar("Storage", "dt-storage-detail", "y")
	d.clean()
}
