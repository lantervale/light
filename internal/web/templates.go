package web

import "github.com/lantervale/light/internal/webdom"

// GiveContent has the tree keep a content for the template element n, empty:
// one a script copied has its own.
func (t *Tree) GiveContent(n *webdom.Node) {
	t.contents[n] = webdom.NewOfKind(webdom.KindDocument, "", "")
}
