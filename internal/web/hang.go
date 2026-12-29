package web

import (
	"strings"

	"golang.org/x/net/html/atom"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// What light hangs on an element of a page: the following of a link, the sending
// of a form, the document of an iframe. It is hung once, as the element comes to a
// page, and asks for the page's builder as it is used: an element moves between the
// documents of a tab.

// builderOf is the builder of the page n was last hung for.
func builderOf(n *webdom.Node) *builder {
	b, _ := webdom.PageOf(n).(*builder)

	return b
}

// hangAll hangs on n and on what it holds what light has to.
func (b *builder) hangAll(n *webdom.Node) {
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		b.hangAll(c)
	}
	if webdom.KindOf(n) != webdom.KindElement {
		return
	}

	if b.tree == nil {
		dropHandlers(n)
	}
	for a := range webdom.AttributesOf(n) {
		b.heed(n, a.Name, a.Value)
	}
	b.hang(n)
	b.hold(n)
}

func (b *builder) hang(n *webdom.Node) {
	if b.xml {
		n.SetExactNames(true)
	}
	if webdom.NamespaceOf(n) != webdom.NamespaceHTML {
		return
	}

	was := builderOf(n)
	if was == b {
		return
	}
	name := webdom.TagName(n)
	switch name {
	case "a", tagButton, tagForm, tagInput, tagSelect, tagTextarea, webdom.Iframe:
		webdom.SetPage(n, b)
	default:
		return
	}

	if name == webdom.Iframe {
		b.frames.add(n)
	}
	if was == nil {
		b.hangAnew(n, name)
	}
}

// takeOver has n, which comes from another page and is in none yet, ask this one from now
// on. An iframe is counted among a page's when it is put in it.
func (b *builder) takeOver(n *webdom.Node) {
	switch {
	case builderOf(n) == nil:
	case webdom.IsHTML(n, webdom.Iframe):
		webdom.SetPage(n, nil)
	default:
		webdom.SetPage(n, b)
	}
}

// hangAnew is hang for an element that has nothing of light's yet.
func (b *builder) hangAnew(n *webdom.Node, name string) {
	switch name {
	case tagInput, tagButton:
		submits(n)
	case tagForm:
		sent(n)
	case webdom.Iframe:
		ui.Guarded().Apply(n)
	}

	switch name {
	case "a":
		if b.tree == nil {
			b.link(n)
			return
		}
		live(n)
	case tagInput, tagTextarea, tagSelect:
		if b.tree != nil {
			heard(n)
		}
	}
}

// heed notes what an attribute of n says of the page: that it has a handler of a
// script's, or a link that holds code.
func (b *builder) heed(n *webdom.Node, name, value string) {
	switch {
	case b.tree == nil:
	case strings.HasPrefix(name, "on"):
		if b.tree.handlers == nil {
			b.tree.handlers = map[string]bool{}
		}
		b.tree.handlers[name] = true
	case name == hrefAttr && webdom.AtomOf(n) == atom.A:
		if _, holds := CodeIn(value); holds {
			b.tree.linksCode = true
		}
	}
}

// dropHandlers takes a script's handlers off an element of a page whose scripts do
// not run.
func dropHandlers(n *webdom.Node) {
	var handlers []string
	for a := range webdom.AttributesOf(n) {
		if a.Namespace == "" && strings.HasPrefix(a.Name, "on") {
			handlers = append(handlers, a.Name)
		}
	}
	for _, name := range handlers {
		webdom.RemoveAttr(n, name)
	}
}
