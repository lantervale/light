package web

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	emberhtml "github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/identity"
)

// Script is one script element of a page.
type Script struct {
	// Source is its text: its own, or what its src gave.
	Source string
	// Address is where its text came from: its src after its redirects,
	// else the page.
	Address string
	// Node is its element in the Tree.
	Node *webdom.Node
	// Deferred is a script that runs after those the page has in line
	// (defer, async, a module).
	Deferred bool
	// Module is a module script: its text is its own, or what Address
	// names, which is left for the page's scripts to fetch as a module
	// is. Async is one that runs as soon as it and what it imports came.
	Module, Async bool
	// ImportMap is an import map, which Source holds.
	ImportMap bool
	// Skipped is why it does not run, "" for one that does.
	Skipped string
}

// Tree is a page as its scripts read and change it: the tree its HTML
// was read into, every element, text and comment of it where the page
// wrote it, and what ui shows of it. The tree is the page; the
// Document holds only the nodes ui has an element for, each made from
// its node of the tree and kept like it, so what a script changes is
// changed in the tree and shows from there.
type Tree struct {
	b   *builder
	doc *ui.Document
	// root is the document node of the tree.
	root *webdom.Node
	// shown is what ui has of a node, and of the node of what ui has.
	shown map[*webdom.Node]*ui.Node
	of    map[*ui.Node]*webdom.Node
	// stale are the svg elements to draw again (Redraw).
	stale []*webdom.Node
	// changes counts what changed the tree (Changes).
	changes int
	// borrowers are the svg elements that refer to something of the page
	// outside them, with what they borrow (symbols.go); edited those whose
	// content changed since the last Redraw, and redrawn is changes then.
	borrowers map[*webdom.Node][]lent
	edited    []*webdom.Node
	redrawn   int
	// head holds, out of the Document, an element for each of those the
	// developer tools list and ui shows nothing of: the page's title,
	// metas, links, styles and scripts.
	head *ui.Node
	// contents is what each template holds.
	contents map[*webdom.Node]*webdom.Node
	// templates are the template elements by what they hold.
	templates map[*webdom.Node]*webdom.Node
	// ids are the page's elements by id, nil until one is asked for
	// (ByID).
	ids index
	// names are those the document answers for, nil until one is asked
	// for (ByName).
	names index
	// frames are the page's iframes by name, nil until one is asked for
	// (HasFrame).
	frames index
	// base is the page's base element, once asked for (Base).
	base based
	// Activate, when set, is asked to follow a link in place of the
	// link itself: follow opens or saves what it names.
	Activate func(a *ui.Node, follow func())
	// Heard, when set, is told what ui tells a field's handlers: "input",
	// "change" or "submit", as it happens, with the keys held when a key
	// made it.
	Heard func(field *ui.Node, event string, held Keys)
	// Submit, when set, is asked to send a form whose submitter was
	// activated in place of the form itself, and Enter in a field of a
	// form is left to Heard: Send sends it.
	Submit func(form, submitter *ui.Node)
	// Break, when set, is told of Enter in a textarea, with the keys held,
	// before ui breaks its line, and reports whether the page's scripts
	// kept it from that.
	Break func(textarea *ui.Node, held Keys) bool
	// Pressed, when set, is told of each key pressed in the page before
	// ui acts on it, on the focused element, else the open modal dialog,
	// else the body, and reports whether ui must not act on it.
	Pressed func(e ui.Event) bool
	// Selected, when set, is told that the text selected in the page
	// changed.
	Selected func()
	// handlers are the attributes that hold a script's handler (onclick)
	// some element of the page was given.
	handlers map[string]bool
	// scriptPictures gives the pictures the page's scripts made, by their blob:
	// address (ShowMade).
	scriptPictures atomic.Pointer[func(address string) ([]byte, bool)]
	// linksCode is whether a link of the page was ever given a
	// javascript: address.
	linksCode bool
	// xml is a page read by XML's rules (documents.go), and prefixes
	// what its elements were written with.
	xml      bool
	prefixes Prefixes
	// unshown is the tree of a document light shows as text: ui has
	// nothing of any of its nodes, and doc is shown nowhere.
	unshown bool
}

// Scripted reports whether the page has anything for a script engine to
// run: a script, a handler on an element, or a link that holds code.
func (p *Page) Scripted() bool {
	if p.Tree == nil {
		return false
	}
	return len(p.Scripts) > 0 || len(p.Tree.handlers) > 0 || p.Tree.linksCode
}

// Handled reports whether an element of the page was ever given the
// attribute that holds a script's handler of an event.
func (t *Tree) Handled(event string) bool { return t.handlers["on"+event] }

// kept are the elements ui shows nothing of that the developer tools
// list under the page's head.
//
//nolint:gochecknoglobals,exhaustive // the elements kept, not every element there is
var kept = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Link: true, atom.Meta: true, atom.Title: true, atom.Base: true,
}

// Root is the document node of the tree: its children are the page's
// doctype, its html element and the comments around them.
func (t *Tree) Root() *webdom.Node { return t.root }

// Document is the Document the tree's nodes show in: the page's, or
// one shown nowhere for a tree of XML that is no page.
func (t *Tree) Document() *ui.Document { return t.doc }

// Unshown reports whether the tree is of a document light shows as
// the text it was sent, of which ui has no element.
func (t *Tree) Unshown() bool { return t.unshown }

// Changes is how many times the tree's nodes, their text or their
// attributes changed.
func (t *Tree) Changes() int { return t.changes }

// Head is the element holding what is listed out of sight.
func (t *Tree) Head() *ui.Node { return t.head }

// Node is what ui has of n, nil for a node it has nothing of yet.
func (t *Tree) Node(n *webdom.Node) *ui.Node { return t.shown[n] }

// Of is the node of the tree that u is ui's element or text of, nil
// for one that is none's.
func (t *Tree) Of(u *ui.Node) *webdom.Node { return t.of[u] }

// Tag is the name the page gave u's element, a text node's "".
func (t *Tree) Tag(u *ui.Node) string {
	switch n := t.of[u]; {
	case u.IsText():
		return ""
	case n != nil:
		return webdom.TagName(n)
	}
	return u.Tag().String()
}

// Content is what a template element holds, nil for another element.
func (t *Tree) Content(n *webdom.Node) *webdom.Node { return t.contents[n] }

// Element is a new element of that tag, in a namespace ("svg", "math")
// or in HTML's for "".
func (t *Tree) Element(tag, namespace string) *webdom.Node {
	n := webdom.NewElementNS(addressOf(namespace), tag)
	if webdom.AtomOf(n) == atom.Template {
		t.GiveContent(n)
	}
	return n
}

// addressOf is the address of a namespace by the name the page's scripts give
// it: HTML's parser's short one, "" for HTML's own and NoNamespace for none; any
// other goes by its address.
func addressOf(namespace string) string {
	switch namespace {
	case "":
		return webdom.NamespaceHTML
	case svgNamespace:
		return webdom.NamespaceSVG
	case "math":
		return webdom.NamespaceMathML
	case NoNamespace:
		return ""
	}

	return namespace
}

// Fragment is markup read as the children of an element of the tag
// within. Its scripts are not the page's.
func (t *Tree) Fragment(markup, within string) []*webdom.Node {
	nodes, err := webdom.ParseFragment(cut(markup), within, true)
	if err != nil {
		return nil
	}
	order, _ := writtenIn(markup)
	for _, n := range nodes {
		order.restore(n)
		t.apart(n)
	}
	return nodes
}

// formatting are the elements whose attributes html's parser sorts by
// name as it reads them.
//
//nolint:gochecknoglobals,exhaustive // the elements sorted, not every element there is
var formatting = map[atom.Atom]bool{
	atom.A: true, atom.B: true, atom.Big: true, atom.Code: true, atom.Em: true, atom.Font: true, atom.I: true,
	atom.Nobr: true, atom.S: true, atom.Small: true, atom.Strike: true, atom.Strong: true, atom.Tt: true,
	atom.U: true,
}

// attributeOrder is the order a page wrote the attributes of its formatting
// elements in, by what the parser makes of each.
type attributeOrder map[string][]webdom.Attribute

// signature is a tag and its attributes, whatever their order.
func signature(tag string, attributes []webdom.Attribute) string {
	parts := make([]string, len(attributes))
	for i, a := range attributes {
		parts[i] = a.Name + "\x00" + a.Value
	}
	slices.Sort(parts)
	return tag + "\x01" + strings.Join(parts, "\x01")
}

// sorted reports whether attributes are written by name, as the parser
// leaves them.
func sorted(attributes []webdom.Attribute) bool {
	for i := 1; i < len(attributes); i++ {
		if attributes[i-1].Name >= attributes[i].Name {
			return false
		}
	}

	return true
}

// writtenIn reads the start tags of markup for the order of their
// attributes, where it is not the one the parser gives them, and for how
// many fields are written in each form.
func writtenIn(markup string) (attributeOrder, []int) {
	if !strings.Contains(markup, "<") {
		return nil, nil
	}
	order, met := attributeOrder{}, tags{}
	var attributes []webdom.Attribute
	for z := html.NewTokenizer(strings.NewReader(markup)); ; {
		kind := z.Next()
		if kind == html.ErrorToken {
			return order, met.fields
		}
		ends := kind == html.EndTagToken
		if !ends && kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		name, more := z.TagName()
		tag := atom.Lookup(name)
		met.met(tag, ends)
		if ends || !more || !formatting[tag] {
			continue
		}
		written := string(name)
		attributes = attributes[:0]
		for more {
			var key, value []byte
			key, value, more = z.TagAttr()
			attributes = append(attributes, webdom.Attribute{Name: string(key), Value: string(value)})
		}
		if sorted(attributes) {
			continue
		}
		if at := signature(written, attributes); order[at] == nil {
			order[at] = slices.Clone(attributes)
		}
	}
}

// restore gives the formatting elements under n their attributes in
// the order the page wrote them.
func (w attributeOrder) restore(n *webdom.Node) {
	if len(w) == 0 {
		return
	}
	if formatting[webdom.AtomOf(n)] && inHTML(n) {
		attributes := slices.Collect(webdom.AttributesOf(n))
		if order := w[signature(webdom.TagName(n), attributes)]; len(attributes) > 1 && order != nil {
			webdom.SetAttributes(n, order)
		}
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		w.restore(c)
	}
}

// apart sets what the templates under n hold apart from them, as
// scripts find it: in their content.
func (t *Tree) apart(n *webdom.Node) {
	if webdom.KindOf(n) == webdom.KindElement && webdom.AtomOf(n) == atom.Template && inHTML(n) && t.contents[n] == nil {
		content := webdom.NewOfKind(webdom.KindDocument, "", "")
		for c := webdom.FirstChild(n); c != nil; c = webdom.FirstChild(n) {
			webdom.Append(content, c)
		}
		t.hold(n, content)
		t.apart(content)
		return
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		t.apart(c)
	}
}

// bind makes root the tree of doc, whose elements are built from it.
func (t *Tree) bind(root *webdom.Node, doc *ui.Document) {
	t.root, t.doc = root, doc
	t.apart(root)
	t.settleTop()
	t.hearKeys(doc.Body())
	t.hearSelection(doc.Body())
	if top := t.page(); top != nil {
		t.enter(top, nil)
	}
}

// page is the page's html element, nil for a page left without one.
func (t *Tree) page() *webdom.Node {
	for c := webdom.FirstChild(t.root); c != nil; c = webdom.NextSibling(c) {
		if webdom.KindOf(c) == webdom.KindElement {
			return c
		}
	}

	return nil
}

// settleTop has ui's html and body be those of the page, which a script
// may have replaced.
func (t *Tree) settleTop() {
	if t.unshown {
		return
	}

	top := t.page()
	var head, body *webdom.Node
	if top != nil {
		for c := webdom.FirstChild(top); c != nil; c = webdom.NextSibling(c) {
			switch {
			case webdom.KindOf(c) != webdom.KindElement:
			case webdom.AtomOf(c) == atom.Head && head == nil:
				head = c
			case webdom.AtomOf(c) == atom.Body && body == nil:
				body = c
			}
		}
	}

	t.become(t.doc.HTML(), top)
	t.become(t.head, head)
	if t.become(t.doc.Body(), body) && body != nil {
		t.b.afresh()
		t.b.children(body, t.doc.Body())
	}
}

// become makes u, one of the elements ui always has, that of n, nil for
// none, in the place of the one it was of; it reports whether it was
// another's.
func (t *Tree) become(u *ui.Node, n *webdom.Node) bool {
	was := t.of[u]
	if was == n {
		return false
	}

	if was != nil {
		t.leaveTop(u, was)
	}
	if n != nil {
		t.keep(n, u)
		if u != t.head {
			t.b.attributes(n, u)
		}
	}

	return true
}

// leaveTop takes off u what it had of was: its attributes, and the nodes
// was holds.
func (t *Tree) leaveTop(u *ui.Node, was *webdom.Node) {
	if u != t.head {
		for a := range webdom.AttributesOf(was) {
			t.unset(was, a.Name)
		}
		for _, c := range u.Children() {
			if t.of[c] != nil && c != t.doc.Body() {
				c.Remove()
			}
		}
	}

	delete(t.shown, was)
	delete(t.of, u)
}

func (t *Tree) hearSelection(body *ui.Node) {
	ui.OnSelectionChange(func() {
		if t.Selected != nil {
			t.Selected()
		}
	}).Apply(body)
}

// hearKeys has Pressed told of each key pressed in the page before ui
// acts on it, and keeps ui from acting on the keys it says to.
func (t *Tree) hearKeys(body *ui.Node) {
	ui.OnKey(func(e ui.Event) {
		if t.Pressed == nil {
			return
		}
		if t.Pressed(e) {
			e.PreventDefault()
		}
	}).Apply(body)
}

func (t *Tree) keep(n *webdom.Node, u *ui.Node) *ui.Node {
	t.shown[n], t.of[u] = u, n
	return u
}

// drawn reports whether ui has an element or a text for n among those
// of its parent's.
func (t *Tree) drawn(n *html.Node) bool {
	if t.unshown {
		return false
	}
	switch n.Type { //nolint:exhaustive // a comment, a doctype and a fragment show nothing
	case html.TextNode:
		return true
	case html.ElementNode:
		return !hidden(n) && n.DataAtom != atom.Html && n.DataAtom != atom.Body && n.DataAtom != atom.Head
	}
	return false
}

// hidden reports whether n is an element ui builds nothing for once
// scripts run: those left out and what is drawn in them, those listed
// out of sight, a noscript.
func hidden(n *html.Node) bool {
	if placed(n) {
		return false
	}

	return dropped[n.DataAtom] || kept[n.DataAtom] || n.DataAtom == atom.Noscript ||
		n.Namespace == svgNamespace && !pictured(n)
}

// placed reports whether n is an element ui draws nothing of and holds
// among its siblings all the same: a script.
func placed(n *html.Node) bool {
	return n.Type == html.ElementNode && n.DataAtom == atom.Script && n.Namespace == ""
}

// holds reports whether ui shows the children of n under what it has
// of n.
func (t *Tree) holds(n *html.Node) bool {
	return n.Type == html.ElementNode && !pictured(n) && n.DataAtom != atom.Iframe && n.DataAtom != atom.Canvas &&
		(t.drawn(n) || t.shown[n] == t.doc.Body() || t.shown[n] == t.doc.HTML())
}

// Make is what ui has of n, made with what n holds the first time: nil
// for a node ui has nothing for.
func (t *Tree) Make(n *webdom.Node) *ui.Node {
	t.b.afresh()
	return t.made(n)
}

// made is what ui has of n, made within the elements a page is built
// up to.
func (t *Tree) made(n *webdom.Node) *ui.Node {
	if u := t.shown[n]; u != nil || !t.drawn(n) {
		return u
	}
	if webdom.IsText(n) {
		return t.keep(n, newText(n.Data))
	}
	if placed(n) {
		return t.inPlace(n)
	}
	return t.b.element(n)
}

// Forget lets go of what ui has of n, a node that left the page for
// good.
func (t *Tree) Forget(n *webdom.Node) {
	if u := t.shown[n]; u != nil {
		delete(t.of, u)
		delete(t.shown, n)
	}
	delete(t.templates, t.contents[n])
	delete(t.contents, n)
	delete(t.b.held, n)
}

// Take makes n and what is under it nodes of t, out of the tree of
// another page: from lets go of them and of what ui had of them
// there, and what its templates hold comes along. They are out of any
// tree until t is given them (Insert).
func (t *Tree) Take(from *Tree, n *webdom.Node) {
	from.Remove(n)
	var each func(c *webdom.Node)
	each = func(c *webdom.Node) {
		content := from.contents[c]
		from.Forget(c)
		if content != nil {
			t.hold(c, content)
			each(content)
		}
		for k := webdom.FirstChild(c); k != nil; k = webdom.NextSibling(k) {
			each(k)
		}
	}
	each(n)
}

func newText(text string) *ui.Node {
	holder := emberhtml.Div(ui.Text(text))
	node := holder.Children()[0]
	node.Remove()
	return node
}

// listed is the element the developer tools list for n, one of those
// kept: its attributes, and its text.
func (t *Tree) listed(n *html.Node) *ui.Node {
	if placed(n) {
		return t.inPlace(n)
	}

	u := t.shown[n]
	if u == nil {
		u = t.keep(n, emberhtml.Div())
		t.b.attributes(n, u)
		t.retext(n)
	}
	return u
}

// inPlace is what ui has of n, an element it holds and never draws, with n's text in it.
// It does not count among those a page is built up to.
func (t *Tree) inPlace(n *html.Node) *ui.Node {
	if u := t.shown[n]; u != nil {
		return u
	}

	u := t.keep(n, ui.Element(n.Data))
	t.b.attributes(n, u)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if held := t.made(c); held != nil {
			u.Append(held)
		}
	}

	return u
}

// retext gives the element listed for n the text n holds now.
func (t *Tree) retext(n *html.Node) {
	u := t.shown[n]
	if u == nil || n.Type != html.ElementNode || !kept[n.DataAtom] || placed(n) {
		return
	}
	var text strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			text.WriteString(c.Data)
		}
	}
	if text.Len() > 0 || len(u.Children()) > 0 {
		u.SetText(text.String())
	}
}

// ShowMade has the page's pictures at a blob: address come from made, which
// is called off the frame, from several goroutines.
func (t *Tree) ShowMade(made func(address string) ([]byte, bool)) { t.scriptPictures.Store(&made) }

// InTemplate reports whether top, the last node above another, is what a
// template holds.
func (t *Tree) InTemplate(top *webdom.Node) bool {
	return t.templates[top] != nil
}

// Connected reports whether n is in the page.
func (t *Tree) Connected(n *webdom.Node) bool {
	for ; n != nil; n = webdom.Parent(n) {
		if n == t.root {
			return true
		}
	}
	return false
}

// enter lists what entered the page with n among what is kept out of
// sight, and adds it to entered.
func (t *Tree) enter(n *html.Node, entered []*html.Node) []*html.Node {
	if n.Type != html.ElementNode {
		return entered
	}
	if kept[n.DataAtom] && n.Namespace == "" {
		if u := t.listed(n); u.Parent() == nil || !placed(n) && u.Parent() != t.head {
			t.head.Append(u)
		}
		return append(entered, n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		entered = t.enter(c, entered)
	}
	return entered
}

// leave takes what left the page with n off what is listed.
func (t *Tree) leave(n *html.Node) {
	if n.Type != html.ElementNode {
		return
	}
	if kept[n.DataAtom] && n.Namespace == "" {
		if u := t.shown[n]; u != nil && u.Parent() == t.head {
			u.Remove()
		}
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		t.leave(c)
	}
}

// Insert puts child in parent before one of its children, at its end
// for nil, and shows it there when ui shows parent's children. It
// answers the elements kept out of sight that entered the page with
// it: its scripts among them.
func (t *Tree) Insert(parent, child, before *html.Node) []*html.Node {
	if before == child {
		before = child.NextSibling
	}
	t.Remove(child)
	t.settleStrays(child)
	parent.InsertBefore(child, before)
	t.changes++
	t.redraw(parent)
	if into := t.shown[parent]; into != nil && t.holds(parent) {
		if u := t.Make(child); u != nil {
			holder, before := t.next(into, u, child.NextSibling)
			place(holder, u, before)
		}
	}
	t.rehold(parent)
	t.retext(parent)
	if !t.Connected(parent) {
		return nil
	}
	if t.atTop(parent) {
		t.settleTop()
	}
	t.entered(child)
	t.settleBase()
	return t.enter(child, nil)
}

// atTop reports whether n holds the page's html element, or its body.
func (t *Tree) atTop(n *webdom.Node) bool { return n == t.root || webdom.Parent(n) == t.root }

// next is where ui puts u, a child of into: before what it has of the
// first of n and the nodes after it that it has anything of there, nil for
// none. A row of a table without a tbody is in one ui added: another row
// goes in it too, and anything else before it.
func (t *Tree) next(into, u *ui.Node, n *html.Node) (*ui.Node, *ui.Node) {
	for ; n != nil; n = n.NextSibling {
		after := t.shown[n]
		if after == nil || after.Parent() == nil {
			continue
		}

		holder := after.Parent()
		switch {
		case holder == into:
			return into, after
		case holder.Parent() != into:
			continue
		case u.TagName() == after.TagName():
			return holder, after
		}
		return into, holder
	}

	return into, nil
}

// place puts child in parent before one of its children, at its end
// for none.
func place(parent, child, before *ui.Node) {
	if before == nil {
		parent.Append(child)
		return
	}
	parent.InsertBefore(child, before)
}

// Remove takes child out of its parent, and out of what ui shows.
func (t *Tree) Remove(child *html.Node) {
	parent := child.Parent
	if parent == nil {
		return
	}
	if u := t.shown[child]; u != nil && u.Parent() != nil && u.Parent() != t.head && u != t.doc.Body() {
		u.Remove()
	}
	connected := t.Connected(parent)
	if connected {
		t.leave(child)
		t.left(child)
	}
	parent.RemoveChild(child)
	if connected && t.atTop(parent) {
		t.settleTop()
	}
	t.changes++
	t.settleBase()
	t.redraw(parent)
	t.rehold(parent)
	t.retext(parent)
}

// SetData gives a text node or a comment its text.
func (t *Tree) SetData(n *webdom.Node, data string) {
	webdom.SetText(n, data)
	t.changes++
	parent := webdom.Parent(n)
	t.redraw(parent)
	if u := t.shown[n]; u != nil && webdom.IsText(n) {
		u.SetText(data)
	}
	if parent != nil {
		t.rehold(parent)
		t.retext(parent)
	}
}

// Attr is n's attribute as its markup writes its name (xlink:href), and whether it has one. What ui sets
// itself as the page is used, a details' open, is read from it.
func (t *Tree) Attr(n *webdom.Node, name string) (string, bool) {
	if name == "open" {
		if u := t.shown[n]; u != nil {
			return u.Attr(name)
		}
	}

	return webdom.Attr(n, name)
}

// SetAttr sets an attribute of n, and of what ui has of it.
func (t *Tree) SetAttr(n *webdom.Node, name, value string) {
	t.changes++
	before := t.keysOf(n)
	webdom.SetAttr(n, name, value)
	t.renamed(n, before)
	t.redraw(n)
	if u := t.shown[n]; u != nil {
		t.b.attribute(n, u, name, value)
	}
	t.restray(n, name)
	t.rehold(n)
}

// RemoveAttr takes an attribute off n, and off what ui has of it.
func (t *Tree) RemoveAttr(n *webdom.Node, name string) {
	t.changes++
	before := t.keysOf(n)
	webdom.RemoveAttr(n, name)
	t.renamed(n, before)
	t.redraw(n)
	t.unset(n, name)
	t.restray(n, name)
	t.rehold(n)
}

// unset takes an attribute n lost off what ui has of it.
func (t *Tree) unset(n *webdom.Node, name string) {
	u := t.shown[n]
	switch {
	case u == nil:
	case name == "id" || name == "class" || name == "style":
		u.SetAttr(name, "")
	default:
		u.RemoveAttr(name)
	}
}

// make is the element of a tag: ui's, its element of that name for one
// ui has none for, and an a that follows its href as it is when clicked.
func (b *builder) make(tag string) *ui.Node {
	e := build(tag)
	switch tag {
	case tagInput, tagButton:
		b.submits(e)
	case tagForm:
		b.sent(e)
	}
	if b.tree == nil {
		return e
	}
	switch tag {
	case "a":
		b.live(e)
	case atom.Input.String(), atom.Textarea.String(), atom.Select.String():
		b.heard(e)
	}
	return e
}

// Keys are the modifier keys held with a key or a click.
type Keys struct{ Ctrl, Shift, Alt, Meta bool }

// heard has what ui tells field's handlers told to the page's scripts.
// Enter in a one-line field, or with the shortcut modifier in a
// textarea, is theirs before ui submits its form, so a keydown they
// prevent keeps it unsent; Enter alone in a textarea, before ui breaks
// its line, so a search box sends its form on Enter.
func (b *builder) heard(field *ui.Node) {
	ui.OnKey(func(e ui.Event) {
		if e.Key != input.KeyEnter && e.Key != input.KeyPadEnter || b.tree.Heard == nil {
			return
		}
		held := Keys{Ctrl: e.Control, Shift: e.Shift, Alt: e.Alt, Meta: e.Super}
		textarea := field.Tag().String() == tagTextarea
		switch {
		case submitsImplicitly(field), textarea && e.Command:
			e.PreventDefault()
			b.tree.Heard(field, typeSubmit, held)
		case textarea && b.tree.Break != nil && b.tree.Break(field, held):
			e.PreventDefault()
		}
	}).Apply(field)
	for _, told := range []struct {
		event ui.EventType
		name  string
	}{{ui.EventInput, atom.Input.String()}, {ui.EventChange, "change"}, {ui.EventSubmit, "submit"}} {
		ui.On(field, told.event, func() {
			if b.tree.Heard != nil {
				b.tree.Heard(field, told.name, Keys{})
			}
		})
	}
}

// live makes a, an a element, a link to whatever its href is when it is
// clicked or pointed at.
func (b *builder) live(a *ui.Node) {
	address := func() string {
		href, _ := a.Attr("href")
		if href == "" {
			return ""
		}
		return b.destination(href)
	}
	follow := func() {
		href, _ := a.Attr("href")
		if name, saved := a.Attr("download"); saved && !strings.HasPrefix(href, "#") {
			if from := b.saving(href); from != "" {
				b.links.Save(from, name)
				return
			}
		}
		to := address()
		if to == "" {
			return
		}
		target, _ := a.Attr("target")
		b.open(to, target)
	}
	ui.OnClick(func() {
		if b.tree.Activate != nil {
			b.tree.Activate(a, follow)
			return
		}
		follow()
	}).Apply(a)
	ui.OnPointerEnter(func() { b.links.Over(address()) }).Apply(a)
	ui.OnPointerLeave(func() { b.links.Over("") }).Apply(a)
}

// The kinds of script elements that are scripts.
const (
	ClassicScript = "classic"
	ModuleScript  = "module"
	ImportMap     = "importmap"
)

// ScriptKind is the kind of script a script element is by its type, or
// by its language where it has no type, "" for one that is none: one of
// another type holds data. Its nomodule is not read here.
func ScriptKind(n *webdom.Node) string {
	kind, typed := lookup(n, "type")
	language, named := lookup(n, "language")
	switch {
	case typed && kind == "", !typed && (!named || language == ""):
		return ClassicScript
	case !typed:
		kind = "text/" + language
	}
	kind = strings.Trim(kind, asciiSpace)
	switch {
	case JavaScriptType(kind):
		return ClassicScript
	case strings.EqualFold(kind, ModuleScript):
		return ModuleScript
	case strings.EqualFold(kind, ImportMap):
		return ImportMap
	}
	return ""
}

// asciiSpace is what HTML strips from the ends of a value.
const asciiSpace = " \t\n\f\r"

// JavaScriptType reports whether media names JavaScript: one of the
// essences of JavaScript's MIME types, in any case, with no parameter.
func JavaScriptType(media string) bool {
	switch strings.ToLower(media) {
	case "application/ecmascript", "application/javascript", "application/x-ecmascript", "application/x-javascript",
		"text/ecmascript", "text/javascript", "text/javascript1.0", "text/javascript1.1", "text/javascript1.2",
		"text/javascript1.3", "text/javascript1.4", "text/javascript1.5", "text/jscript", "text/livescript",
		"text/x-ecmascript", "text/x-javascript":
		return true
	}
	return false
}

// Fetched reports whether address is one light fetches: of http or of
// https.
func Fetched(address string) bool { return opened(address) }

// Script gets the script at address for a page: its text, where it
// came from, and why it is not run when it could not be read.
func (l *Loader) Script(ctx context.Context, address string) (string, string, string) {
	answer, err := l.Client.Get(asking(ctx, identity.Script), address, identity.Accept(identity.Script))
	switch {
	case err != nil:
		return "", address, err.Error()
	case !answer.OK():
		return "", answer.Address, fmt.Sprintf("the server answered %d %s", answer.Status,
			http.StatusText(answer.Status))
	}
	return cut(answer.Code()), answer.Address, ""
}
