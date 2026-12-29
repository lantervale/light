package web_test

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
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

func assertWeight(t *testing.T, d *ui.Document, n *ui.Node, want string) {
	t.Helper()
	if got, _ := css.ComputedValue(d, n, "font-weight"); got != want {
		t.Errorf("the weight of %s is %s, want %s", n.TagName(), got, want)
	}
}

func TestAScriptCountsAmongItsSiblings(t *testing.T) {
	d := scriptedPage(amongScripts).Doc

	assertWeight(t, d, d.ByID("second"), "900")
	assertWeight(t, d, d.ByID("after"), "800")
}

func TestAScriptStandsWhereThePageHasItAndIsNotDrawn(t *testing.T) {
	page := scriptedPage(amongScripts)
	box := page.Tree.ByID("box")

	for c := webdom.FirstChild(box); c != nil; c = webdom.NextSibling(c) {
		u := page.Tree.Node(c)
		if u == nil || u.Parent() != page.Tree.Node(box) {
			t.Fatalf("ember has the %s elsewhere", webdom.TagName(c))
		}
		boxes, drawn := page.Doc.BoxesOf(u)
		if webdom.IsHTML(c, webdom.Script) && drawn && boxes.Border.W > 0 {
			t.Errorf("a script is drawn %v wide", boxes.Border.W)
		}
	}
}

func TestAScriptMovedStandsInItsNewPlace(t *testing.T) {
	page := scriptedPage(amongScripts)
	tree := page.Tree
	box := tree.ByID("box")
	first := webdom.FirstChild(box)

	tree.Remove(first)
	page.Doc.Layout(geom.V2(400, 400))
	assertWeight(t, page.Doc, page.Doc.ByID("second"), "normal")

	tree.Insert(box, first, webdom.FirstChild(box))
	page.Doc.Layout(geom.V2(400, 400))
	assertWeight(t, page.Doc, page.Doc.ByID("second"), "900")
}

func TestWhatIsNeverDrawnStandsInItsPlaceWithScriptsAndWithout(t *testing.T) {
	const markup = `<head><title>Vault</title><meta name="depth"></head><body><p id="first">one</p>` +
		`<style>p { color: red }</style><link rel="canonical" href="/x"><template><b id="held">held</b></template>` +
		`<base href="/"><script>run()</script><p id="last">two</p>`

	for _, scripts := range []bool{false, true} {
		loader := &web.Loader{Frame: &web.Frame{}, Scripts: scripts}
		doc := loader.Local("https://site.test/", markup, web.Links{}).Doc
		doc.Layout(geom.V2(400, 400))

		if got := tagsIn(doc.HTML()); got != "head body" {
			t.Errorf("scripts %v: the html element holds %s", scripts, got)
		}
		if got := tagsIn(doc.HTML().Children()[0]); got != "title meta" {
			t.Errorf("scripts %v: the head holds %s", scripts, got)
		}
		if got := tagsIn(doc.Body()); got != "p style link template base script p" {
			t.Errorf("scripts %v: the body holds %s", scripts, got)
		}
		if doc.ByID("held") != nil {
			t.Errorf("scripts %v: what a template holds is among its children", scripts)
		}
		first, last := doc.BorderBox(doc.ByID("first")), doc.BorderBox(doc.ByID("last"))
		if gap := last.Y - first.Y - first.H; gap > 20 {
			t.Errorf("scripts %v: %v points stand between the paragraphs, more than their margin", scripts, gap)
		}
	}
}

func TestANoscriptIsDrawnWhereNoScriptsRunAlone(t *testing.T) {
	const markup = `<style>
			@layer page { noscript { display: block !important; } }
			noscript { display: block; }
			body noscript.shown { display: flex !important; }
		</style>
		<body><noscript class="shown"><p id="without">Turn scripts on.</p></noscript>`

	for _, scripts := range []bool{false, true} {
		loader := &web.Loader{Frame: &web.Frame{}, Scripts: scripts}
		doc := loader.Local("https://site.test/", markup, web.Links{}).Doc
		doc.Layout(geom.V2(400, 400))

		drawn := doc.BorderBox(doc.Body()).H > 0
		if drawn == scripts {
			t.Errorf("scripts %v: what is for a browser without scripts is drawn: %v", scripts, drawn)
		}
	}
}

func tagsIn(n *ui.Node) string {
	var tags []string
	for _, c := range n.Children() {
		if !c.IsText() {
			tags = append(tags, c.TagName())
		}
	}

	return strings.Join(tags, " ")
}
