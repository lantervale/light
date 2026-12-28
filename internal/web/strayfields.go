package web

import (
	"bytes"
	"maps"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// A form owns the fields written between its two tags, though the parser may
// put them elsewhere: in <table><form><tr><td><input>, the form is empty
// beside the rows, and in <div><form></div><input> it ends with the div.
// HTML's parser keeps such a field's form, and html's does not tell it.

// strayFields are the fields a page's parser gave a form they are not in,
// each with its form.
type strayFields struct {
	form map[*html.Node]*html.Node
	// ids are what names, to ui, each form that has any: its own id, or
	// one light gives what ui has of it.
	ids map[*html.Node]string
}

// The attributes that mark, for one parse, a form and the fields written in it.
const (
	formMark  = "light-form"
	fieldMark = "light-form-of"
)

//nolint:gochecknoglobals,exhaustive // the elements a form owns, not every element there is
var owned = map[atom.Atom]bool{
	atom.Button: true, atom.Fieldset: true, atom.Img: true, atom.Input: true, atom.Object: true, atom.Output: true,
	atom.Select: true, atom.Textarea: true,
}

// tags are what a pass over the tags of a page tells of its forms: whether
// it is between the two of one, and how many fields each form it met has.
type tags struct {
	open      bool
	fields    []int
	templates int
}

// met tells of a tag, and answers the mark of a form or of a field of one,
// "" for any other.
func (t *tags) met(name atom.Atom, ends bool) string {
	switch {
	case name == atom.Template && ends:
		t.templates = max(t.templates-1, 0)
	case name == atom.Template:
		t.templates++
	case t.templates > 0:
	case name == atom.Form && ends:
		t.open = false
	case name == atom.Form && !t.open:
		t.open = true
		t.fields = append(t.fields, 0)
		return formMark
	case t.open && !ends && owned[name]:
		t.fields[len(t.fields)-1]++
		return fieldMark
	}
	return ""
}

// parsePage reads the HTML of a page, and which of its fields are stray.
func parsePage(text string, scripts bool) (*html.Node, strayFields, error) {
	parse := func(text string) (*html.Node, error) {
		return html.ParseWithOptions(strings.NewReader(text), html.ParseOptionEnableScripting(scripts))
	}
	root, err := parse(text)
	if err != nil {
		return nil, strayFields{}, err
	}
	order, strays := attributeOrder(nil), strayFields{}
	var written []int
	if scripts {
		order, written = writtenIn(text)
	} else if formed(root) {
		_, written = writtenIn(text)
	}

	if !slices.Equal(written, within(root)) {
		if marked, failed := parse(markFields(text)); failed == nil {
			root, strays = marked, unmark(marked)
		}
	}
	order.restore(root)
	return root, strays, nil
}

// formed reports whether a form is under n.
func formed(n *html.Node) bool {
	return firstUnder(n, func(n *html.Node) bool { return n.DataAtom == atom.Form }) != nil
}

// within counts the fields that are in each form under n.
func within(n *html.Node) []int {
	var counts []int
	var walk func(n *html.Node, form int)
	walk = func(n *html.Node, form int) {
		switch {
		case n.DataAtom == atom.Template:
			return
		case n.DataAtom == atom.Form:
			form = len(counts)
			counts = append(counts, 0)
		case form >= 0 && owned[n.DataAtom]:
			counts[form]++
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, form)
		}
	}
	walk(n, -1)
	return counts
}

// markFields is markup with each form numbered, and each field written in
// one marked with its number.
func markFields(markup string) string {
	var out strings.Builder
	met := tags{}
	for z := html.NewTokenizer(strings.NewReader(markup)); ; {
		kind := z.Next()
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken && kind != html.EndTagToken {
			_, _ = out.Write(z.Raw())
			if kind == html.ErrorToken {
				return out.String()
			}
			continue
		}

		// Reading the name of a tag writes it in lower case where it is.
		raw := bytes.Clone(z.Raw())
		name, _ := z.TagName()
		mark := met.met(atom.Lookup(name), kind == html.EndTagToken)
		if mark == "" {
			_, _ = out.Write(raw)
			continue
		}
		end := len("<") + len(name)
		_, _ = out.Write(raw[:end])
		_, _ = out.WriteString(" " + mark + "=" + strconv.Itoa(len(met.fields)) + " ")
		_, _ = out.Write(raw[end:])
	}
}

// unmark takes the marks off the elements under root, and answers the
// fields that are not in the form they were written in.
func unmark(root *html.Node) strayFields {
	strays := strayFields{form: map[*html.Node]*html.Node{}, ids: map[*html.Node]string{}}
	forms := map[string]*html.Node{}
	var walk func(n, in *html.Node)
	walk = func(n, in *html.Node) {
		if number, marked := unmarked(n, formMark); marked && n.DataAtom == atom.Form {
			forms[number] = n
		}
		if number, marked := unmarked(n, fieldMark); marked {
			if form := forms[number]; form != nil && form != in {
				strays.form[n] = form
			}
		}
		if n.DataAtom == atom.Form {
			in = n
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, in)
		}
	}
	walk(root, nil)

	for _, form := range strays.form {
		if strays.ids[form] == "" {
			strays.ids[form] = strays.named(form)
		}
	}
	return strays
}

// unmarked is the value of a mark of n, taken off it.
func unmarked(n *html.Node, mark string) (string, bool) {
	for i, a := range n.Attr {
		if a.Key == mark {
			n.Attr = append(n.Attr[:i:i], n.Attr[i+1:]...)
			return a.Val, true
		}
	}
	return "", false
}

// named is what names form to ui: its id, or one of light's.
func (s strayFields) named(form *html.Node) string {
	if id := attr(form, "id"); id != "" {
		return id
	}
	taken := slices.Collect(maps.Values(s.ids))
	for number := 1; ; number++ {
		if name := formMark + "-" + strconv.Itoa(number); !slices.Contains(taken, name) {
			return name
		}
	}
}

// of is the form n was written in, nil for a field that is in its form, was
// moved, or says itself which form it is of.
func (s strayFields) of(n *html.Node) *html.Node {
	form := s.form[n]
	if form == nil || topOf(form) != topOf(n) {
		return nil
	}
	if _, says := lookup(n, tagForm); says {
		return nil
	}
	return form
}

func topOf(n *html.Node) *html.Node {
	for n.Parent != nil {
		n = n.Parent
	}
	return n
}

// nameStray is what has ui find the form of a stray field: a form attribute on
// what it has of the field, and an id on what it has of the form. The
// page's scripts read the tree, and see neither.
func (b *builder) nameStray(n *html.Node) (string, string) {
	if id := b.strays.ids[n]; id != "" && attr(n, "id") == "" {
		return "id", id
	}
	if form := b.strays.of(n); form != nil {
		return tagForm, b.strays.ids[form]
	}
	return "", ""
}

// FormOf is the form a stray field of the page was written in, nil for any
// other element.
func (t *Tree) FormOf(n *html.Node) *html.Node { return t.b.strays.of(n) }

// Strays reports whether the page has fields written in a form they are not
// in.
func (t *Tree) Strays() bool { return len(t.b.strays.form) > 0 }

// settleStrays has a field and its form be apart from then on, once a script
// moves one of them without the other, as it moves n.
func (t *Tree) settleStrays(n *html.Node) {
	if !t.Strays() {
		return
	}
	for field, form := range t.b.strays.form {
		if under(field, n) == under(form, n) {
			continue
		}
		delete(t.b.strays.form, field)
		if _, says := lookup(field, tagForm); !says && t.shown[field] != nil {
			t.shown[field].RemoveAttr(tagForm)
		}
	}
}

// restray follows a script that changed the attribute name of n: a field
// that says its form is no stray, nor once it says none any more, and a form
// with stray fields is named to ui by the id it now has.
func (t *Tree) restray(n *html.Node, name string) {
	strays := t.b.strays
	switch {
	case name == tagForm:
		delete(strays.form, n)
	case name == "id" && strays.ids[n] != "":
		strays.ids[n] = strays.named(n)
		t.nameAgain(n)
		for field := range strays.form {
			t.nameAgain(field)
		}
	}
}

func (t *Tree) nameAgain(n *html.Node) {
	if name, value := t.b.nameStray(n); name != "" && t.shown[n] != nil {
		t.shown[n].SetAttr(name, value)
	}
}

func under(n, above *html.Node) bool {
	for ; n != nil; n = n.Parent {
		if n == above {
			return true
		}
	}
	return false
}
