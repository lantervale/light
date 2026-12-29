package webdom

import (
	"iter"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// Attribute is an attribute of an element: the address of its namespace, ""
// for nearly all; its prefix, "" for none; its name as it is written, the
// prefix in it ("xlink:href"); and its value.
type Attribute struct {
	Namespace string
	Prefix    string
	Name      string
	Value     string
}

// Local is the attribute's name without its prefix.
func (a Attribute) Local() string {
	if a.Prefix == "" {
		return a.Name
	}

	return a.Name[len(a.Prefix)+1:]
}

// The namespaces of attributes, and what HTML's parser calls them.
const (
	xmlAddress   = "http://www.w3.org/XML/1998/namespace"
	xmlnsAddress = "http://www.w3.org/2000/xmlns/"
	xlinkAddress = "http://www.w3.org/1999/xlink"

	xmlPrefix   = "xml"
	xmlnsPrefix = "xmlns"
	xlinkPrefix = "xlink"
)

// attributeOf is an attribute as the node keeps it: under the parser's short
// name for its namespace, its key the local name, when it has that
// namespace's usual prefix; else under the address, its key as written.
func attributeOf(a html.Attribute) Attribute {
	switch a.Namespace {
	case "":
		return Attribute{Name: a.Key, Value: a.Val}
	case xmlPrefix:
		return Attribute{Namespace: xmlAddress, Prefix: xmlPrefix, Name: qualified(xmlPrefix, a.Key), Value: a.Val}
	case xmlnsPrefix:
		return Attribute{Namespace: xmlnsAddress, Prefix: xmlnsPrefix, Name: qualified(xmlnsPrefix, a.Key), Value: a.Val}
	case xlinkPrefix:
		return Attribute{Namespace: xlinkAddress, Prefix: xlinkPrefix, Name: qualified(xlinkPrefix, a.Key), Value: a.Val}
	}
	prefix, _, prefixed := strings.Cut(a.Key, ":")
	if !prefixed {
		prefix = ""
	}

	return Attribute{Namespace: a.Namespace, Prefix: prefix, Name: a.Key, Value: a.Val}
}

// splitNames are the names HTML's parser splits at their colon, whole again, by
// their two parts: nearly all there are, so that reading them allocates nothing.
//
//nolint:gochecknoglobals // a constant table
var splitNames = map[[2]string]string{
	{xlinkPrefix, "actuate"}: "xlink:actuate",
	{xlinkPrefix, "arcrole"}: "xlink:arcrole",
	{xlinkPrefix, "href"}:    "xlink:href",
	{xlinkPrefix, "role"}:    "xlink:role",
	{xlinkPrefix, "show"}:    "xlink:show",
	{xlinkPrefix, "title"}:   "xlink:title",
	{xlinkPrefix, "type"}:    "xlink:type",
	{xmlPrefix, "base"}:      "xml:base",
	{xmlPrefix, "lang"}:      "xml:lang",
	{xmlPrefix, "space"}:     "xml:space",
	{xmlnsPrefix, "xlink"}:   "xmlns:xlink",
}

// qualified is a name with its prefix.
func qualified(prefix, local string) string {
	if name, split := splitNames[[2]string{prefix, local}]; split {
		return name
	}

	return prefix + ":" + local
}

// keptAs is an attribute as the node keeps it (attributeOf).
func keptAs(space, name, value string) html.Attribute {
	prefix, local, prefixed := strings.Cut(name, ":")
	if prefixed && (space == xmlAddress && prefix == xmlPrefix || space == xmlnsAddress && prefix == xmlnsPrefix ||
		space == xlinkAddress && prefix == xlinkPrefix) {
		return html.Attribute{Namespace: prefix, Key: local, Val: value}
	}

	return html.Attribute{Namespace: space, Key: name, Val: value}
}

// written reports whether an attribute the node keeps is written so.
func written(a html.Attribute, name string) bool {
	switch a.Namespace {
	case xmlPrefix, xmlnsPrefix, xlinkPrefix:
		prefix, local, prefixed := strings.Cut(name, ":")
		return prefixed && prefix == a.Namespace && local == a.Key
	}

	return a.Key == name
}

// named reports whether an attribute the node keeps has that local name in
// that namespace.
func named(a html.Attribute, space, local string) bool {
	switch a.Namespace {
	case "":
		return space == "" && a.Key == local
	case xmlPrefix:
		return space == xmlAddress && a.Key == local
	case xmlnsPrefix:
		return space == xmlnsAddress && a.Key == local
	case xlinkPrefix:
		return space == xlinkAddress && a.Key == local
	}
	if a.Namespace != space {
		return false
	}
	if _, after, prefixed := strings.Cut(a.Key, ":"); prefixed {
		return after == local
	}

	return a.Key == local
}

// AttributesOf are the attributes of n, in the order they were written. Those
// of a doctype are its two identifiers, public and system, as far as they were
// written; another node that is no element has none.
func AttributesOf(n *Node) iter.Seq[Attribute] {
	return func(yield func(Attribute) bool) {
		if !attributed(n) {
			return
		}
		for _, a := range n.Attr {
			if !yield(attributeOf(a)) {
				return
			}
		}
	}
}

// attributed reports whether n is of a kind that has attributes: what an
// instruction keeps in their place is its target.
func attributed(n *Node) bool { return n.Type == html.ElementNode || n.Type == html.DoctypeNode }

// Attr is the value of the first attribute of n written so, its prefix in the
// name, and whether it has one.
func Attr(n *Node, name string) (string, bool) {
	if !attributed(n) {
		return "", false
	}
	at := slices.IndexFunc(n.Attr, func(a html.Attribute) bool { return written(a, name) })
	if at < 0 {
		return "", false
	}

	return n.Attr[at].Val, true
}

// AttrNS is the value of the attribute of n of a namespace, "" for none, and a
// local name, and whether it has one.
func AttrNS(n *Node, namespace, local string) (string, bool) {
	if !attributed(n) {
		return "", false
	}
	at := indexNS(n, namespace, local)
	if at < 0 {
		return "", false
	}

	return n.Attr[at].Val, true
}

func indexNS(n *Node, namespace, local string) int {
	return slices.IndexFunc(n.Attr, func(a html.Attribute) bool { return named(a, namespace, local) })
}

// SetAttributes gives n these attributes in that order, in the place of its own.
func SetAttributes(n *Node, attributes []Attribute) {
	kept := make([]html.Attribute, len(attributes))
	for i, a := range attributes {
		kept[i] = keptAs(a.Namespace, a.Name, a.Value)
	}
	n.Attr = kept
}

// SetAttr gives the attribute of n written so a value, last among its
// attributes when it had none, and then of no namespace.
func SetAttr(n *Node, name, value string) {
	at := slices.IndexFunc(n.Attr, func(a html.Attribute) bool { return written(a, name) })
	if at < 0 {
		n.Attr = append(n.Attr, html.Attribute{Key: name, Val: value})
		return
	}
	n.Attr[at].Val = value
}

// RemoveAttr takes the attributes of n written so off it.
func RemoveAttr(n *Node, name string) {
	n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return written(a, name) })
}

// SetAttrNS gives the attribute of n of a namespace, "" for none, and of the
// local name in name a value. One it had keeps the prefix it was written with.
// Of no namespace, a name is local whole, a colon in it too.
func SetAttrNS(n *Node, namespace, name, value string) {
	at := indexNS(n, namespace, localIn(namespace, name))
	if at < 0 {
		n.Attr = append(n.Attr, keptAs(namespace, name, value))
		return
	}
	n.Attr[at].Val = value
}

// ReplaceAttrNS puts an attribute where n has the one of its namespace and its
// local name, under the prefix in name: another than it had, where that differs.
// Without one there, n stays as it is.
func ReplaceAttrNS(n *Node, namespace, name, value string) {
	if at := indexNS(n, namespace, localIn(namespace, name)); at >= 0 {
		n.Attr[at] = keptAs(namespace, name, value)
	}
}

// localIn is the local name in a name of that namespace: whole of none.
func localIn(namespace, name string) string {
	if _, local, prefixed := strings.Cut(name, ":"); prefixed && namespace != "" {
		return local
	}

	return name
}

// RemoveAttrNS takes the attribute of n of a namespace, "" for none, and a
// local name off it.
func RemoveAttrNS(n *Node, namespace, local string) {
	at := indexNS(n, namespace, local)
	if at >= 0 {
		n.Attr = slices.Delete(n.Attr, at, at+1)
	}
}
