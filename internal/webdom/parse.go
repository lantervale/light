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

// ParseFragment is what HTML's parser makes of markup read as the children of an
// element of HTML of the tag within, whose document's scripts run or not.
func ParseFragment(markup, within string, scripts bool) ([]*Node, error) {
	context := &html.Node{Type: html.ElementNode, Data: within, DataAtom: atom.Lookup([]byte(within))}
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
