package web

import "github.com/lantervale/light/internal/webdom"

// GiveContent has the tree know what the template element n holds as its content
// (TemplateOf).
func (t *Tree) GiveContent(n *webdom.Node) { t.templates[webdom.ContentOf(n)] = n }

// TemplateOf is the template that holds content, nil for a node that is no
// template's content.
func (t *Tree) TemplateOf(content *webdom.Node) *webdom.Node { return t.templates[content] }
