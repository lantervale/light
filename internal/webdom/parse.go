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
	root, err := html.ParseWithOptions(strings.NewReader(markup), html.ParseOptionEnableScripting(scripts))
	if err != nil {
		return nil, err
	}

	return turned(root), nil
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
