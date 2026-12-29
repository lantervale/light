package web

import (
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

const (
	tagOption    = "option"
	typeCheckbox = "checkbox"
	typeRadio    = "radio"
	typePassword = "password"
	typeHidden   = "hidden"
	typeFile     = "file"
)

// Field is what the reader, or a script, left in a field of a page: a text, a check or the
// options chosen.
type Field struct {
	key fieldKey
	// changed is whether it is otherwise than the markup of its page. The others are kept for
	// their place among those of the same key.
	changed bool
	text    string
	checked bool
	chosen  []option
}

// fieldKey is what a field is found again by in the page fetched anew. Of those with the same
// key the first left is the first filled.
type fieldKey struct{ form, tag, kind, name string }

// option is an option by its place in the select, and by its value where the options changed.
type option struct {
	at    int
	value string
}

// Fields are the fields of the page in their order, nil where all are as its markup has them,
// for Fill to give back what was changed: as in Chrome, none that is a password or hidden, and
// none its page would have remembered nowhere (autocomplete="off"). A password that the page
// shows is none of them either.
func (p *Page) Fields() []Field {
	if p.Doc == nil {
		return nil
	}

	forms := formsNamed{}
	var left []Field
	changed := false
	eachElement(p.Doc.HTML(), func(n *webdom.Node) {
		if !isField(n) {
			return
		}
		form := forms.of(n)
		if !remembered(n, form) || p.Tree != nil && p.Tree.shown[n] {
			return
		}
		field := Field{key: keyOf(n, form)}
		field.changed = p.read(n, &field)
		changed = changed || field.changed
		left = append(left, field)
	})
	if !changed {
		return nil
	}

	return left
}

// Fill gives the fields of the page what was left in them, and tells no one: the page's
// scripts hear neither input nor change.
func (p *Page) Fill(left []Field) {
	if p.Doc == nil || len(left) == 0 {
		return
	}

	forms := formsNamed{}
	waiting := slices.Clone(left)
	eachElement(p.Doc.HTML(), func(n *webdom.Node) {
		if len(waiting) == 0 || !isField(n) {
			return
		}
		form := forms.of(n)
		if !remembered(n, form) {
			return
		}
		key := keyOf(n, form)
		at := slices.IndexFunc(waiting, func(f Field) bool { return f.key == key })
		if at < 0 {
			return
		}
		if waiting[at].changed {
			p.write(n, waiting[at])
		}
		waiting = slices.Delete(waiting, at, at+1)
	})
}

// formsNamed are the forms that fields name by their id (form="…"), each looked for once.
type formsNamed map[string]*ui.Node

// of is the form of n, as dom.FormOf.
func (f formsNamed) of(n *ui.Node) *ui.Node {
	id, named := n.Attr("form")
	if !named {
		return dom.FormOf(n)
	}

	form, known := f[id]
	if !known {
		form = dom.FormOf(n)
		f[id] = form
	}

	return form
}

func isField(n *webdom.Node) bool {
	switch htmlName(n) {
	case webdom.Input, webdom.Select, webdom.Textarea:
		return true
	}

	return false
}

// remembered reports whether what is left in n, a field of form, is given back.
func remembered(n, form *webdom.Node) bool {
	if htmlName(n) == webdom.Input {
		switch kindOf(n) {
		case typePassword, typeHidden, typeFile, typeSubmit, typeReset, typeImage, tagButton:
			return false
		}
	}

	return !forgets(n) && !forgets(form)
}

// noteShown is told that the attribute of that name of n is about to change: a password with a
// text in it that becomes another kind of field shows it.
func (t *Tree) noteShown(n *webdom.Node, attribute string) {
	if attribute != "type" || !webdom.IsHTML(n, webdom.Input) || kindOf(n) != typePassword || t.doc.Value(n) == "" {
		return
	}

	if t.shown == nil {
		t.shown = map[*webdom.Node]bool{}
	}
	t.shown[n] = true
}

func forgets(n *ui.Node) bool {
	if n == nil {
		return false
	}
	said, _ := n.Attr("autocomplete")

	return strings.EqualFold(strings.TrimSpace(said), "off")
}

func keyOf(n, form *ui.Node) fieldKey {
	name, _ := n.Attr("name")
	key := fieldKey{tag: htmlName(n), kind: kindOf(n), name: name}
	if form != nil {
		action, _ := form.Attr("action")
		called, _ := form.Attr("name")
		key.form = "form " + form.ID() + " " + called + " " + action
	}

	return key
}

// read takes what is in n into field, and reports whether it is otherwise than its markup.
func (p *Page) read(n *ui.Node, field *Field) bool {
	switch {
	case field.key.tag == webdom.Select:
		options := optionsOf(n)
		for _, at := range p.Doc.SelectedOptions(n) {
			if at < len(options) {
				field.chosen = append(field.chosen, option{at: at, value: valueOfOption(options[at])})
			}
		}

		return !slices.Equal(p.Doc.SelectedOptions(n), chosenByMarkup(n, options))
	case checks(field.key.kind):
		_, was := n.Attr("checked")
		field.checked = p.Doc.Checked(n)

		return field.checked != was
	case field.key.tag == webdom.Textarea:
		field.text = p.Doc.Value(n)

		return field.text != writtenInside(n)
	default:
		was, _ := n.Attr("value")
		field.text = p.Doc.Value(n)

		return field.text != was
	}
}

func (p *Page) write(n *ui.Node, field Field) {
	switch {
	case field.key.tag == webdom.Select:
		options := optionsOf(n)
		var chosen []int
		for _, was := range field.chosen {
			if at := was.in(options); at >= 0 {
				chosen = append(chosen, at)
			}
		}
		if len(chosen) > 0 || len(field.chosen) == 0 {
			p.Doc.SetSelectedOptions(n, chosen...)
		}
	case checks(field.key.kind):
		p.Doc.SetChecked(n, field.checked)
	default:
		p.Doc.SetValue(n, field.text)
	}
}

// writtenInside is the text of the markup that n holds.
func writtenInside(n *webdom.Node) string {
	var b strings.Builder
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if webdom.KindOf(c) == webdom.KindText {
			b.WriteString(webdom.Text(c))
		}
	}

	return b.String()
}

func checks(kind string) bool { return kind == typeCheckbox || kind == typeRadio }

// in is where the option is among options now, -1 where none has its value.
func (o option) in(options []*webdom.Node) int {
	if o.at < len(options) && valueOfOption(options[o.at]) == o.value {
		return o.at
	}

	return slices.IndexFunc(options, func(n *webdom.Node) bool { return valueOfOption(n) == o.value })
}

// optionsOf are the options of a select, those of its groups among them, as ui counts them.
func optionsOf(selecting *webdom.Node) []*webdom.Node {
	var options []*webdom.Node
	eachElement(selecting, func(n *webdom.Node) {
		if htmlName(n) == tagOption {
			options = append(options, n)
		}
	})

	return options
}

func valueOfOption(n *webdom.Node) string {
	if value, set := lookup(n, "value"); set {
		return value
	}

	return strings.Join(strings.Fields(writtenInside(n)), " ")
}

// chosenByMarkup are the options that the markup of a select chooses, by their places.
func chosenByMarkup(selecting *ui.Node, options []*webdom.Node) []int {
	var chosen []int
	for at, n := range options {
		if _, set := lookup(n, "selected"); set {
			chosen = append(chosen, at)
		}
	}
	if isList(selecting) {
		return chosen
	}
	if len(chosen) > 0 {
		return chosen[len(chosen)-1:]
	}

	return firstEnabled(options)
}

// isList reports whether a select shows its options as a list, of which none need be chosen.
func isList(selecting *ui.Node) bool {
	_, several := selecting.Attr("multiple")
	rows, _ := selecting.Attr("size")
	count, _ := strconv.Atoi(strings.TrimSpace(rows))

	return several || count > 1
}

func firstEnabled(options []*webdom.Node) []int {
	for at, n := range options {
		if _, off := lookup(n, "disabled"); !off {
			return []int{at}
		}
	}

	return nil
}
