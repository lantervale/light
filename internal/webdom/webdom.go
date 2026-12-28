// Package webdom is the one door to the nodes of a page: the rest of light
// reads and changes a node through its functions, and none of the fields the
// node has. They are named as those of ember's dom, which is to stand behind
// them (lantervale/ember#1656): a Node is the HTML parser's own until then.
package webdom

import (
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Node is a node of a page, or of a document a script made.
type Node = html.Node

// Kind is what a node is.
type Kind uint8

// The kinds of node. A fragment is a document to light, which knows its own.
const (
	KindElement Kind = iota + 1
	KindText
	KindComment
	KindDoctype
	KindDocument
	KindInstruction
	KindCDATA
)

// The addresses of the namespaces the parser knows elements of.
const (
	NamespaceHTML   = "http://www.w3.org/1999/xhtml"
	NamespaceSVG    = "http://www.w3.org/2000/svg"
	NamespaceMathML = "http://www.w3.org/1998/Math/MathML"
)

// What a node keeps in the place of a namespace: the parser's short names, ""
// for HTML, a mark for an element of none, and marks for the two kinds of node
// the parser has no type for. Another namespace is kept as its address.
const (
	shortSVG        = "svg"
	shortMathML     = "math"
	markNone        = "-"
	markCDATA       = "cdata"
	markInstruction = "pi"
)

// KindOf is what n is, 0 for a node the parser could not have made.
func KindOf(n *Node) Kind {
	switch n.Type { //nolint:exhaustive // a page has no other
	case html.ElementNode:
		return KindElement
	case html.TextNode:
		if n.Namespace == markCDATA {
			return KindCDATA
		}
		return KindText
	case html.CommentNode:
		if n.Namespace == markInstruction {
			return KindInstruction
		}
		return KindComment
	case html.DoctypeNode:
		return KindDoctype
	case html.DocumentNode:
		return KindDocument
	}

	return 0
}

// IsText reports whether n is a text, a CDATA section among them.
func IsText(n *Node) bool { return n.Type == html.TextNode }

// TagName is the local name of an element as it was written, the name of a
// doctype, the target of a processing instruction, and "" for another node.
func TagName(n *Node) string {
	switch KindOf(n) { //nolint:exhaustive // the others have no name
	case KindElement, KindDoctype:
		return n.Data
	case KindInstruction:
		if len(n.Attr) > 0 {
			return n.Attr[0].Key
		}
	}

	return ""
}

// NamespaceOf is the address of an element's namespace, "" for one of none and
// for a node that is no element.
func NamespaceOf(n *Node) string {
	if n.Type != html.ElementNode {
		return ""
	}
	switch n.Namespace {
	case "":
		return NamespaceHTML
	case shortSVG:
		return NamespaceSVG
	case shortMathML:
		return NamespaceMathML
	case markNone:
		return ""
	}

	return n.Namespace
}

// kept is what a node keeps for the namespace of that address.
func kept(namespace string) string {
	switch namespace {
	case NamespaceHTML:
		return ""
	case NamespaceSVG:
		return shortSVG
	case NamespaceMathML:
		return shortMathML
	case "":
		return markNone
	}

	return namespace
}

// AtomOf is the number HTML's parser knows an element by; 0 for one it does not
// know, and for a node that is no element. The parser gives one to a title or an
// a of SVG too, where NewElementNS knows those of HTML alone, and svg: ask for
// NamespaceOf as well where an element of HTML is meant.
func AtomOf(n *Node) atom.Atom {
	if n.Type != html.ElementNode {
		return 0
	}

	return n.DataAtom
}

// Text is what a text, a comment, a CDATA section or a processing instruction
// says itself. It is not to be asked of another node: it is "" here, and the
// text under the node in ember.
func Text(n *Node) string {
	if n.Type != html.TextNode && n.Type != html.CommentNode {
		return ""
	}

	return n.Data
}

// SetText gives a node that has a text of its own another.
func SetText(n *Node, text string) { n.Data = text }

// Parent is the node n is in, nil for none.
func Parent(n *Node) *Node { return n.Parent }

// FirstChild is the first node n holds, whatever its kind, nil for none.
func FirstChild(n *Node) *Node { return n.FirstChild }

// LastChild is the last node n holds, whatever its kind, nil for none.
func LastChild(n *Node) *Node { return n.LastChild }

// NextSibling is the node after n, whatever its kind, nil for none.
func NextSibling(n *Node) *Node { return n.NextSibling }

// PreviousSibling is the node before n, whatever its kind, nil for none.
func PreviousSibling(n *Node) *Node { return n.PrevSibling }

// NewElementNS is a new element of the namespace of that address, "" for none,
// its name kept as it is given.
func NewElementNS(namespace, name string) *Node {
	n := &Node{Type: html.ElementNode, Data: name, Namespace: kept(namespace)}
	if namespace == NamespaceHTML || namespace == NamespaceSVG && name == shortSVG {
		n.DataAtom = atom.Lookup([]byte(name))
	}

	return n
}

// NewParsedElement is NewElementNS as HTML's parser makes an element: known by
// its atom in SVG and in MathML too (AtomOf).
func NewParsedElement(namespace, name string) *Node {
	n := NewElementNS(namespace, name)
	if namespace == NamespaceSVG || namespace == NamespaceMathML {
		n.DataAtom = atom.Lookup([]byte(name))
	}

	return n
}

// NewOfKind is a new node of a kind other than an element's: name is a
// doctype's or a processing instruction's, text what the node says.
func NewOfKind(kind Kind, name, text string) *Node {
	switch kind { //nolint:exhaustive // an element has a namespace: NewElementNS
	case KindText:
		return &Node{Type: html.TextNode, Data: text}
	case KindCDATA:
		return &Node{Type: html.TextNode, Namespace: markCDATA, Data: text}
	case KindComment:
		return &Node{Type: html.CommentNode, Data: text}
	case KindInstruction:
		return &Node{
			Type:      html.CommentNode,
			Namespace: markInstruction,
			Data:      text,
			Attr:      []html.Attribute{{Key: name}},
		}
	case KindDoctype:
		return &Node{Type: html.DoctypeNode, Data: name}
	case KindDocument:
		return &Node{Type: html.DocumentNode}
	}

	panic("webdom: NewOfKind makes no element: NewElementNS does")
}

// Append puts child last in parent, out of where it was: exactly there, with
// no element of a table added.
func Append(parent, child *Node) { InsertBefore(parent, child, nil) }

// InsertBefore puts child in parent before another of its children, last for
// nil, out of where it was. Before itself, it is put before what follows it, as
// the DOM has it.
func InsertBefore(parent, child, before *Node) {
	if before == child {
		before = child.NextSibling
	}
	Remove(child)
	parent.InsertBefore(child, before)
}

// Remove takes n out of its parent. One with none stays as it is.
func Remove(n *Node) {
	if n.Parent != nil {
		n.Parent.RemoveChild(n)
	}
}
