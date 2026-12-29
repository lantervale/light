package webdom

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// The namespaces of attributes, and what HTML's parser calls them.
const (
	xmlAddress   = "http://www.w3.org/XML/1998/namespace"
	xmlnsAddress = "http://www.w3.org/2000/xmlns/"
	xlinkAddress = "http://www.w3.org/1999/xlink"

	xmlPrefix   = "xml"
	xmlnsPrefix = "xmlns"
	xlinkPrefix = "xlink"
)

// turned is what the parser made, as nodes of ember's: n and all it holds, out
// of any other node. What a template holds is its content, and no child of it.
func turned(n *html.Node) *Node { return (&turning{most: -1}).node(n) }

// turning is a parse as it is turned, up to most elements that may be drawn, -1 for
// all. What comes after them in the page is left out, whatever holds it.
type turning struct {
	most, met int
	// last is the last element taken before one was left out, nil while none is.
	last, latest *Node
}

func (t *turning) node(n *html.Node) *Node {
	made := turnedAlone(n)
	if countsAsDrawn(n) {
		t.met++
		t.latest = made
	}

	into := made
	if content := ContentOf(made); content != nil {
		into = content
	}
	for c := n.FirstChild; c != nil && t.last == nil; c = c.NextSibling {
		if t.met == t.most && countsAsDrawn(c) {
			t.last = t.latest
			break
		}
		into.Append(t.node(c))
	}

	return made
}

// countsAsDrawn reports whether n is an element of the kind a page is measured by: none of
// those round it, and none that is never drawn.
func countsAsDrawn(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	switch n.DataAtom { //nolint:exhaustive // all others count
	case atom.Html, atom.Head, atom.Body, atom.Base, atom.Link, atom.Meta, atom.Script, atom.Style, atom.Template,
		atom.Title:
		return false
	}

	return true
}

// turnedAlone is n without what it holds. Of an attribute written twice the first
// counts, as a browser reads it: the parser keeps both.
func turnedAlone(n *html.Node) *Node {
	made := newTurned(n)

	for _, a := range n.Attr {
		namespace, name, local := attributeOf(a)
		if _, twice := AttrNS(made, namespace, local); !twice {
			SetAttrNS(made, namespace, name, a.Val)
		}
	}

	return made
}

func newTurned(n *html.Node) *Node {
	switch n.Type { //nolint:exhaustive // the parser makes no other
	case html.TextNode:
		return NewOfKind(KindText, "", n.Data)
	case html.CommentNode:
		return NewOfKind(KindComment, "", n.Data)
	case html.DoctypeNode:
		return NewOfKind(KindDoctype, n.Data, "")
	case html.DocumentNode:
		return NewOfKind(KindDocument, "", "")
	}

	return NewElementNS(namespaceOf(n), n.Data)
}

// namespaceOf is the address of the namespace the parser gives n by its short name.
func namespaceOf(n *html.Node) string {
	switch n.Namespace {
	case "svg":
		return NamespaceSVG
	case "math":
		return NamespaceMathML
	}

	return NamespaceHTML
}

// attributeOf is the address of the namespace of an attribute, its name as it
// was written, and its local name: the parser splits those of XML, XLink and
// the declarations of namespaces at their colon.
func attributeOf(a html.Attribute) (string, string, string) {
	switch a.Namespace {
	case xmlPrefix:
		return xmlAddress, qualified(xmlPrefix, a.Key), a.Key
	case xmlnsPrefix:
		return xmlnsAddress, qualified(xmlnsPrefix, a.Key), a.Key
	case xlinkPrefix:
		return xlinkAddress, qualified(xlinkPrefix, a.Key), a.Key
	}

	return "", a.Key, a.Key
}

func qualified(prefix, local string) string { return strings.Join([]string{prefix, local}, ":") }
