package web

import (
	"errors"
	"iter"
	"net/url"
	"strconv"
	"strings"

	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/identity"

	"github.com/lantervale/light/internal/webdom"
)

const (
	tagForm, tagInput, tagButton = "form", "input", "button"
	tagSelect, tagTextarea       = "select", "textarea"
	typeSubmit                   = "submit"
	typeReset                    = "reset"
	typeImage                    = "image"
)

// methodDialog is the method of a form that closes the dialog it is in.
const methodDialog = "dialog"

// Why a form goes nowhere.
var (
	// ErrDialog is a form that closes the dialog it is in.
	ErrDialog = errors.New("its method is dialog")
	// ErrNoAddress is a form whose action is not of the web.
	ErrNoAddress = errors.New("its action is no http or https address")
)

// SandboxedError is a form of a frame whose sandbox allows no form.
type SandboxedError struct {
	// Address is where the form would have gone.
	Address string
}

// Error is the refusal as Chrome's console words it.
func (e *SandboxedError) Error() string {
	return "Blocked form submission to '" + e.Address + "' because the form's frame is sandboxed and the " +
		"'allow-forms' permission is not set."
}

// The types a form's fields are written in.
const (
	urlencoded = "application/x-www-form-urlencoded"
	multipart  = "multipart/form-data"
	plainText  = "text/plain"
)

// Submission is a form as it is sent: where it goes and, with a POST,
// what it carries.
type Submission struct {
	Address string
	// Form is what a POST carries, nil for a GET, whose fields are in
	// its address.
	Form *fetch.Form
	// Referrer is the address a POST says it comes from.
	Referrer string
	// Target is where the form says its answer shows, "" for where the
	// form is.
	Target string
}

// submits makes control, a button or an input that submits, the
// submitter of its form when clicked, for ui submits the form next and
// sent sends it. The page's scripts, when they run, are asked in its place
// (Tree.Submit) and hear Enter in a field themselves (Tree.Heard).
func submits(control *ui.Node) {
	ui.OnClick(func() {
		b := builderOf(control)
		form := SubmittedBy(control)
		switch {
		case form == nil:
		case b.scripted():
			b.tree.Submit(form, control)
		default:
			b.pressed = control
		}
	}).Apply(control)
}

// sent has form sent once ui submitted it: by a click on its submit
// button, Enter in its field, the button or the form alone as HTML's
// implicit submission has it, once its fields are valid.
func sent(form *ui.Node) {
	ui.OnSubmit(func() {
		b := builderOf(form)
		submitter := b.pressed
		b.pressed = nil
		if b.scripted() {
			return
		}
		if submitter != nil && dom.FormOf(submitter) != form {
			submitter = nil
		}
		b.sendOrSay(form, submitter)
	}).Apply(form)
}

// scripted reports whether the page's scripts send its forms.
func (b *builder) scripted() bool { return b.tree != nil && b.tree.Submit != nil }

// sendOrSay sends form, and has the page's links told of one that is
// not sent.
func (b *builder) sendOrSay(form, submitter *ui.Node) {
	if err := b.send(form, submitter); err != nil && b.links.Unsent != nil {
		b.links.Unsent(err)
	}
}

// Send sends form as a browser does, submitter the button that was
// pressed for it, nil for none: the tab opens the address it makes, or
// is sent there with what a POST carries.
func (t *Tree) Send(form, submitter *ui.Node) error { return t.b.send(form, submitter) }

// SendEntries is Send with entries for what the form sends: the page's
// scripts had their say in them.
func (t *Tree) SendEntries(form, submitter *ui.Node, entries []Entry) error {
	return t.b.sendEntries(form, submitter, entries)
}

// Submission is what SendEntries sends, for a script that sends the form
// itself: an error where SendEntries would send nothing.
func (t *Tree) Submission(form, submitter *ui.Node, entries []Entry) (Submission, error) {
	sent, err := t.b.submissionOf(form, submitter, entries)
	if f := t.b.framed(); err == nil && f != nil && f.NoForms {
		return sent, &SandboxedError{Address: sent.Address}
	}
	return sent, err
}

// EnterSends is the button Enter in a field of form presses, nil for a form
// without one that submits, and whether it sends the form: not when that
// button is disabled, nor without a button when the form has several fields
// Enter could send it from.
func EnterSends(form *ui.Node) (*ui.Node, bool) {
	fields := 0
	for n := range pageOf(form) {
		switch {
		case n.IsText() || dom.FormOf(n) != form:
		case submitting(n):
			return n, !disabled(n)
		case submitsImplicitly(n):
			fields++
		}
	}

	return nil, fields <= 1
}

func (b *builder) send(form, submitter *ui.Node) error {
	if stated(form, submitter, "method") == methodDialog {
		return b.closeDialogOf(form, submitter)
	}

	return b.sendEntries(form, submitter, b.entries(form, submitter))
}

// closeDialogOf closes the dialog that form is in, with what submitter says as its return value.
func (b *builder) closeDialogOf(form, submitter *ui.Node) error {
	if err := b.closesDialogs(); err != nil {
		return err
	}

	value := ""
	if submitter != nil {
		value, _ = submitter.Attr("value")
	}
	for at := form.Parent(); at != nil; at = at.Parent() {
		if htmlName(at) != "dialog" {
			continue
		}
		if b.doc.Open(at) {
			b.doc.Close(at, value)
		}

		return nil
	}

	return nil
}

// ClosesDialogs is why a form of the page may not close its dialog, nil where it may.
func (t *Tree) ClosesDialogs() error { return t.b.closesDialogs() }

func (b *builder) closesDialogs() error {
	if f := b.framed(); f != nil && f.NoForms {
		return &SandboxedError{}
	}

	return nil
}

func (b *builder) sendEntries(form, submitter *ui.Node, entries []Entry) error {
	sent, err := b.submissionOf(form, submitter, entries)
	switch f := b.framed(); {
	case err != nil:
		return err
	case f != nil && f.NoForms:
		return &SandboxedError{Address: sent.Address}
	case sent.Form != nil && b.links.Post != nil:
		b.links.Post(sent)
	case sent.Form == nil:
		b.open(sent.Address, sent.Target)
	}
	return nil
}

// SubmittedBy is the form a click on control sends, nil for a control
// that sends none: a button or an input that submits, enabled, of a form.
func SubmittedBy(control *ui.Node) *ui.Node {
	if control.IsText() || !submitting(control) || disabled(control) {
		return nil
	}

	return dom.FormOf(control)
}

// submitting reports whether control is a button or an input that submits,
// disabled or not.
func submitting(control *ui.Node) bool {
	kind := kindOf(control)
	switch control.TagName() {
	case tagButton:
		return kind == typeSubmit || kind != tagButton && kind != typeReset && !commands(control)
	case tagInput:
		return kind == typeSubmit || kind == typeImage
	}

	return false
}

// disabled reports whether control is disabled: by its own attribute, or by
// a fieldset it is in, but in the fieldset's first legend.
func disabled(control *ui.Node) bool {
	if _, own := control.Attr("disabled"); own {
		return true
	}
	for in, at := control, control.Parent(); at != nil; in, at = at, at.Parent() {
		if at.TagName() != "fieldset" {
			continue
		}
		if _, off := at.Attr("disabled"); off && in != firstLegend(at) {
			return true
		}
	}

	return false
}

// TakesFocus reports whether n is one of the elements that take the focus: a control that is not
// disabled, a link, the summary of a details, or one that asks to by its tabindex. None does in an
// inert part of the page, nor one that contenteditable alone makes a field, as ember types in none.
func TakesFocus(n *ui.Node) bool {
	if disabled(n) || isInert(n) {
		return false
	}
	if index, asks := n.Attr("tabindex"); asks {
		if _, err := strconv.Atoi(strings.TrimSpace(index)); err == nil {
			return true
		}
	}

	switch htmlName(n) {
	case webdom.Button, webdom.Select, webdom.Textarea:
		return true
	case webdom.Input:
		return kindOf(n) != typeHidden
	case webdom.A:
		_, links := n.Attr("href")

		return links
	case webdom.Summary:
		return opensDetails(n)
	}

	return false
}

func isInert(n *ui.Node) bool {
	for at := n; at != nil; at = at.Parent() {
		if _, inert := at.Attr("inert"); inert {
			return true
		}
	}

	return false
}

// opensDetails reports whether a summary is the first of a details, the one that opens it.
func opensDetails(summary *ui.Node) bool {
	details := summary.Parent()
	if details == nil || htmlName(details) != "details" {
		return false
	}

	for _, held := range details.Children() {
		if !held.IsText() && htmlName(held) == webdom.Summary {
			return held == summary
		}
	}

	return false
}

func firstLegend(fieldset *ui.Node) *ui.Node {
	for _, held := range fieldset.Children() {
		if !held.IsText() && held.TagName() == "legend" {
			return held
		}
	}

	return nil
}

// commands reports whether button has a command to give, so that it
// sends its form only when its type says so.
func commands(button *ui.Node) bool {
	_, command := button.Attr("command")
	_, target := button.Attr("commandfor")
	return command || target
}

// submitsImplicitly reports whether Enter in field submits its form, as
// HTML's implicit submission has a one-line text field do: an input is one
// under any type but those of the other controls, one HTML does not know
// included.
func submitsImplicitly(field *ui.Node) bool {
	if field.TagName() != tagInput {
		return false
	}
	switch kindOf(field) {
	case tagButton, "checkbox", "color", "file", "hidden", typeImage, "radio", "range", typeReset, typeSubmit:
		return false
	}

	return true
}

// Kind is the kind of control a type names.
func Kind(of string) string { return strings.ToLower(strings.TrimSpace(of)) }

func kindOf(control *ui.Node) string {
	kind, _ := control.Attr("type")
	return Kind(kind)
}

// pageOf goes through all that is in one page with n, from what the page hangs from down.
func pageOf(n *ui.Node) iter.Seq[*ui.Node] {
	top := n
	for top.Parent() != nil {
		top = top.Parent()
	}

	return func(yield func(*ui.Node) bool) {
		if !yield(top) {
			return
		}

		for inside := range top.Descendants() {
			if !yield(inside) {
				return
			}
		}
	}
}

// stated is what the form says of how it is sent under name, which its
// submitter says for it under "form"+name when it does.
func stated(form, submitter *ui.Node, name string) string {
	value, _ := form.Attr(name)
	if submitter != nil {
		if own, says := submitter.Attr("form" + name); says {
			value = own
		}
	}
	return strings.ToLower(strings.TrimSpace(value))
}

// submission is how a form is sent: to its action, from the page's
// address, with the names and values of its controls in the page's
// encoding, as the address's query for a GET and as what a POST carries
// for one, in the type the form asks for.
func (b *builder) submission(form, submitter *ui.Node) (Submission, error) {
	return b.submissionOf(form, submitter, b.entries(form, submitter))
}

// submissionOf is submission with entries for what the form sends.
func (b *builder) submissionOf(form, submitter *ui.Node, entries []Entry) (Submission, error) {
	method, kind := stated(form, submitter, "method"), stated(form, submitter, "enctype")
	if method == methodDialog {
		return Submission{}, ErrDialog
	}
	action, _ := form.Attr("action")
	if submitter != nil {
		if own, says := submitter.Attr("formaction"); says {
			action = own
		}
	}
	from := b.reads()
	if strings.TrimSpace(action) == "" {
		from = b.base
	}
	to, err := url.Parse(b.resolveFrom(from, action))
	if err != nil || to.Host == "" {
		return Submission{}, ErrNoAddress
	}
	target, _ := form.Attr("target")
	if submitter != nil {
		if own, says := submitter.Attr("formtarget"); says {
			target = own
		}
	}
	writes := b.writerOf(form)
	if method != "post" {
		to.RawQuery = writes.query(entries)
		to.ForceQuery = true
		return Submission{Address: to.String(), Target: target}, nil
	}

	sent := writes.form(kind, entries)
	sent.Origin = b.origin()

	return Submission{Address: to.String(), Form: sent, Referrer: identity.Referrer(b.base, to), Target: target}, nil
}

// origin is the origin a form of the page says it is sent from.
func (b *builder) origin() string {
	if f := b.framed(); f != nil && f.Opaque {
		return "null"
	}
	return b.base.Scheme + "://" + b.base.Host
}

// framed is the frame the page is built for, nil for a tab's own.
func (b *builder) framed() *Frame {
	if b.loader == nil {
		return nil
	}
	return b.loader.Frame
}

// entries are the names and values a form sends, in the page's order:
// those of its controls that have a name and are not disabled, a box
// only when checked, a button only when it is the submitter, a file
// field with no file.
func (b *builder) entries(form, submitter *ui.Node) []Entry {
	var out []Entry
	doc := b.doc
	for n := range pageOf(form) {
		if n.IsText() || n == form {
			continue
		}
		name, _ := n.Attr("name")
		_, disabled := n.Attr("disabled")
		tag := n.TagName()
		if name == "" || disabled || (tag != tagButton && tag != tagInput && tag != tagSelect && tag != tagTextarea) ||
			dom.FormOf(n) != form {
			continue
		}
		value, _ := n.Attr("value")
		switch {
		case tag == tagButton && n == submitter:
			out = append(out, Entry{Name: name, Value: value})
		case tag == tagSelect:
			out = append(out, Entry{Name: name, Value: doc.Value(n)})
		case tag == tagTextarea:
			out = append(out, Entry{Name: name, Value: doc.Value(n)})
		case tag == tagInput:
			switch kindOf(n) {
			case typeSubmit, typeImage:
				if n == submitter {
					out = append(out, Entry{Name: name, Value: value})
				}
			case tagButton, typeReset:
			case "file":
				out = append(out, Entry{Name: name, File: &File{}})
			case "hidden":
				out = append(out, Entry{Name: name, Value: value})
			case "checkbox", "radio":
				if doc.Checked(n) {
					if _, set := n.Attr("value"); !set {
						value = "on"
					}
					out = append(out, Entry{Name: name, Value: value})
				}
			default:
				out = append(out, Entry{Name: name, Value: doc.Value(n)})
			}
		}
	}
	return out
}
