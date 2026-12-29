package webdom

import "slices"

// CopyOf is a new node that is as n is, with its attributes: it holds nothing,
// and is in no other.
func CopyOf(n *Node) *Node {
	return &Node{
		Type:      n.Type,
		Data:      n.Data,
		DataAtom:  n.DataAtom,
		Namespace: n.Namespace,
		Attr:      slices.Clone(n.Attr),
	}
}
