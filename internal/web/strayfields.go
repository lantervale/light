package web

import (
	"bytes"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"github.com/lantervale/ember/dom"

	"github.com/lantervale/light/internal/webdom"
)

// A form owns the fields written between its two tags, though the parser may
// put them elsewhere: in <table><form><tr><td><input>, the form is empty
// beside the rows, and in <div><form></div><input> it ends with the div.
// HTML's parser keeps such a field's form, and html's does not tell it.

// strayFields are the fields a page's parser gave a form they are not in,
// each with its form.
type strayFields struct {
	form map[*webdom.Node]*webdom.Node
}

// The attributes that mark, for one parse, a form and the fields written in it.
const (
	formMark  = "light-form"
	fieldMark = "light-form-of"
)

//nolint:gochecknoglobals // a constant list: the elements a form owns
var owned = map[string]bool{
	webdom.Button: true, webdom.Fieldset: true, webdom.Img: true, webdom.Input: true, webdom.Object: true,
	webdom.Output: true, webdom.Select: true, webdom.Textarea: true,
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
func (t *tags) met(name string, ends bool) string {
	switch {
	case name == webdom.Template && ends:
		t.templates = max(t.templates-1, 0)
	case name == webdom.Template:
		t.templates++
	case t.templates > 0:
	case name == webdom.Form && ends:
		t.open = false
	case name == webdom.Form && !t.open:
		t.open = true
		t.fields = append(t.fields, 0)
		return formMark
	case t.open && !ends && owned[name]:
		t.fields[len(t.fields)-1]++
		return fieldMark
	}
	return ""
}

// parsePage reads the HTML of a page up to maxElements, and which of its fields are
// stray. The page's extent says where it was cut.
func parsePage(text string, scripts bool) (*webdom.Node, strayFields, error) {
	root, strays, _, err := parseUpTo(text, scripts)

	return root, strays, err
}

func parseUpTo(text string, scripts bool) (*webdom.Node, strayFields, *extent, error) {
	root, last, err := webdom.ParseUpTo(text, scripts, maxElements)
	if err != nil {
		return nil, strayFields{}, nil, err
	}
	order, strays := attributeOrder(nil), strayFields{}
	var written []int
	if scripts {
		order, written = writtenIn(text)
	} else if formed(root) {
		_, written = writtenIn(text)
	}

	if !slices.Equal(written, within(root)) {
		if marked, end, failed := webdom.ParseUpTo(markFields(text), scripts, maxElements); failed == nil {
			root, strays, last = marked, unmark(marked), end
		}
	}
	order.restore(root)

	return root, strays, &extent{last: last}, nil
}

// formed reports whether a form is under n.
func formed(n *webdom.Node) bool {
	return firstUnder(n, func(n *webdom.Node) bool { return webdom.IsHTML(n, webdom.Form) }) != nil
}

// within counts the fields that are in each form under n.
func within(n *webdom.Node) []int {
	var counts []int
	var walk func(n *webdom.Node, form int)
	walk = func(n *webdom.Node, form int) {
		switch {
		case webdom.IsHTML(n, webdom.Template):
			return
		case webdom.IsHTML(n, webdom.Form):
			form = len(counts)
			counts = append(counts, 0)
		case form >= 0 && owned[htmlName(n)]:
			counts[form]++
		}
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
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
		mark := met.met(string(name), kind == html.EndTagToken)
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
// fields that are not in the form they were written in, each tied to
// it unless it says itself which form it is of.
func unmark(root *webdom.Node) strayFields {
	strays := strayFields{form: map[*webdom.Node]*webdom.Node{}}
	forms := map[string]*webdom.Node{}
	var walk func(n, in *webdom.Node)
	walk = func(n, in *webdom.Node) {
		if number, marked := unmarked(n, formMark); marked && webdom.IsHTML(n, webdom.Form) {
			forms[number] = n
		}
		if number, marked := unmarked(n, fieldMark); marked {
			if form := forms[number]; form != nil && form != in {
				strays.form[n] = form
				if _, says := lookup(n, tagForm); !says {
					dom.SetFormOf(n, form)
				}
			}
		}
		if webdom.IsHTML(n, webdom.Form) {
			in = n
		}
		for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
			walk(c, in)
		}
	}
	walk(root, nil)

	return strays
}

// unmarked is the value of a mark of n, taken off it.
func unmarked(n *webdom.Node, mark string) (string, bool) {
	value, marked := webdom.Attr(n, mark)
	if marked {
		webdom.RemoveAttr(n, mark)
	}

	return value, marked
}

// of is the form n was written in, nil for a field that is in its form, was
// moved, or says itself which form it is of.
func (s strayFields) of(n *webdom.Node) *webdom.Node {
	form := s.form[n]
	if form == nil || topOf(form) != topOf(n) {
		return nil
	}
	if _, says := lookup(n, tagForm); says {
		return nil
	}
	return form
}

func topOf(n *webdom.Node) *webdom.Node {
	for webdom.Parent(n) != nil {
		n = webdom.Parent(n)
	}
	return n
}

// FormOf is the form a stray field of the page was written in, nil for any
// other element.
func (t *Tree) FormOf(n *webdom.Node) *webdom.Node { return t.b.strays.of(n) }

// Strays reports whether the page has fields written in a form they are not
// in.
func (t *Tree) Strays() bool { return len(t.b.strays.form) > 0 }

// settleStrays has a field and its form be apart from then on, once a script
// moves one of them without the other, as it moves n.
func (t *Tree) settleStrays(n *webdom.Node) {
	if !t.Strays() {
		return
	}
	for field, form := range t.b.strays.form {
		if under(field, n) == under(form, n) {
			continue
		}
		delete(t.b.strays.form, field)
	}
}

// restray follows a script that changed the attribute name of n: a field that says
// its form is no stray, nor once it says none any more.
func (t *Tree) restray(n *webdom.Node, name string) {
	if name == tagForm {
		delete(t.b.strays.form, n)
	}
}

func under(n, above *webdom.Node) bool {
	for ; n != nil; n = webdom.Parent(n) {
		if n == above {
			return true
		}
	}
	return false
}
