package web

import "github.com/lantervale/light/internal/webdom"

// holders are the elements of the page that answer to one name: how
// many, and the first in the tree, nil when it is to be found again.
type holders struct {
	count int
	first *webdom.Node
}

// index is the elements of the page by a name they answer to.
type index map[string]holders

// hold counts n among the elements of that name: the first of them when
// it is alone.
func (x index) hold(n *webdom.Node, name string) {
	if name == "" {
		return
	}
	held := x[name]
	held.count++
	held.first = nil
	if held.count == 1 {
		held.first = n
	}
	x[name] = held
}

// release takes one element off those of that name.
func (x index) release(name string) {
	if name == "" {
		return
	}
	held := x[name]
	held.count--
	held.first = nil
	if held.count <= 0 {
		delete(x, name)
		return
	}
	x[name] = held
}

// first is the first element of the page of that name, nil for none:
// the first under root that answers to it, looked for when it is not
// known.
func (x index) first(root *webdom.Node, name string, answers func(*webdom.Node) bool) *webdom.Node {
	held, is := x[name]
	if !is {
		return nil
	}
	if held.first == nil {
		held.first = firstUnder(root, answers)
		x[name] = held
	}
	return held.first
}

// firstUnder is n or the first element under it that answers, nil for
// none.
func firstUnder(n *webdom.Node, answers func(*webdom.Node) bool) *webdom.Node {
	if webdom.KindOf(n) == webdom.KindElement && answers(n) {
		return n
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if found := firstUnder(c, answers); found != nil {
			return found
		}
	}
	return nil
}

// eachElement calls each with n, when it is an element, and with those
// under it, in the order of the tree.
func eachElement(n *webdom.Node, each func(*webdom.Node)) {
	if webdom.KindOf(n) == webdom.KindElement {
		each(n)
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		eachElement(c, each)
	}
}

// IDOf is n's id, "" for none.
func IDOf(n *webdom.Node) string {
	return attr(n, "id")
}

// ByID is the first element of the page of that id, nil for none. The
// first question reads the page's ids, and each change of the page keeps
// them from then on: a page that never asks pays nothing for them.
func (t *Tree) ByID(id string) *webdom.Node {
	if id == "" {
		return nil
	}
	if t.ids == nil {
		t.ids = index{}
		eachElement(t.root, func(n *webdom.Node) { t.ids.hold(n, IDOf(n)) })
	}
	return t.ids.first(t.root, id, func(n *webdom.Node) bool { return IDOf(n) == id })
}
