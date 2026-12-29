package web

import (
	"slices"
	"strings"

	"golang.org/x/net/html/atom"

	"github.com/lantervale/light/internal/webdom"
)

// svgNamespace is what the page's scripts call the namespace of an svg element
// and of what is in it (Tree.Element).
const svgNamespace = "svg"

// pictured reports whether n is an svg element of the page itself, which
// ui shows as one picture: not one inside another.
func pictured(n *webdom.Node) bool {
	if webdom.AtomOf(n) != atom.Svg || !inSVG(n) {
		return false
	}
	parent := webdom.Parent(n)

	return parent == nil || !inSVG(parent)
}

// inSVG reports whether n is an element of SVG.
func inSVG(n *webdom.Node) bool { return webdom.NamespaceOf(n) == webdom.NamespaceSVG }

// drawing is what an svg element holds, as SVG.
func drawing(n *webdom.Node) string {
	var b strings.Builder
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		_ = webdom.Render(&b, c)
	}
	return b.String()
}

// redraw has the svg element n is in, when it is in one, drawn again
// at the next Redraw, with those that borrow from it.
func (t *Tree) redraw(n *webdom.Node) {
	for ; n != nil && inSVG(n); n = webdom.Parent(n) {
		if !pictured(n) {
			continue
		}
		if t.shown[n] != nil {
			t.stale = append(t.stale, n)
		}
		if len(t.borrowers) > 0 && !slices.Contains(t.edited, n) {
			t.edited = append(t.edited, n)
		}
		return
	}
}

// Redraw gives ui what the svg elements changed since the last one hold
// now: once a frame, however many changes a script made.
func (t *Tree) Redraw() {
	for _, n := range append(t.stale, t.outdated()...) {
		if u := t.shown[n]; u != nil {
			borrows := borrowed(n, t.ByID)
			t.borrow(n, borrows)
			u.SetMarkup(svgMarkup(n, borrows))
		}
	}
	t.stale, t.edited, t.redrawn = t.stale[:0], t.edited[:0], t.changes
}
