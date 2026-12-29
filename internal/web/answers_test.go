package web_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// names checks that the document answers a name with the element named,
// "" for none.
func names(t *testing.T, tree *web.Tree, when, name, want string) {
	t.Helper()
	got := ""
	if n := tree.ByName(name); n != nil {
		got, _ = tree.Attr(n, "data-n")
	}
	if got != want {
		t.Errorf("%s, document.%s is %q, want %q", when, name, got, want)
	}
}

func TestTheDocumentAnswersByNameAndForSomeByID(t *testing.T) {
	for _, c := range []struct{ what, markup, want string }{
		{"a form's name", `<form name="x" data-n="n"></form>`, "n"},
		{"a picture's name", `<img name="x" data-n="n">`, "n"},
		{"an embed's name", `<embed name="x" data-n="n">`, "n"},
		{"an object's name", `<object name="x" data-n="n"></object>`, "n"},
		{"a frame's name", `<iframe name="x" data-n="n"></iframe>`, "n"},
		{"an object's id", `<object id="x" data-n="n"></object>`, "n"},
		{"the id of an object that has another name", `<object id="x" name="y" data-n="n"></object>`, "n"},
		{"the id of a picture that has a name", `<img id="x" name="y" data-n="n">`, "n"},
		{"one id and name", `<img id="x" name="x" data-n="n">`, "n"},
		{"the id of a picture without a name", `<img id="x" data-n="n">`, ""},
		{"the id of a picture of an empty name", `<img id="x" name="" data-n="n">`, ""},
		{"a form's id", `<form id="x" data-n="n"></form>`, ""},
		{"a frame's id", `<iframe id="x" name="y" data-n="n"></iframe>`, ""},
		{"a paragraph's name", `<p name="x" data-n="n"></p>`, ""},
		{"a field's name", `<input name="x" data-n="n">`, ""},
		{"the first in the tree", `<object id="x" data-n="one"></object><img name="x" data-n="two">`, "one"},
	} {
		names(t, treeOf(c.markup), c.what, "x", c.want)
	}
}

func TestTheDocumentFollowsTheNamesAScriptChanges(t *testing.T) {
	tree := treeOf(`<img id="x" data-n="img"><object id="x" data-n="object"></object>`)
	img, object := called(t, tree, "img"), called(t, tree, "object")
	names(t, tree, "as read", "x", "object")

	tree.SetAttr(img, "name", "y")
	names(t, tree, "the picture given a name", "x", "img")
	names(t, tree, "the picture given a name", "y", "img")

	tree.SetAttrNS(img, "", "", "name", "z")
	names(t, tree, "the name changed", "y", "")
	names(t, tree, "the name changed", "z", "img")

	tree.RemoveAttr(img, "name")
	names(t, tree, "the name removed", "z", "")
	names(t, tree, "the name removed", "x", "object")

	tree.Remove(object)
	names(t, tree, "the object removed", "x", "")
}

// based checks which base element is the page's, "" for none.
func based(t *testing.T, tree *web.Tree, when, want string) {
	t.Helper()
	got := ""
	if n := tree.Base(); n != nil {
		got, _ = tree.Attr(n, "data-n")
	}
	if got != want {
		t.Errorf("%s, the base is %q, want %q", when, got, want)
	}
}

func TestTheBaseIsTheFirstWithAnAddress(t *testing.T) {
	tree := treeOf(`<div data-n="box"><base data-n="bare"><base href="/a" data-n="a"><base href="/b" data-n="b"></div>`)
	box, bare, a, b := called(t, tree, "box"), called(t, tree, "bare"), called(t, tree, "a"), called(t, tree, "b")
	based(t, tree, "as read", "a")

	tree.SetAttr(bare, "href", "")
	based(t, tree, "the first given an empty address", "bare")

	tree.RemoveAttr(bare, "href")
	based(t, tree, "its address removed", "a")

	tree.Insert(box, b, a)
	based(t, tree, "the last moved before", "b")

	tree.Remove(b)
	based(t, tree, "it removed", "a")

	tree.Remove(box)
	based(t, tree, "their parent removed", "")

	tree.Insert(webdom.LastChild(tree.Root()), box, nil)
	based(t, tree, "their parent put back", "a")
}

func TestABaseAddedToAPageThatHadNoneIsFound(t *testing.T) {
	tree := treeOf(`<div data-n="box"></div>`)
	based(t, tree, "as read", "")

	added := tree.Element("base", "")
	tree.SetAttr(added, "data-n", "added")
	tree.SetAttr(added, "href", "/")
	based(t, tree, "made, out of the page", "")

	tree.Insert(called(t, tree, "box"), added, nil)
	based(t, tree, "inserted", "added")
}

// firstNamed is the first element of the page the document answers a
// name for, as the standard says it, found by reading the page.
func firstNamed(tree *web.Tree, n *webdom.Node, name string) *webdom.Node {
	own, _ := tree.Attr(n, "name")
	id, _ := tree.Attr(n, "id")
	byName := slices.Contains([]string{"form", "img", "object", "iframe"}, webdom.TagName(n)) && own == name
	byID := (webdom.TagName(n) == "object" || webdom.TagName(n) == "img" && own != "") && id == name
	if byName || byID {
		return n
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if found := firstNamed(tree, c, name); found != nil {
			return found
		}
	}
	return nil
}

// holdsFrame reports whether n or an element under it is an iframe of
// that name, found by reading the page.
func holdsFrame(tree *web.Tree, n *webdom.Node, name string) bool {
	own, _ := tree.Attr(n, "name")
	if webdom.TagName(n) == "iframe" && own == name {
		return true
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if holdsFrame(tree, c, name) {
			return true
		}
	}
	return false
}

func TestThePageKnowsTheNamesOfItsFrames(t *testing.T) {
	for _, c := range []struct {
		what, markup string
		want         bool
	}{
		{"a frame's name", `<iframe name="x"></iframe>`, true},
		{"the name of a frame inside another element", `<div><p><iframe name="x"></iframe></p></div>`, true},
		{"the second of two frames", `<iframe name="y"></iframe><iframe name="x"></iframe>`, true},
		{"a frame's id", `<iframe id="x"></iframe>`, false},
		{"a form's name", `<form name="x"></form>`, false},
		{"an element's id", `<p id="x"></p>`, false},
		{"a frame svg has no such thing as", `<svg><iframe name="x"/></svg>`, false},
	} {
		if got := treeOf(c.markup).HasFrame("x"); got != c.want {
			t.Errorf("%s: a frame named x is %t, want %t", c.what, got, c.want)
		}
	}
	if treeOf(`<iframe name=""></iframe>`).HasFrame("") {
		t.Error("a frame of an empty name has a name")
	}
}

func TestTheNamesFollowAnyChange(t *testing.T) {
	const elements, changes, known = 40, 4000, 5
	random := rand.New(rand.NewPCG(3, 4))
	tree := treeOf(`<div data-n="top"></div>`)
	top := called(t, tree, "top")
	tags := []string{"form", "img", "object", "iframe", "p"}
	nodes := []*webdom.Node{top}
	for i := range elements {
		nodes = append(nodes, tree.Element(tags[i%len(tags)], ""))
	}
	inside := func(n, of *webdom.Node) bool {
		for ; n != nil; n = webdom.Parent(n) {
			if n == of {
				return true
			}
		}
		return false
	}

	for change := range changes {
		n := nodes[1+random.IntN(elements)]
		attribute := []string{"id", "name"}[random.IntN(2)]
		switch random.IntN(5) {
		case 0:
			tree.Remove(n)
		case 1:
			tree.SetAttr(n, attribute, fmt.Sprint("n", random.IntN(known)))
		case 2:
			tree.RemoveAttr(n, attribute)
		default:
			into := nodes[random.IntN(len(nodes))]
			if !inside(into, n) {
				tree.Insert(into, n, webdom.FirstChild(into))
			}
		}
		for i := range known {
			asked := fmt.Sprint("n", i)
			if got, want := tree.ByName(asked), firstNamed(tree, tree.Root(), asked); got != want {
				t.Fatalf("after change %d, document.%s is %p, the first in the page %p", change, asked, got, want)
			}
			if got, want := tree.HasFrame(asked), holdsFrame(tree, tree.Root(), asked); got != want {
				t.Fatalf("after change %d, the page has a frame named %s: %t, want %t", change, asked, got, want)
			}
		}
	}
}
