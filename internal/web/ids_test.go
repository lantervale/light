package web_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"golang.org/x/net/html"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// treeOf is the tree of a page of that markup.
func treeOf(markup string) *web.Tree {
	loader := &web.Loader{Frame: &web.Frame{}, Scripts: true}
	return loader.Local("https://site.test/", markup, web.Links{}).Tree
}

// firstOf is the first element of the page of that id, found by reading
// the page from its start.
func firstOf(n *webdom.Node, id string) *webdom.Node {
	if webdom.KindOf(n) == webdom.KindElement && web.IDOf(n) == id {
		return n
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if found := firstOf(c, id); found != nil {
			return found
		}
	}
	return nil
}

// called is the element of the page whose data-n is name.
func called(t *testing.T, tree *web.Tree, name string) *webdom.Node {
	t.Helper()
	var find func(n *webdom.Node) *webdom.Node
	find = func(n *webdom.Node) *webdom.Node {
		if value, _ := tree.Attr(n, "data-n"); webdom.KindOf(n) == webdom.KindElement && value == name {
			return n
		}
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			if found := find(c); found != nil {
				return found
			}
		}
		return nil
	}
	found := find(tree.Root())
	if found == nil {
		t.Fatalf("the page has no element named %q", name)
	}
	return found
}

// holds checks that the element of an id is the one named, "" for none.
func holds(t *testing.T, tree *web.Tree, when, id, want string) {
	t.Helper()
	got := ""
	if n := tree.ByID(id); n != nil {
		got, _ = tree.Attr(n, "data-n")
	}
	if got != want {
		t.Errorf("%s, #%s is %q, want %q", when, id, got, want)
	}
}

const twice = `<div data-n="box"><p id="x" data-n="one"></p><p id="x" data-n="two"></p></div><div data-n="end"></div>`

func TestTheFirstInTheTreeAnswersForAnIDHeldTwice(t *testing.T) {
	tree := treeOf(twice)
	one, two := called(t, tree, "one"), called(t, tree, "two")
	box, end := called(t, tree, "box"), called(t, tree, "end")
	holds(t, tree, "as read", "x", "one")

	tree.Insert(end, one, nil)
	holds(t, tree, "the first moved after the second", "x", "two")

	tree.Insert(box, one, two)
	holds(t, tree, "moved back before it", "x", "one")

	tree.Remove(one)
	holds(t, tree, "the first removed", "x", "two")

	added := tree.Element("p", "")
	tree.SetAttr(added, "id", "x")
	tree.SetAttr(added, "data-n", "added")
	holds(t, tree, "a third made, out of the page", "x", "two")

	tree.Insert(box, added, two)
	holds(t, tree, "the third inserted before", "x", "added")

	tree.Remove(box)
	holds(t, tree, "their parent removed", "x", "")

	tree.Insert(end, box, nil)
	holds(t, tree, "their parent put back", "x", "added")
}

func TestAnElementAnswersForAnIDBeforeWhatItHolds(t *testing.T) {
	tree := treeOf(`<div id="x" data-n="outer"><p id="x" data-n="inner"></p></div>`)
	holds(t, tree, "nested", "x", "outer")

	tree.RemoveAttr(called(t, tree, "outer"), "id")
	holds(t, tree, "the outer one's id removed", "x", "inner")

	tree.SetAttr(called(t, tree, "outer"), "id", "x")
	holds(t, tree, "the outer one's id set again", "x", "outer")
}

func TestAnIDAScriptChangesIsFollowed(t *testing.T) {
	tree := treeOf(`<p id="old" data-n="p"></p>`)
	p := called(t, tree, "p")
	holds(t, tree, "as read", "old", "p")

	tree.SetAttr(p, "id", "new")
	holds(t, tree, "set", "old", "")
	holds(t, tree, "set", "new", "p")

	tree.SetAttrNS(p, "", "", "id", "third")
	holds(t, tree, "set by its namespace", "new", "")
	holds(t, tree, "set by its namespace", "third", "p")

	tree.ReplaceAttrNS(p, "", "", "id", "fourth")
	holds(t, tree, "replaced", "third", "")
	holds(t, tree, "replaced", "fourth", "p")

	tree.RemoveAttrNS(p, "", "id")
	holds(t, tree, "removed by its namespace", "fourth", "")

	tree.SetAttr(p, "id", "")
	holds(t, tree, "emptied", "", "")
}

func TestAnElementTakenToAnotherPageLeavesItsID(t *testing.T) {
	from, to := treeOf(`<p id="x" data-n="p"></p>`), treeOf(`<div data-n="box"></div>`)
	p := called(t, from, "p")
	holds(t, from, "as read", "x", "p")
	holds(t, to, "as read", "x", "")

	to.Take(from, p)
	holds(t, from, "taken", "x", "")
	holds(t, to, "taken, out of the page", "x", "")

	to.Insert(called(t, to, "box"), p, nil)
	holds(t, to, "inserted", "x", "p")
}

func TestWhatATemplateHoldsAnswersForNoID(t *testing.T) {
	tree := treeOf(`<template><p id="x"></p></template>`)
	holds(t, tree, "in a template", "x", "")
}

// TestTheIDsFollowAnyChange makes changes at random and holds each id's
// answer to the one a walk of the page gives.
func TestTheIDsFollowAnyChange(t *testing.T) {
	const elements, changes, ids = 40, 4000, 6
	random := rand.New(rand.NewPCG(1, 2))
	tree := treeOf(`<div data-n="top"></div>`)
	top := called(t, tree, "top")
	nodes := []*webdom.Node{top}
	for range elements {
		nodes = append(nodes, tree.Element("p", ""))
	}
	under := func(n, of *webdom.Node) bool {
		for ; n != nil; n = webdom.Parent(n) {
			if n == of {
				return true
			}
		}
		return false
	}

	for change := range changes {
		n := nodes[1+random.IntN(elements)]
		id := fmt.Sprint("id", random.IntN(ids))
		switch random.IntN(5) {
		case 0:
			tree.Remove(n)
		case 1:
			tree.SetAttr(n, "id", id)
		case 2:
			tree.RemoveAttr(n, "id")
		default:
			into := nodes[random.IntN(len(nodes))]
			if !under(into, n) {
				tree.Insert(into, n, webdom.FirstChild(into))
			}
		}
		for i := range ids {
			asked := fmt.Sprint("id", i)
			if got, want := tree.ByID(asked), firstOf(tree.Root(), asked); got != want {
				t.Fatalf("after change %d, #%s is %p, the first in the page %p", change, asked, got, want)
			}
		}
	}
}
