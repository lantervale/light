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
// attribute's, auto read from its text where that has a strong character,
// a telephone field's ltr, or its parent's; ltr at the root.
func directionality(n *html.Node, m matcher) string {
	for at := n; at != nil; at = at.Parent {
		if at.Type != html.ElementNode {
			continue
		}
		dir := strings.ToLower(attrOf(at, "dir"))
		auto := dir == "auto" || at.DataAtom == atom.Bdi && dir != leftToRight && dir != rightToLeft
		switch {
		case dir == leftToRight || dir == rightToLeft:
			return dir
		case auto:
			if found := autoDirection(at, m); found != "" {
				return found
			}
		case at.DataAtom == atom.Input && strings.EqualFold(attrOf(at, "type"), "tel"):
			return leftToRight
		}
	}
	return leftToRight
}

// autoDirection is the direction of an element with dir=auto: that of
// the first strong character of its value, for a field that holds text,
// or of its text, the text of a child with its own dir or of a bdi left
// out; "" when there is none, the parent's then, and for a control whose
// value is no text (a checkbox, a date).
func autoDirection(n *html.Node, m matcher) string {
	var text string
	switch {
	case n.DataAtom == atom.Input && !textualInput(n):
		return ""
	case n.DataAtom == atom.Input || n.DataAtom == atom.Textarea:
		text = attrOf(n, "value")
		if m.value != nil {
			text = m.value(n)
		}
	default:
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
	return ""
}

// textualInput reports whether an input's value is text its direction is
// read from: the text kinds, and the buttons and hidden fields, whose
// value is a string; not a checkbox's, a radio's, a date's or a number's.
func textualInput(n *html.Node) bool {
	switch strings.ToLower(attrOf(n, "type")) {
	case "", "text", searchType, "tel", "url", "email", passwordType, submit, reset, button, hiddenType:
		return true
	}
	return false
}

// The input types named more than once here.
const (
	searchType   = "search"
	passwordType = "password"
	hiddenType   = "hidden"
)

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
