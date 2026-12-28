package web

import "github.com/lantervale/light/internal/webdom"

// GiveContent has the tree keep a content for the template element n, empty:
// one a script copied has its own.
func (t *Tree) GiveContent(n *webdom.Node) {
	t.hold(n, webdom.NewOfKind(webdom.KindDocument, "", ""))
}

func (t *Tree) hold(template, content *webdom.Node) {
	t.contents[template] = content
	t.templates[content] = template
}

// TemplateOf is the template that holds content, nil for a node that is no
// template's content.
func (t *Tree) TemplateOf(content *webdom.Node) *webdom.Node { return t.templates[content] }
