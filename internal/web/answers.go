package web

import (
	"github.com/lantervale/light/internal/webdom"
)

// based is the page's base element, nil for none, once it is known.
type based struct {
	known   bool
	element *webdom.Node
}

// ByName is the first element of the page the document answers for that
// name, as document.name reads it, nil for none. Like ByID, it reads
// the page at the first question and follows its changes from then on.
func (t *Tree) ByName(name string) *webdom.Node {
	if name == "" {
		return nil
	}
	if t.names == nil {
		t.names = index{}
		eachElement(t.root, func(n *webdom.Node) {
			own, other := knownAs(n)
			t.names.hold(n, own)
			t.names.hold(n, other)
		})
	}
	return t.names.first(t.root, name, func(n *webdom.Node) bool {
		own, other := knownAs(n)
		return own == name || other == name
	})
}

// HasFrame reports whether an iframe of the page has that name. Like
// ByID, it reads the page at the first question and follows its changes
// from then on.
func (t *Tree) HasFrame(name string) bool {
	if t.frames == nil {
		t.frames = index{}
		eachElement(t.root, func(n *webdom.Node) { t.frames.hold(n, frameName(n)) })
	}
	_, has := t.frames[name]
	return has
}

// frameName is the name of an iframe, "" for none and for any other
// element.
func frameName(n *webdom.Node) string {
	if !webdom.IsHTML(n, webdom.Iframe) {
		return ""
	}
	name, _ := plainAttr(n, "name")
	return name
}

// Base is the page's base element: the first that has an href, nil for
// none. It is looked for again once a base entered the page, left it or
// changed.
func (t *Tree) Base() *webdom.Node {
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

// htmlName is the name of an element of HTML, "" for any other node.
func htmlName(n *webdom.Node) string {
	if !inHTML(n) {
		return ""
	}

	return webdom.TagName(n)
}

// isAlsoSVG reports whether n is the element of that name of HTML, or of SVG.
func isAlsoSVG(n *webdom.Node, name string) bool {
	return webdom.IsHTML(n, name) || webdom.IsSVG(n, name)
}

func isBase(n *webdom.Node) bool { return webdom.IsHTML(n, webdom.Base) }

// namedInDocument reports whether the document answers n by its name.
func namedInDocument(n *webdom.Node) bool {
	switch htmlName(n) {
	case webdom.Form, webdom.Img, webdom.Embed, webdom.Object, webdom.Iframe:
		return true
	}

	return false
}

// knownAs are the names the document answers n for, "" for each it has
// not: its name, for a form, a picture, an embed, an object or a frame,
// and its id, for an object, and for a picture that has a name as well.
func knownAs(n *webdom.Node) (string, string) {
	if !namedInDocument(n) {
		return "", ""
	}

	name, _ := plainAttr(n, "name")
	byID := webdom.IsHTML(n, webdom.Object) || webdom.IsHTML(n, webdom.Img) && name != ""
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
func plainAttr(n *webdom.Node, name string) (string, bool) {
	for a := range webdom.AttributesOf(n) {
		if a.Namespace == "" && a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

// keys are what an element is found by, as far as the tree keeps it.
type keys struct {
	id, name, other, frame string
}

func (t *Tree) keysOf(n *webdom.Node) keys {
	var found keys
	if t.ids != nil {
		found.id = IDOf(n)
	}
	if t.names != nil {
		found.name, found.other = knownAs(n)
	}
	if t.frames != nil {
		found.frame = frameName(n)
	}
	return found
}

// follows reports whether the tree keeps anything its elements are
// found by.
func (t *Tree) follows() bool {
	return t.ids != nil || t.names != nil || t.frames != nil || t.base.known
}

// entered adds what n and the elements under it, which entered the
// page, are found by.
func (t *Tree) entered(n *webdom.Node) {
	if t.follows() {
		eachElement(n, func(n *webdom.Node) { t.answer(n, t.keysOf(n)) })
	}
}

// left takes away what n and the elements under it, which leave the
// page, are found by.
func (t *Tree) left(n *webdom.Node) {
	if t.follows() {
		eachElement(n, func(n *webdom.Node) { t.unanswer(n, t.keysOf(n)) })
	}
}

// renamed follows what n is found by, which was before, once its
// attributes have changed.
func (t *Tree) renamed(n *webdom.Node, before keys) {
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

func (t *Tree) answer(n *webdom.Node, found keys) {
	if isBase(n) {
		t.base = based{}
	}
	t.ids.hold(n, found.id)
	t.names.hold(n, found.name)
	t.names.hold(n, found.other)
	t.frames.hold(n, found.frame)
}

func (t *Tree) unanswer(n *webdom.Node, found keys) {
	if isBase(n) {
		t.base = based{}
	}
	t.ids.release(found.id)
	t.names.release(found.name)
	t.names.release(found.other)
	t.frames.release(found.frame)
}
