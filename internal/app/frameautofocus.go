package app

import (
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
)

// offerFocus gives the focus to the first field with autofocus in a frame of the page's own
// origin, as ember does for the page itself: once, and not where something has the focus by then,
// the page was opened at a place in it, or it was pressed. It waits while light's own window has
// the keyboard, as the address field does while it is typed in.
func (s *Screen) offerFocus(set *framed) {
	if set == nil || set.top == nil {
		return
	}
	top := set.top.Doc
	if set.focusOffered || top == nil || !s.doc.Focused(s.host) {
		return
	}
	if top.FocusedElement() != nil || top.Target() != nil {
		set.focusOffered = true
		return
	}

	for _, f := range set.all {
		if f.offered || !f.ready() {
			continue
		}
		f.offered = true
		if f.ofItsPage() && f.focusAsked() {
			set.focusOffered = true
			s.giveKeys(set, f.run)
			return
		}
	}
}

// ready reports whether f shows a document that is laid out in a page.
func (f *frame) ready() bool {
	if f.gone || f.page == nil || f.page.Doc == nil || !f.placed() || f.unseen() {
		return false
	}
	_, laid := f.page.Doc.BoxOf(f.page.Doc.HTML())

	return laid
}

// ofItsPage reports whether f's document, and each it is in, is of the origin of the tab's page.
func (f *frame) ofItsPage() bool {
	origin := f.set.originIn(nil)
	for at := f; at != nil; at = at.parent {
		if at.origin == opaqueOrigin || at.origin != origin {
			return false
		}
	}

	return true
}

// focusAsked gives the focus to the first element of f's document with autofocus that takes it,
// and to the frames it is in, and reports whether there is one.
func (f *frame) focusAsked() bool {
	asking := asksForFocus(f.page)
	if asking == nil {
		return false
	}

	for at := f; at != nil; at = at.parent {
		at.in.Doc.Focus(at.node)
	}
	f.page.Doc.Focus(asking)

	return true
}

// asksForFocus is the first element of a page with autofocus that takes the focus and shows, nil
// for none.
func asksForFocus(page *web.Page) *ui.Node {
	for n := range page.Doc.HTML().Descendants() {
		if n.IsText() {
			continue
		}
		if _, asks := n.Attr("autofocus"); !asks || !web.TakesFocus(n) {
			continue
		}
		if isShown(page.Doc, n) {
			return n
		}
	}

	return nil
}

// isShown reports whether n has a box, and one that visibility leaves in sight.
func isShown(doc *ui.Document, n *ui.Node) bool {
	if _, laid := doc.BoxOf(n); !laid {
		return false
	}
	visibility, _ := css.ComputedValue(doc, n, "visibility")

	return visibility == "visible"
}

// giveKeys has the scripts of one document of the page hear the keys, and no others: none for nil.
func (s *Screen) giveKeys(set *framed, live *running) {
	for _, other := range s.scripted(set) {
		other.keyboard = false
	}
	if live != nil {
		live.keyboard = true
	}
}
