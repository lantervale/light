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
// HTML's parser keeps such a field's form, and html's does not tell it: light finds
// these fields, which are stray, and ember keeps the form of each (dom.SetFormOf).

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

// parseUpTo reads the HTML of a page up to so many elements, and whether any of its fields is
// stray. The page's extent says where it was cut.
func parseUpTo(text string, scripts bool, most int) (*webdom.Node, bool, *extent, error) {
	root, last, err := webdom.ParseUpTo(text, scripts, most)
	if err != nil {
		return nil, false, nil, err
	}
	order, strays := attributeOrder(nil), false
	var written []int
	if scripts {
		order, written = writtenIn(text)
	} else if formed(root) {
		_, written = writtenIn(text)
	}

	if !slices.Equal(written, within(root)) {
		if marked, end, failed := webdom.ParseUpTo(markFields(text), scripts, most); failed == nil {
			root, strays, last = marked, unmark(marked), end
		}
	}
	order.restore(root)

	return root, strays, &extent{last: last, most: most}, nil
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

// unmark takes the marks off the elements under root, ties each field that is not in the
// form it was written in to it, unless it says itself which form it is of, and answers
// whether there was one to tie.
func unmark(root *webdom.Node) bool {
	tied := false
	forms := map[string]*webdom.Node{}
	var walk func(n, in *webdom.Node)
	walk = func(n, in *webdom.Node) {
		if number, marked := unmarked(n, formMark); marked && webdom.IsHTML(n, webdom.Form) {
			forms[number] = n
		}
		if number, marked := unmarked(n, fieldMark); marked {
			form := forms[number]
			_, says := lookup(n, tagForm)
			if form != nil && form != in && !says {
				dom.SetFormOf(n, form)
				tied = true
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

	return tied
}

// unmarked is the value of a mark of n, taken off it.
func unmarked(n *webdom.Node, mark string) (string, bool) {
	value, marked := webdom.Attr(n, mark)
	if marked {
		webdom.RemoveAttr(n, mark)
	}

	return value, marked
}

// Strays reports whether the page had fields written in a form they are not in.
func (t *Tree) Strays() bool { return t.b.strays }
