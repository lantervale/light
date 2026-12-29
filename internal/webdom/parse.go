package webdom

import (
	"io"
	"strings"

	"golang.org/x/net/html"
)

// Parse is the document HTML's parser makes of markup, as it reads a page whose
// scripts run or not: what a noscript holds is a text when they do, and
// elements when they do not.
func Parse(markup string, scripts bool) (*Node, error) {
	return html.ParseWithOptions(strings.NewReader(markup), html.ParseOptionEnableScripting(scripts))
}

// ParseFragment is what HTML's parser makes of markup read as the children of an
// element of HTML of the tag within, whose document's scripts run or not.
func ParseFragment(markup, within string, scripts bool) ([]*Node, error) {
	context := NewElementNS(NamespaceHTML, within)

	return html.ParseFragmentWithOptions(strings.NewReader(markup), context, html.ParseOptionEnableScripting(scripts))
}

// Render writes n and what it holds as HTML's own rules have it: what an svg
// element is drawn from.
func Render(out io.Writer, n *Node) error { return html.Render(out, n) }
