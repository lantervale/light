package web

import (
	"strings"

	"github.com/lantervale/light/internal/webdom"
)

// XML reports whether the page was read by XML's rules: what its
// scripts set as markup is too.
func (t *Tree) XML() bool { return t.xml }

// Quirks reports whether the page is in quirks mode.
func (t *Tree) Quirks() bool { return t.b.quirks }

// Parsed is markup read as a whole HTML document of its own, for a
// script: no script of it runs, so what its noscript elements hold is
// read as elements.
func (t *Tree) Parsed(markup string) *webdom.Node {
	root, err := webdom.Parse(cut(markup), false)
	if err != nil {
		return webdom.NewOfKind(webdom.KindDocument, "", "")
	}
	order, _ := writtenIn(cut(markup))
	order.restore(root)
	t.apart(root)
	return root
}

// XMLScopeOf is what markup set as what n holds is read within: n's
// namespace, the prefixes declared from it up, and HTML's entities
// when its document has a doctype that gives them.
func XMLScopeOf(n *webdom.Node) XMLScope {
	scope := XMLScope{Prefixes: map[string]string{}}
	if webdom.KindOf(n) == webdom.KindElement {
		scope.Default = webdom.NamespaceOf(n)
	}
	top := n
	for at := n; at != nil; at = webdom.Parent(at) {
		top = at
		for a := range webdom.AttributesOf(at) {
			if a.Namespace != xmlnsAddress || a.Prefix != xmlnsPrefix {
				continue
			}
			if _, declared := scope.Prefixes[a.Local()]; !declared {
				scope.Prefixes[a.Local()] = a.Value
			}
		}
	}
	for c := webdom.FirstChild(top); c != nil; c = webdom.NextSibling(c) {
		if webdom.KindOf(c) == webdom.KindDoctype && givesEntities(attr(c, doctypePublic)) {
			scope.Entities = true
		}
	}
	return scope
}

// givesEntities reports whether a doctype of that public identifier
// gives a document the names of HTML's entities, as browsers have it.
func givesEntities(public string) bool {
	return strings.HasPrefix(public, "-//W3C//DTD XHTML ") || strings.HasPrefix(public, "-//W3C//DTD MathML ") ||
		strings.HasPrefix(public, "-//WAPFORUM//DTD XHTML Mobile ")
}

// Unshow lets go of what ui has of n and leaves the rest of it as it
// is: a node that left the page for a document a script made, which
// shows nothing.
func (t *Tree) Unshow(n *webdom.Node) {
	if u := t.shown[n]; u != nil {
		delete(t.of, u)
		delete(t.shown, n)
	}
}
