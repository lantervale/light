package webdom

import "github.com/lantervale/ember/dom"

// Turned is what the parser made, as a tree of ember's: n and all it holds, out
// of any other node. What a template holds is its content, and no child of it.
//
// Of an attribute written twice the first counts, as a browser reads it: the
// parser keeps both.
func Turned(n *Node) *dom.Node {
	turned := turnedAlone(n)

	into := turned
	if content := dom.ContentOf(turned); content != nil {
		into = content
	}
	for c := FirstChild(n); c != nil; c = NextSibling(c) {
		into.Append(Turned(c))
	}

	return turned
}

// turnedAlone is n without what it holds.
func turnedAlone(n *Node) *dom.Node {
	turned := newTurned(n)

	for a := range AttributesOf(n) {
		if _, twice := dom.AttrNS(turned, a.Namespace, a.Local()); !twice {
			dom.SetAttrNS(turned, a.Namespace, a.Name, a.Value)
		}
	}

	return turned
}

func newTurned(n *Node) *dom.Node {
	kind := KindOf(n)
	if kind == KindElement {
		return dom.NewElementNS(NamespaceOf(n), TagName(n))
	}

	return dom.NewOfKind(turnedKinds[kind], TagName(n), Text(n))
}

// turnedKinds are ember's kinds of node, by the door's.
//
//nolint:gochecknoglobals // a constant table
var turnedKinds = map[Kind]dom.Kind{
	KindText:        dom.KindText,
	KindComment:     dom.KindComment,
	KindDoctype:     dom.KindDoctype,
	KindDocument:    dom.KindDocument,
	KindInstruction: dom.KindInstruction,
	KindCDATA:       dom.KindCDATA,
}
