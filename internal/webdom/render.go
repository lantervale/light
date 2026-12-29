package webdom

import (
	"io"
	"strings"
)

// Render writes n and what it holds as HTML's own rules have it: what an svg
// element is drawn from.
func Render(out io.Writer, n *Node) error {
	var b strings.Builder
	render(&b, n)
	_, err := io.WriteString(out, b.String())

	return err
}

//nolint:gochecknoglobals // how HTML escapes a text and the value of an attribute
var (
	escapedText  = strings.NewReplacer("&", "&amp;", "\u00a0", "&nbsp;", "<", "&lt;", ">", "&gt;")
	escapedValue = strings.NewReplacer("&", "&amp;", "\u00a0", "&nbsp;", `"`, "&quot;")
)

func render(b *strings.Builder, n *Node) {
	switch KindOf(n) { //nolint:exhaustive // the others are not written
	case KindText, KindCDATA:
		b.WriteString(escapedText.Replace(Text(n)))
	case KindComment:
		b.WriteString("<!--" + Text(n) + "-->")
	case KindDocument:
		renderChildren(b, n)
	case KindElement:
		renderElement(b, n)
	}
}

func renderElement(b *strings.Builder, n *Node) {
	name := TagName(n)
	b.WriteString("<" + name)
	for a := range AttributesOf(n) {
		b.WriteString(" " + a.Name + `="` + escapedValue.Replace(a.Value) + `"`)
	}
	b.WriteString(">")

	renderChildren(b, n)
	b.WriteString("</" + name + ">")
}

func renderChildren(b *strings.Builder, n *Node) {
	for c := FirstChild(n); c != nil; c = NextSibling(c) {
		render(b, c)
	}
}
