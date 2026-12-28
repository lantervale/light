package web_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/light/internal/web"
)

const amongScripts = `<style>
	i:nth-child(2) { font-weight: 900; }
	script + b { font-weight: 800; }
</style>
<div id="box"><script>var a = "some words";</script><i id="second">x</i><script></script><b id="after">y</b></div>`

func scriptedPage(markup string) *web.Page {
	loader := &web.Loader{Frame: &web.Frame{}, Scripts: true}
	page := loader.Local("https://site.test/", markup, web.Links{})
	page.Doc.Layout(geom.V2(400, 400))

	return page
}

func assertStyle(t *testing.T, d *ui.Document, n *ui.Node, name, want string) {
	t.Helper()
	if got, _ := css.ComputedValue(d, n, name); got != want {
		t.Errorf("%s of %s is %s, want %s", name, n.TagName(), got, want)
	}
}

func TestAScriptCountsAmongItsSiblings(t *testing.T) {
	d := scriptedPage(amongScripts).Doc

	assertStyle(t, d, d.ByID("second"), "font-weight", "900")
	assertStyle(t, d, d.ByID("after"), "font-weight", "800")
}

func TestAScriptStandsWhereThePageHasItAndIsNotDrawn(t *testing.T) {
	page := scriptedPage(amongScripts)
	box := page.Tree.ByID("box")

	for c := box.FirstChild; c != nil; c = c.NextSibling {
		u := page.Tree.Node(c)
		if u == nil || u.Parent() != page.Tree.Node(box) {
			t.Fatalf("ember has the %s elsewhere", c.Data)
		}
		boxes, drawn := page.Doc.BoxesOf(u)
		if c.Data == "script" && drawn && boxes.Border.W > 0 {
			t.Errorf("a script is drawn %v wide", boxes.Border.W)
		}
	}
}

func TestAScriptMovedStandsInItsNewPlace(t *testing.T) {
	page := scriptedPage(amongScripts)
	tree := page.Tree
	box := tree.ByID("box")
	first := box.FirstChild

	tree.Remove(first)
	page.Doc.Layout(geom.V2(400, 400))
	assertStyle(t, page.Doc, page.Doc.ByID("second"), "font-weight", "normal")

	tree.Insert(box, first, box.FirstChild)
	page.Doc.Layout(geom.V2(400, 400))
	assertStyle(t, page.Doc, page.Doc.ByID("second"), "font-weight", "900")
}
