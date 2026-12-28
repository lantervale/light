package web

import "github.com/lantervale/light/internal/webdom"

// GiveContent has the tree keep a content for the template element n, empty:
// one a script copied has its own.
func (t *Tree) GiveContent(n *webdom.Node) {
	t.contents[n] = webdom.NewOfKind(webdom.KindDocument, "", "")
}

// Templates are the templates of the page and of its scripts, by what they hold.
func (t *Tree) Templates() map[*webdom.Node]*webdom.Node {
	templates := make(map[*webdom.Node]*webdom.Node, len(t.contents))
	for template, content := range t.contents {
		templates[content] = template
	}

	return templates
}
