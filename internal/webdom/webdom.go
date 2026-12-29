// Package webdom is the one door to the nodes of a page: the rest of light
// reads and changes a node through its functions. A node is ember's own
// (ember/dom), which is laid out and drawn; the door says of it what light asks,
// and turns into nodes what HTML's parser makes (Parse).
package webdom

import (
	"golang.org/x/net/html/atom"

	"github.com/lantervale/ember/dom"
)

// Node is a node of a page, or of a document a script made.
type Node = dom.Node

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

// KindOf is what n is.
func KindOf(n *Node) Kind {
	switch dom.KindOf(n) {
	case dom.KindElement:
		return KindElement
	case dom.KindText:
		return KindText
	case dom.KindCDATA:
		return KindCDATA
	case dom.KindComment:
		return KindComment
	case dom.KindInstruction:
		return KindInstruction
	case dom.KindDoctype:
		return KindDoctype
	case dom.KindDocument, dom.KindFragment:
		return KindDocument
	}

	return 0
}

// IsText reports whether n is a text, a CDATA section among them.
func IsText(n *Node) bool { return n.IsText() }

// TagName is the local name of an element as it was written, the name of a
// doctype, the target of a processing instruction, and "" for another node.
func TagName(n *Node) string {
	switch dom.KindOf(n) { //nolint:exhaustive // the others have no name of their own
	case dom.KindElement, dom.KindDoctype, dom.KindInstruction:
		return n.TagName()
	}

	return ""
}

// NamespaceOf is the address of an element's namespace, "" for one of none and
// for a node that is no element.
func NamespaceOf(n *Node) string { return dom.NamespaceOf(n) }

// AtomOf is the number HTML's parser knows an element of HTML, SVG or MathML by;
// 0 for one it does not know, and for a node that is no element. It goes with the
// last who ask for it: IsHTML asks for a name.
func AtomOf(n *Node) atom.Atom {
	switch NamespaceOf(n) {
	case NamespaceHTML, NamespaceSVG, NamespaceMathML:
		return atom.Lookup([]byte(n.TagName()))
	}

	return 0
}

// Text is what a text, a comment, a CDATA section or a processing instruction
// says itself, and "" for another node.
func Text(n *Node) string {
	switch dom.KindOf(n) { //nolint:exhaustive // the others say nothing themselves
	case dom.KindText, dom.KindCDATA, dom.KindComment, dom.KindInstruction:
		return n.Text()
	}

	return ""
}

// SetText gives a node that has a text of its own another.
func SetText(n *Node, text string) { n.SetText(text) }

// Parent is the node n is in, nil for none.
func Parent(n *Node) *Node { return n.Parent() }

// FirstChild is the first node n holds, whatever its kind, nil for none.
func FirstChild(n *Node) *Node { return dom.FirstChild(n) }

// LastChild is the last node n holds, whatever its kind, nil for none.
func LastChild(n *Node) *Node { return dom.LastChild(n) }

// NextSibling is the node after n, whatever its kind, nil for none.
func NextSibling(n *Node) *Node { return dom.NextSibling(n) }

// PreviousSibling is the node before n, whatever its kind, nil for none.
func PreviousSibling(n *Node) *Node { return dom.PreviousSibling(n) }

// NewElementNS is a new element of the namespace of that address, "" for none,
// its name kept as it is given.
func NewElementNS(namespace, name string) *Node { return dom.NewElementNS(namespace, name) }

// NewOfKind is a new node of a kind other than an element's: name is a
// doctype's or a processing instruction's, text what the node says.
func NewOfKind(kind Kind, name, text string) *Node {
	return dom.NewOfKind(kindsInEmber[kind], name, text)
}

// kindsInEmber are ember's kinds of node, by the door's.
//
//nolint:gochecknoglobals // a constant table
var kindsInEmber = map[Kind]dom.Kind{
	KindElement:     dom.KindElement,
	KindText:        dom.KindText,
	KindComment:     dom.KindComment,
	KindDoctype:     dom.KindDoctype,
	KindDocument:    dom.KindDocument,
	KindInstruction: dom.KindInstruction,
	KindCDATA:       dom.KindCDATA,
}

// ContentOf is what a template holds, nil for another node.
func ContentOf(n *Node) *Node { return dom.ContentOf(n) }

// Append puts child last in parent, out of where it was: exactly there, with
// no element of a table added.
func Append(parent, child *Node) { parent.Append(child) }

// InsertBefore puts child in parent before another of its children, last for
// nil, out of where it was. Before itself, it is put before what follows it, as
// the DOM has it.
func InsertBefore(parent, child, before *Node) {
	if before == child {
		before = NextSibling(child)
	}
	if before == nil {
		parent.Append(child)
		return
	}

	parent.InsertBefore(child, before)
}

// Remove takes n out of its parent. One with none stays as it is.
func Remove(n *Node) { n.Remove() }
