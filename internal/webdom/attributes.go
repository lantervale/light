package webdom

import (
	"iter"
	"slices"

	"github.com/lantervale/ember/dom"
)

// Attribute is an attribute of an element: the address of its namespace, ""
// for nearly all; its prefix, "" for none; its name as it is written, the
// prefix in it ("xlink:href"); and its value.
type Attribute = dom.Attribute

// AttributesOf are the attributes of n, in the order they were written. Those
// of a doctype are its two identifiers, public and system, as far as they were
// written; another node that is no element has none.
func AttributesOf(n *Node) iter.Seq[Attribute] { return dom.AttributesOf(n) }

// Attr is the value of the first attribute of n written so, its prefix in the
// name, and whether it has one.
func Attr(n *Node, name string) (string, bool) { return n.Attr(name) }

// AttrNS is the value of the attribute of n of a namespace, "" for none, and a
// local name, and whether it has one.
func AttrNS(n *Node, namespace, local string) (string, bool) { return dom.AttrNS(n, namespace, local) }

// SetAttr gives the attribute of n written so a value, last among its
// attributes when it had none, and then of no namespace.
func SetAttr(n *Node, name, value string) { n.SetAttr(name, value) }

// SetAttributes gives n these attributes in that order, in the place of its own.
func SetAttributes(n *Node, attributes []Attribute) {
	for _, was := range slices.Collect(AttributesOf(n)) {
		RemoveAttrNS(n, was.Namespace, was.Local())
	}
	for _, a := range attributes {
		SetAttrNS(n, a.Namespace, a.Name, a.Value)
	}
}

// RemoveAttr takes the first attribute of n written so off it.
func RemoveAttr(n *Node, name string) { n.RemoveAttr(name) }

// SetAttrNS gives the attribute of n of a namespace, "" for none, and of the
// local name in name a value. One it had keeps the prefix it was written with.
// Of no namespace, a name is local whole, a colon in it too.
func SetAttrNS(n *Node, namespace, name, value string) { dom.SetAttrNS(n, namespace, name, value) }

// ReplaceAttrNS is SetAttrNS where an attribute n had is written with the prefix
// in name from now on, in the place it stands.
func ReplaceAttrNS(n *Node, namespace, name, value string) {
	dom.ReplaceAttrNS(n, namespace, name, value)
}

// RemoveAttrNS takes the attribute of n of a namespace, "" for none, and a
// local name off it.
func RemoveAttrNS(n *Node, namespace, local string) { dom.RemoveAttrNS(n, namespace, local) }
