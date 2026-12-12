package dom

import (
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// The two directions of HTML's text.
const (
	leftToRight = "ltr"
	rightToLeft = "rtl"
)

// dir reads :dir()'s direction, ltr or rtl: an element matches when its
// directionality, as HTML works it out from the dir attributes, is that;
// another word matches nothing.
func (r *reader) dir() (func(*html.Node, matcher) bool, error) {
	r.space()
	want := strings.ToLower(r.ident())
	if want == "" {
		return nil, errSelector
	}
	return func(n *html.Node, m matcher) bool { return directionality(n, m) == want }, nil
}

// directionality is HTML's directionality of n, "ltr" or "rtl": its dir
// attribute's, auto read from its text, or its parent's; ltr at the root.
func directionality(n *html.Node, m matcher) string {
	for at := n; at != nil; at = at.Parent {
		if at.Type != html.ElementNode {
			continue
		}
		dir := strings.ToLower(attrOf(at, "dir"))
		switch {
		case dir == leftToRight || dir == rightToLeft:
			return dir
		case dir == "auto" || at.DataAtom == atom.Bdi && dir == "":
			return autoDirection(at, m)
		}
	}
	return leftToRight
}

// autoDirection is the direction of an element with dir=auto: that of
// the first strong character of its value, for a control, or of its
// text, the text of a child with its own dir or of a bdi left out; ltr
// when there is none.
func autoDirection(n *html.Node, m matcher) string {
	var text string
	if n.DataAtom == atom.Input || n.DataAtom == atom.Textarea {
		if m.value != nil {
			text = m.value(n)
		} else {
			text = attrOf(n, "value")
		}
	} else {
		text = directedText(n)
	}
	for _, c := range text {
		switch {
		case unicode.Is(unicode.Hebrew, c) || unicode.Is(unicode.Arabic, c) || unicode.Is(unicode.Syriac, c) ||
			unicode.Is(unicode.Thaana, c) || unicode.Is(unicode.Nko, c):
			return rightToLeft
		case unicode.IsLetter(c):
			return leftToRight
		}
	}
	return leftToRight
}

// directedText is the text under n that decides its auto direction: the
// text of a descendant with a dir of its own, or of a bdi, is left out.
func directedText(n *html.Node) string {
	var text strings.Builder
	var visit func(c *html.Node)
	visit = func(c *html.Node) {
		for k := c.FirstChild; k != nil; k = k.NextSibling {
			switch {
			case k.Type == html.TextNode:
				text.WriteString(k.Data)
			case k.Type != html.ElementNode:
			case k.DataAtom == atom.Bdi || attrOf(k, "dir") != "":
			default:
				visit(k)
			}
		}
	}
	visit(n)
	return text.String()
}

// attrOf is the value of n's attribute key in no namespace, "" for none.
func attrOf(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == key {
			return a.Val
		}
	}
	return ""
}
