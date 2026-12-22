package web

import (
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// based is the page's base element, nil for none, once it is known.
type based struct {
	known   bool
	element *html.Node
}

// ByName is the first element of the page the document answers for that
// name, as document.name reads it, nil for none. Like ByID, it reads
// the page at the first question and follows its changes from then on.
func (t *Tree) ByName(name string) *html.Node {
	if name == "" {
		return nil
	}
	if t.names == nil {
		t.names = index{}
		eachElement(t.root, func(n *html.Node) {
			own, other := knownAs(n)
			t.names.hold(n, own)
			t.names.hold(n, other)
		})
	}
	return t.names.first(t.root, name, func(n *html.Node) bool {
		own, other := knownAs(n)
		return own == name || other == name
	})
}

// Base is the page's base element: the first that has an href, nil for
// none. It is looked for again once a base entered the page, left it or
// changed.
func (t *Tree) Base() *html.Node {
	if !t.base.known {
		element := firstUnder(t.root, isBaseWithHref)
		t.base = based{known: true, element: element}
	}
	return t.base.element
}

// settleBase has the page's references read from its base element once
// a change of the page is done.
func (t *Tree) settleBase() {
	if !t.base.known {
		t.b.references.follow(t.Base(), t.b.base)
	}
}

func isBase(n *html.Node) bool { return n.DataAtom == atom.Base && n.Namespace == "" }

// namedInDocument reports whether the document answers n by its name.
func namedInDocument(n *html.Node) bool {
	if n.Namespace != "" {
		return false
	}
	is := n.DataAtom
	return is == atom.Form || is == atom.Img || is == atom.Embed || is == atom.Object || is == atom.Iframe
}

// knownAs are the names the document answers n for, "" for each it has
// not: its name, for a form, a picture, an embed, an object or a frame,
// and its id, for an object, and for a picture that has a name as well.
func knownAs(n *html.Node) (string, string) {
	if !namedInDocument(n) {
		return "", ""
	}

	name, _ := plainAttr(n, "name")
	byID := n.DataAtom == atom.Object || n.DataAtom == atom.Img && name != ""
	if !byID {
		return name, ""
	}
	id := IDOf(n)
	if id == name {
		return name, ""
	}
	return name, id
}

// plainAttr is n's attribute of that name in no namespace, and whether
// it has one.
func plainAttr(n *html.Node, name string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == name && a.Namespace == "" {
			return a.Val, true
		}
	}
	return "", false
}

// keys are what an element is found by, as far as the tree keeps it.
type keys struct {
	id, name, other string
}

func (t *Tree) keysOf(n *html.Node) keys {
	var found keys
	if t.ids != nil {
		found.id = IDOf(n)
	}
	if t.names != nil {
		found.name, found.other = knownAs(n)
	}
	return found
}

// follows reports whether the tree keeps anything its elements are
// found by.
func (t *Tree) follows() bool { return t.ids != nil || t.names != nil || t.base.known }

// entered adds what n and the elements under it, which entered the
// page, are found by.
func (t *Tree) entered(n *html.Node) {
	if t.follows() {
		eachElement(n, func(n *html.Node) { t.answer(n, t.keysOf(n)) })
	}
}

// left takes away what n and the elements under it, which leave the
// page, are found by.
func (t *Tree) left(n *html.Node) {
	if t.follows() {
		eachElement(n, func(n *html.Node) { t.unanswer(n, t.keysOf(n)) })
	}
}

// renamed follows what n is found by, which was before, once its
// attributes have changed.
func (t *Tree) renamed(n *html.Node, before keys) {
	if isBase(n) {
		t.base = based{}
	}
	defer t.settleBase()
	after := t.keysOf(n)
	if after == before || !t.Connected(n) {
		return
	}
	t.unanswer(n, before)
	t.answer(n, after)
}

func (t *Tree) answer(n *html.Node, found keys) {
	if isBase(n) {
		t.base = based{}
	}
	t.ids.hold(n, found.id)
	t.names.hold(n, found.name)
	t.names.hold(n, found.other)
}

func (t *Tree) unanswer(n *html.Node, found keys) {
	if isBase(n) {
		t.base = based{}
	}
	t.ids.release(found.id)
	t.names.release(found.name)
	t.names.release(found.other)
}
