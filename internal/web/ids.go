package web

import "golang.org/x/net/html"

// holders are the elements of the page of one id: how many, and the
// first in the tree, nil when it is to be found again.
type holders struct {
	count int
	first *html.Node
}

// IDOf is n's id, "" for none.
func IDOf(n *html.Node) string {
	for _, a := range n.Attr {
		if a.Key == "id" && !Namespaced(a) {
			return a.Val
		}
	}
	return ""
}

// ByID is the first element of the page of that id, nil for none. The
// first question reads the page's ids, and each change of the page keeps
// them from then on: a page that never asks pays nothing for them.
func (t *Tree) ByID(id string) *html.Node {
	if id == "" {
		return nil
	}
	if t.ids == nil {
		t.ids = map[string]holders{}
		t.identify(t.root)
	}

	held, is := t.ids[id]
	if !is {
		return nil
	}
	if held.first == nil {
		held.first = firstWithID(t.root, id)
		t.ids[id] = held
	}
	return held.first
}

// firstWithID is n or the first element under it of that id, nil for
// none.
func firstWithID(n *html.Node, id string) *html.Node {
	if n.Type == html.ElementNode && IDOf(n) == id {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := firstWithID(c, id); found != nil {
			return found
		}
	}
	return nil
}

// identify adds the ids of n and of what is under it, which entered the
// page.
func (t *Tree) identify(n *html.Node) {
	if t.ids == nil {
		return
	}
	if n.Type == html.ElementNode {
		t.hold(n, IDOf(n))
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		t.identify(c)
	}
}

// unidentify takes away the ids of n and of what is under it, which
// leave the page.
func (t *Tree) unidentify(n *html.Node) {
	if t.ids == nil {
		return
	}
	if n.Type == html.ElementNode {
		t.release(IDOf(n))
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		t.unidentify(c)
	}
}

// reidentified follows the id of n, which was before, once its
// attributes have changed.
func (t *Tree) reidentified(n *html.Node, before string) {
	after := IDOf(n)
	if t.ids == nil || after == before || !t.Connected(n) {
		return
	}
	t.release(before)
	t.hold(n, after)
}

// hold counts n among the elements of that id: the first of them when it
// is alone.
func (t *Tree) hold(n *html.Node, id string) {
	if id == "" {
		return
	}
	held := t.ids[id]
	held.count++
	held.first = nil
	if held.count == 1 {
		held.first = n
	}
	t.ids[id] = held
}

// release takes one element off those of that id.
func (t *Tree) release(id string) {
	if id == "" {
		return
	}
	held := t.ids[id]
	held.count--
	held.first = nil
	if held.count <= 0 {
		delete(t.ids, id)
		return
	}
	t.ids[id] = held
}
