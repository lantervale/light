package web

import (
	"strings"

	"golang.org/x/net/html"

	"github.com/lantervale/ember/dom"

	"github.com/lantervale/light/internal/webdom"
)

// Prefixes are the prefixes elements were written or made with, by
// element: the tree keeps an element under its local name.
type Prefixes map[*webdom.Node]string

// AttrName is the name of an attribute as the DOM has it: its
// namespace, "" for none, its prefix and its local name. The tree
// keeps the attributes of XML, XLink and the declarations of
// namespaces as HTML's parser does, under those short names when they
// have their usual prefix, and any other attribute of a namespace
// under its address, its key the name it was written with.
func AttrName(a html.Attribute) (string, string, string) {
	switch a.Namespace {
	case "":
		return "", "", a.Key
	case xmlPrefix:
		return xmlAddress, xmlPrefix, a.Key
	case xmlnsPrefix:
		return xmlnsAddress, xmlnsPrefix, a.Key
	case xlinkPrefix:
		return xlinkAddress, xlinkPrefix, a.Key
	}
	if before, after, found := strings.Cut(a.Key, ":"); found {
		return a.Namespace, before, after
	}
	return a.Namespace, "", a.Key
}

// Namespaced reports whether an attribute is of a namespace under its
// address: one XML or a script gave it, which nothing of HTML reads.
func Namespaced(a html.Attribute) bool {
	switch a.Namespace {
	case "", xmlPrefix, xmlnsPrefix, xlinkPrefix:
		return false
	}
	return true
}

// AttrNS is the attribute of n of a local name in a namespace, and
// whether it has one.
func (t *Tree) AttrNS(n *webdom.Node, space, local string) (string, bool) {
	if space == "" && local == "open" {
		if u := t.shown[n]; u != nil {
			return u.Attr(local)
		}
	}

	return webdom.AttrNS(n, space, local)
}

// QualifiedAttr is the name of an attribute as its markup writes it.
func QualifiedAttr(a html.Attribute) string {
	switch a.Namespace {
	case xmlPrefix, xmlnsPrefix, xlinkPrefix:
		return a.Namespace + ":" + a.Key
	}
	return a.Key
}

// NamedAttr is an attribute of a namespace, a prefix and a local name
// as the tree keeps it.
func NamedAttr(space, prefix, local, value string) html.Attribute {
	switch {
	case space == "":
		return html.Attribute{Key: local, Val: value}
	case space == xmlAddress && prefix == xmlPrefix, space == xmlnsAddress && prefix == xmlnsPrefix,
		space == xlinkAddress && prefix == xlinkPrefix:
		return html.Attribute{Namespace: prefix, Key: local, Val: value}
	case prefix == "":
		return html.Attribute{Namespace: space, Key: local, Val: value}
	}
	return html.Attribute{Namespace: space, Key: prefix + ":" + local, Val: value}
}

// prefixed is the name an attribute of a namespace is written with: of none, a
// local name alone.
func prefixed(space, prefix, local string) string {
	if space == "" || prefix == "" {
		return local
	}

	return prefix + ":" + local
}

// SetAttrNS sets the attribute of n of a local name in a namespace,
// which keeps the prefix it had, and what ui has of it.
func (t *Tree) SetAttrNS(n *webdom.Node, space, prefix, local, value string) {
	t.changes++
	before := t.keysOf(n)
	webdom.SetAttrNS(n, space, prefixed(space, prefix, local), value)
	t.renamed(n, before)
	t.redraw(n)
	if u := t.shown[n]; u != nil {
		if space == "" {
			t.b.attribute(n, u, local, value)
		} else {
			dom.SetAttrNS(u, space, prefixed(space, prefix, local), value)
			speaks(n, u, local)
		}
	}
	t.rehold(n)
}

// ReplaceAttrNS puts an attribute in the place of the one n has of its
// local name in its namespace, under the prefix given.
func (t *Tree) ReplaceAttrNS(n *webdom.Node, space, prefix, local, value string) {
	t.changes++
	before := t.keysOf(n)
	webdom.ReplaceAttrNS(n, space, prefixed(space, prefix, local), value)
	t.renamed(n, before)
	if u := t.shown[n]; u != nil && space != "" {
		dom.RemoveAttrNS(u, space, local)
	}
	t.SetAttrNS(n, space, prefix, local, value)
}

// RemoveAttrNS takes the attribute of a local name in a namespace off
// n, and off what ui has of it.
func (t *Tree) RemoveAttrNS(n *webdom.Node, space, local string) {
	if _, has := webdom.AttrNS(n, space, local); !has {
		return
	}
	before := t.keysOf(n)
	webdom.RemoveAttrNS(n, space, local)
	t.changes++
	t.renamed(n, before)
	t.redraw(n)
	if space == "" {
		t.unset(n, local)
	} else if u := t.shown[n]; u != nil {
		dom.RemoveAttrNS(u, space, local)
		speaks(n, u, local)
	}
	t.rehold(n)
}

// Prefixes are the prefixes the page's elements were written with,
// when it was read by XML's rules.
func (t *Tree) Prefixes() Prefixes { return t.prefixes }
