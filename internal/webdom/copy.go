package webdom

// CopyOf is a new node that is as n is, with its attributes and its prefix: it holds
// nothing, and is in no other.
func CopyOf(n *Node) *Node {
	kind := KindOf(n)
	if kind != KindElement {
		c := NewOfKind(kind, TagName(n), Text(n))
		copyAttributes(c, n)

		return c
	}

	c := NewElementNS(NamespaceOf(n), TagName(n))
	SetPrefix(c, Prefix(n))
	copyAttributes(c, n)

	return c
}

func copyAttributes(to, from *Node) {
	for a := range AttributesOf(from) {
		SetAttrNS(to, a.Namespace, a.Name, a.Value)
	}
}
