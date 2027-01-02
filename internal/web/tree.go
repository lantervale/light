package web

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"

	"golang.org/x/net/html"

	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/policy"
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
	// Coming is the text of a classic script the page does not wait for, nil for one that is here.
	Coming *Coming
	// Module is a module script: its text is its own, or what Address
	// names, which is left for the page's scripts to fetch as a module
	// is. Async is one that runs as soon as it and what it imports came.
	Module, Async bool
	// ImportMap is an import map, which Source holds.
	ImportMap bool
	// Skipped is why it does not run, "" for one that does.
	Skipped string
	// Refused is why the page's policy does not let it run, nil where it does, and Policy that policy as it
	// stood where the script is: a module with an address is held to it once it is asked for.
	Refused error
	Policy  policy.List
}

// Tree is a page as its scripts read and change it: every element, text and comment of
// it where the page wrote it. Its nodes are those ui shows, so what a script changes
// shows from there. The Tree adds what light hangs on them (hang.go), the page's sheets
// and its indexes.
type Tree struct {
	b   *builder
	doc *ui.Document
	// root is the document node of the tree.
	root *webdom.Node
	// changes counts what changed the tree (Changes).
	changes int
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
	// Released, when set, is told of each key let go of in the page, and
	// reports whether ui must not click by it.
	Released func(e ui.Event) bool
	// Selected, when set, is told that the text selected in the page
	// changed.
	Selected func()
	// shown are the fields that were a password with a text in it, and are none any more
	// (Fields).
	shown map[*webdom.Node]bool
	// Written, when set, is told of an attribute ui wrote on n by itself, as a person opened a
	// details or resized an element: what it was, and whether it was there.
	Written func(n *ui.Node, name, was string, had bool)
	// handlers are the attributes that hold a script's handler (onclick)
	// some element of the page was given.
	handlers map[string]bool
	// scriptPictures gives the pictures the page's scripts made, by their blob:
	// address (ShowMade).
	scriptPictures atomic.Pointer[func(address string) ([]byte, bool)]
	// scriptFonts gives the fonts they made (ShowFonts), nil for none.
	scriptFonts MadeFonts
	// linksCode is whether a link of the page was ever given a
	// javascript: address.
	linksCode bool
	// xml is a page read by XML's rules (documents.go).
	xml bool
	// unshown is the tree of a document light shows as text: none of its nodes
	// shows, and doc is shown nowhere.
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

// kept are the elements the page's scripts are told entered the page: those
// that run, and those the page is read by.
//
//nolint:gochecknoglobals // a constant list
var kept = map[string]bool{
	webdom.Script: true, webdom.Style: true, webdom.Link: true, webdom.Meta: true, webdom.Title: true, webdom.Base: true,
}

// Root is the document node of the tree: its children are the page's
// doctype, its html element and the comments around them.
func (t *Tree) Root() *webdom.Node { return t.root }

// Document is the Document the tree's nodes show in: the page's, or
// one shown nowhere for a tree of XML that is no page.
func (t *Tree) Document() *ui.Document { return t.doc }

// Unshown reports whether the tree is of a document light shows as
// the text it was sent.
func (t *Tree) Unshown() bool { return t.unshown }

// Changes is how many times the tree's nodes, their text or their
// attributes changed.
func (t *Tree) Changes() int { return t.changes }

// Node is n as ui shows it, nil for a document, and for any node of a page light shows
// as text.
func (t *Tree) Node(n *webdom.Node) *ui.Node {
	if n == nil || t.unshown || webdom.KindOf(n) == webdom.KindDocument {
		return nil
	}

	return n
}

// Content is what a template element holds, nil for another element.
func (t *Tree) Content(n *webdom.Node) *webdom.Node { return webdom.ContentOf(n) }

// Element is a new element of that tag, in a namespace ("svg", "math")
// or in HTML's for "".
func (t *Tree) Element(tag, namespace string) *webdom.Node {
	n := webdom.NewElementNS(addressOf(namespace), tag)
	if webdom.IsHTML(n, webdom.Template) {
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

// Fragment is markup read as the children of an element. Its scripts are
// not the page's.
func (t *Tree) Fragment(markup string, within webdom.Within) []*webdom.Node {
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
//nolint:gochecknoglobals // a constant list
var formatting = map[string]bool{
	webdom.A: true, webdom.B: true, webdom.Big: true, webdom.Code: true, webdom.Em: true, webdom.Font: true,
	webdom.I:    true,
	webdom.Nobr: true, webdom.S: true, webdom.Small: true, webdom.Strike: true, webdom.Strong: true, webdom.Tt: true,
	webdom.U: true,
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
		tag := string(name)
		met.met(tag, ends)
		if ends || !more || !formatting[tag] {
			continue
		}
		written := tag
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
	if formatting[htmlName(n)] {
		attributes := slices.Collect(webdom.AttributesOf(n))
		if order := w[signature(webdom.TagName(n), attributes)]; len(attributes) > 1 && order != nil {
			webdom.SetAttributes(n, order)
		}
	}
	if content := webdom.ContentOf(n); content != nil {
		w.restore(content)
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		w.restore(c)
	}
}

// apart sets what the templates under n hold apart from them, as
// scripts find it: in their content.
func (t *Tree) apart(n *webdom.Node) {
	if content := webdom.ContentOf(n); content != nil {
		for c := webdom.FirstChild(n); c != nil; c = webdom.FirstChild(n) {
			webdom.Append(content, c)
		}
		t.GiveContent(n)
		t.apart(content)
		return
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		t.apart(c)
	}
}

// bind makes root the tree of doc, which shows it.
func (t *Tree) bind(root *webdom.Node, doc *ui.Document) {
	t.root, t.doc = root, doc
	t.apart(root)
	t.b.hangAll(root)
	t.hearKeys(root)
	t.hearSelection(root)
	t.hearWrites(root)
}

func (t *Tree) hearWrites(page *webdom.Node) {
	ui.OnAttributeWritten(func(e ui.Event) {
		t.changes++
		t.rehold(e.Node)
		if t.Written != nil {
			t.Written(e.Node, e.Attribute, e.Value, e.Had)
		}
	}).Apply(page)
}

func (t *Tree) hearSelection(page *webdom.Node) {
	ui.OnSelectionChange(func() {
		if t.Selected != nil {
			t.Selected()
		}
	}).Apply(page)
}

// hearKeys has Pressed told of each key pressed in the page before ui
// acts on it, and keeps ui from acting on the keys it says to, and
// Released of each let go of.
func (t *Tree) hearKeys(page *webdom.Node) {
	ui.OnKey(func(e ui.Event) {
		if t.Pressed == nil {
			return
		}
		if t.Pressed(e) {
			e.PreventDefault()
		}
	}).Apply(page)
	ui.OnKeyUp(func(e ui.Event) {
		if t.Released != nil && t.Released(e) {
			e.PreventDefault()
		}
	}).Apply(page)
}

// Make is Node for one a script may not have put in the page yet: what light hangs on
// the element n is there.
func (t *Tree) Make(n *webdom.Node) *ui.Node {
	shown := t.Node(n)
	if shown != nil {
		t.b.hang(n)
	}

	return shown
}

// Forget lets go of what light knows of n, a node that left the page for good.
func (t *Tree) Forget(n *webdom.Node) {
	if content := webdom.ContentOf(n); content != nil {
		delete(t.templates, content)
	}
	release(n)
}

// Take makes n and what is under it nodes of t, out of the tree of
// another page: from lets go of them, and what its templates hold comes along. They are out of any
// tree until t is given them (Insert).
func (t *Tree) Take(from *Tree, n *webdom.Node) {
	from.Remove(n)
	var each func(c *webdom.Node)
	each = func(c *webdom.Node) {
		content := webdom.ContentOf(c)
		from.Forget(c)
		t.b.takeOver(c)
		if content != nil {
			t.GiveContent(c)
			each(content)
		}
		for k := webdom.FirstChild(c); k != nil; k = webdom.NextSibling(k) {
			each(k)
		}
	}
	each(n)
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

// enter adds to entered the elements of n, which entered the page, that its scripts
// are told of.
func (t *Tree) enter(n *webdom.Node, entered []*webdom.Node) []*webdom.Node {
	if webdom.KindOf(n) != webdom.KindElement {
		return entered
	}
	if kept[htmlName(n)] {
		return append(entered, n)
	}

	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		entered = t.enter(c, entered)
	}

	return entered
}

// Insert puts child in parent before one of its children, at its end for nil. It
// answers the elements that entered the page with it and that its scripts are told
// of: those to run among them.
func (t *Tree) Insert(parent, child, before *webdom.Node) []*webdom.Node {
	return t.put(parent, child, before, webdom.InsertBefore)
}

// Move is Insert for a child of the same tree, on which what runs goes on.
func (t *Tree) Move(parent, child, before *webdom.Node) []*webdom.Node {
	return t.put(parent, child, before, webdom.MoveBefore)
}

func (t *Tree) put(parent, child, before *webdom.Node, link func(parent, child, before *webdom.Node)) []*webdom.Node {
	if before == child {
		before = webdom.NextSibling(child)
	}
	t.Remove(child)
	link(parent, child, before)
	t.changes++
	t.rehold(parent)
	if !t.Connected(parent) {
		return nil
	}

	if !t.unshown {
		t.b.hangAll(child)
	}
	t.entered(child)
	t.settleBase()

	return t.enter(child, nil)
}

// Remove takes child out of its parent.
func (t *Tree) Remove(child *webdom.Node) {
	parent := webdom.Parent(child)
	if parent == nil {
		return
	}
	if t.Connected(parent) {
		t.left(child)
	}

	webdom.Remove(child)
	t.changes++
	t.settleBase()
	t.rehold(parent)
}

// SetData gives a text node or a comment its text.
func (t *Tree) SetData(n *webdom.Node, data string) {
	webdom.SetText(n, data)
	t.changes++
	parent := webdom.Parent(n)
	if parent != nil {
		t.rehold(parent)
	}
}

// Attr is n's attribute as its markup writes its name (xlink:href), and whether it has one.
func (t *Tree) Attr(n *webdom.Node, name string) (string, bool) { return webdom.Attr(n, name) }

// SetAttr sets an attribute of n.
func (t *Tree) SetAttr(n *webdom.Node, name, value string) {
	t.noteShown(n, name)
	t.changes++
	before := t.keysOf(n)
	webdom.SetAttr(n, name, value)
	t.renamed(n, before)
	t.b.heed(n, name, value)
	t.rehold(n)
}

// RemoveAttr takes an attribute off n.
func (t *Tree) RemoveAttr(n *webdom.Node, name string) {
	t.noteShown(n, name)
	t.changes++
	before := t.keysOf(n)
	webdom.RemoveAttr(n, name)
	t.renamed(n, before)
	t.rehold(n)
}

// Keys are the modifier keys held with a key or a click, and whether the key is one held down
// that the system repeats.
type Keys struct{ Ctrl, Shift, Alt, Meta, Repeat bool }

// heard has what ui tells field's handlers told to the page's scripts.
// Enter in a one-line field, or with the shortcut modifier in a
// textarea, is theirs before ui submits its form, so a keydown they
// prevent keeps it unsent; Enter alone in a textarea, before ui breaks
// its line, so a search box sends its form on Enter.
func heard(field *ui.Node) {
	ui.OnKey(func(e ui.Event) {
		b := builderOf(field)
		if e.Key != input.KeyEnter && e.Key != input.KeyPadEnter || b.tree.Heard == nil {
			return
		}
		held := Keys{Ctrl: e.Control, Shift: e.Shift, Alt: e.Alt, Meta: e.Super, Repeat: e.Repeat}
		textarea := field.TagName() == tagTextarea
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
	}{{ui.EventInput, webdom.Input}, {ui.EventChange, "change"}, {ui.EventSubmit, "submit"}} {
		ui.On(field, told.event, func() {
			b := builderOf(field)
			if b.tree.Heard != nil {
				b.tree.Heard(field, told.name, Keys{})
			}
		})
	}
}

// live makes a, an a element, a link to whatever its href is when it is
// clicked or pointed at.
func live(a *ui.Node) {
	address := func() string {
		href, _ := a.Attr("href")
		if href == "" {
			return ""
		}
		return builderOf(a).destination(href)
	}
	follow := func() {
		b := builderOf(a)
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
		if b := builderOf(a); b.tree.Activate != nil {
			b.tree.Activate(a, follow)
			return
		}
		follow()
	}).Apply(a)
	ui.OnPointerEnter(func() { builderOf(a).links.Over(address()) }).Apply(a)
	ui.OnPointerLeave(func() { builderOf(a).links.Over("") }).Apply(a)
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
// came from, and why it is not run when it could not be read. by is how its element asks.
func (l *Loader) Script(ctx context.Context, address string, by Asking) (string, string, string) {
	answer, err := l.namedBy(asking(ctx, identity.Script), address, identity.Accept(identity.Script), by)
	switch {
	case err != nil:
		return "", address, err.Error()
	case !answer.OK():
		return "", answer.Address, fmt.Sprintf("the server answered %d %s", answer.Status,
			http.StatusText(answer.Status))
	}
	return cut(answer.Code()), answer.Address, ""
}
