package web //nolint:testpackage // the builder's parts tested are unexported

import (
	"testing"

	"github.com/lantervale/ember/geom"
)

// A page's canvas is a replaced box, 300 by 150 without attributes, of
// its width and height attributes with them, its ratio kept where CSS
// sets one side; what it holds is for browsers that draw no canvas.
// Chrome's sizes.
func TestACanvasIsAReplacedBoxOfItsAttributesSize(t *testing.T) {
	doc, _ := built(t, `<body style="margin: 0">
		<canvas id="bare">not <b id="fallback">shown</b></canvas>
		<canvas id="sized" width="40" height="20"></canvas>
		<canvas id="styled" width="40" height="20" style="width: 100px"></canvas>`, nil)

	doc.Layout(geom.V2(800, 600))

	for id, want := range map[string]geom.Vec2{
		"bare":   geom.V2(300, 150),
		"sized":  geom.V2(40, 20),
		"styled": geom.V2(100, 50),
	} {
		n := doc.ByID(id)
		if n == nil {
			t.Errorf("no canvas #%s was built", id)
			continue
		}
		if n.Tag().String() != "canvas" {
			t.Errorf("#%s is a %s", id, n.Tag())
		}
		if got := doc.BorderBox(n); geom.V2(got.W, got.H) != want {
			t.Errorf("#%s is %v by %v, want %v", id, got.W, got.H, want)
		}
	}
	if held := doc.ByID("fallback"); held == nil || doc.BorderBox(held) != (geom.Rect{}) {
		t.Error("what the canvas holds for browsers that draw none is not in it, or is drawn")
	}
}
