package web_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

func scriptedTree(markup string) *web.Tree {
	loader := &web.Loader{Frame: &web.Frame{}, Scripts: true}

	return loader.Local("https://site.test/", markup, web.Links{}).Tree
}

// TestAQuestionAboutAnElementDoesNotWalkWhatItHolds asks for the body of a long page, as each
// question of a script about a box does.
func TestAQuestionAboutAnElementDoesNotWalkWhatItHolds(t *testing.T) {
	tree := scriptedTree(strings.Repeat(`<p class="line"><a href="/a">one</a> two</p>`, 2000))
	body := tree.Document().Body()

	if allocated := testing.AllocsPerRun(20, func() { tree.Make(body) }); allocated > 0 {
		t.Errorf("asking for the body of 4,000 elements allocates %v times", allocated)
	}
}

// TestANodeTakenByAnotherPageLetsGoOfTheFirst moves a link to the tree of another page and holds it
// there, in neither page.
func TestANodeTakenByAnotherPageLetsGoOfTheFirst(t *testing.T) {
	second := scriptedTree(`<p>second</p>`)
	gone := make(chan struct{})
	link := func() *webdom.Node {
		first := scriptedTree(`<p><a id="link" href="/a">one</a></p>`)
		runtime.AddCleanup(first, func(done chan struct{}) { close(done) }, gone)
		link := first.ByID("link")
		second.Take(first, link)

		return link
	}()

	for range 50 {
		runtime.GC()
		select {
		case <-gone:
			runtime.KeepAlive(link)
			return
		default:
		}
	}
	t.Error("a link that left it keeps the first page")
	runtime.KeepAlive(link)
}

func TestACellThatLeavesItsPageWrapsItsPicturesAgain(t *testing.T) {
	const picture = `<img src="data:image/gif;base64,R0lGODlhAQABAAAAACwAAAAAAQABAAA=">`
	first := scriptedTree(`<table><tr><td id="cell">` + picture + picture + `</td></tr></table>`)
	second := scriptedTree(`<!DOCTYPE html><p>second</p>`)
	cell := first.ByID("cell")
	space := func(tree *web.Tree) string {
		tree.Document().Layout(geom.V2(400, 300))
		value, _ := css.ComputedValue(tree.Document(), cell, "white-space")

		return value
	}
	if got := space(first); got != "nowrap" {
		t.Fatalf("in a page in quirks mode the cell has white-space %s", got)
	}

	second.Take(first, cell)
	second.Insert(second.Document().Body(), cell, nil)
	if got := space(second); got != "normal" {
		t.Errorf("in a page without quirks it has white-space %s", got)
	}
}
