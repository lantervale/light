package web_test

import (
	"testing"

	"github.com/lantervale/ember/dom"

	"github.com/lantervale/light/internal/web"
)

func TestAnAttributeOfANamespaceIsHeldAsItIsWritten(t *testing.T) {
	const xlink, own = "http://www.w3.org/1999/xlink", "urn:x"

	loader := &web.Loader{Frame: &web.Frame{}, Scripts: true}
	page := loader.Local("https://site.test/", `<p id="p" kind="plain">words</p>`, web.Links{})
	tree, n, held := page.Tree, page.Tree.ByID("p"), page.Doc.ByID("p")

	holds := func(when, namespace, local, name, value string) {
		t.Helper()
		if got, has := dom.AttrNS(held, namespace, local); !has || got != value {
			t.Errorf("%s: ember holds %q, %v", when, got, has)
		}
		if got, has := held.Attr(name); !has || got != value {
			t.Errorf("%s: by its name %s it is %q, %v", when, name, got, has)
		}
	}

	tree.SetAttrNS(n, xlink, "xlink", "href", "#a")
	holds("set", xlink, "href", "xlink:href", "#a")
	if _, has := held.Attr("href"); has {
		t.Error("an xlink:href is held as an href")
	}

	tree.SetAttrNS(n, own, "y", "kind", "1")
	holds("beside one of no namespace", own, "kind", "y:kind", "1")
	holds("the one of no namespace", "", "kind", "kind", "plain")

	tree.ReplaceAttrNS(n, own, "z", "kind", "2")
	holds("under another prefix", own, "kind", "z:kind", "2")
	if _, has := held.Attr("y:kind"); has {
		t.Error("the one it replaced is still held")
	}

	tree.RemoveAttrNS(n, own, "kind")
	if _, has := dom.AttrNS(held, own, "kind"); has {
		t.Error("one that a script removed is still held")
	}
	holds("the other kind", "", "kind", "kind", "plain")
}
