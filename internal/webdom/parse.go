package webdom

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Parse is the document HTML's parser makes of markup, as it reads a page whose
// scripts run or not: what a noscript holds is a text when they do, and
// elements when they do not.
func Parse(markup string, scripts bool) (*Node, error) {
	root, _, err := ParseUpTo(markup, scripts, -1)

	return root, err
}

// ParseUpTo is Parse up to so many elements that may be drawn: a page without end
// stops there. The second node is the last of them where more were left out, nil for a
// page that is whole.
func ParseUpTo(markup string, scripts bool, most int) (*Node, *Node, error) {
	root, err := html.ParseWithOptions(strings.NewReader(markup), html.ParseOptionEnableScripting(scripts))
	if err != nil {
		return nil, nil, err
	}

	t := turning{most: most}
	made := t.node(root)

	return made, t.last, nil
}

// Within is an element that markup is read as the children of: its name, and its namespace by its
// address, "" for HTML's too.
type Within struct{ Name, Namespace string }

// WithinOf is n, for markup read as its children.
func WithinOf(n *Node) Within {
	return Within{Name: TagName(n), Namespace: NamespaceOf(n)}
}

// parsersName is the name of what holds the markup, for HTML's parser. A head stands for a body, by
// HTML's rule for a fragment: the parser would leave out what does not belong in a head.
//
// The parser goes by a name whatever its namespace, and would read what a template of SVG holds as
// what one of HTML does. An element of another namespace gives its own name only where HTML has a
// rule for it there, and the one of its namespace otherwise.
func (w Within) parsersName() string {
	namespace := parsersNamespace(w.Namespace)
	switch {
	case namespace != "" && !ruledAbroad(w.Name):
		return namespace
	case namespace == "" && w.Name == Head:
		return Body
	}

	return w.Name
}

// ruledAbroad reports whether HTML has a rule for what an element of SVG or MathML of this name
// holds: they are where markup is HTML's again.
func ruledAbroad(name string) bool {
	switch name {
	case "foreignObject", "desc", "title", "mi", "mo", "mn", "ms", "mtext", "annotation-xml":
		return true
	}

	return false
}

// parsersNamespace is the short name HTML's parser has for the namespace of an address, "" for one
// whose markup it reads as HTML's.
func parsersNamespace(address string) string {
	switch address {
	case NamespaceSVG:
		return "svg"
	case NamespaceMathML:
		return "math"
	}

	return ""
}

// ParseFragment is what HTML's parser makes of markup read as the children of an
// element, whose document's scripts run or not.
func ParseFragment(markup string, within Within, scripts bool) ([]*Node, error) {
	name := within.parsersName()
	context := &html.Node{
		Type:      html.ElementNode,
		Data:      name,
		DataAtom:  atom.Lookup([]byte(name)),
		Namespace: parsersNamespace(within.Namespace),
	}
	scripting := html.ParseOptionEnableScripting(scripts)
	made, err := html.ParseFragmentWithOptions(strings.NewReader(markup), context, scripting)
	if err != nil {
		return nil, err
	}

	nodes := make([]*Node, len(made))
	for i, n := range made {
		nodes[i] = turned(n)
	}

	return nodes, nil
}
