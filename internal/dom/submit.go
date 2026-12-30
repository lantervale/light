package dom

import (
	"encoding/json"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
)

// send sends form as the user asked, once the page's scripts heard what
// it sends.
func (r *Runtime) send(form, submitter *ui.Node) {
	if !r.sends("", true) {
		return
	}

	of := r.nodeOf(form)
	if r.closed || of == nil {
		if err := r.tree.Send(form, submitter); err != nil {
			r.unsent(err)
		}
		return
	}

	pressed := 0
	if submitter != nil {
		pressed = r.refOf(submitter)
	}
	r.whenFree(func() { r.enter("sendForm", r.ref(of), pressed) })
}

func (r *Runtime) unsent(err error) {
	r.say("warn", "A form was not sent: "+err.Error()+".", "")
}

// closesDialogs reports whether a form of the page may close its dialog, and tells the page where its
// frame allows it no forms.
func (r *Runtime) closesDialogs(_ arguments) (any, error) {
	if err := r.tree.ClosesDialogs(); err != nil {
		r.unsent(err)
		return false, nil
	}

	return true, nil
}

// row is an entry of a form as the page's scripts leave it: a text, or a
// file whose bytes come beside.
type row struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	File  *struct {
		Name string `json:"name"`
		Type string `json:"type"`
		Size int    `json:"size"`
	} `json:"file"`
}

// entriesOf reads what a form sends: its rows, and the bytes of all its
// files one after the other.
func entriesOf(rows string, files []byte) ([]web.Entry, error) {
	var read []row
	if err := json.Unmarshal([]byte(rows), &read); err != nil {
		return nil, err
	}

	entries := make([]web.Entry, 0, len(read))
	for _, row := range read {
		entry := web.Entry{Name: row.Name, Value: row.Value}
		if row.File != nil {
			size := min(max(row.File.Size, 0), len(files))
			body := append([]byte(nil), files[:size]...)
			files = files[size:]
			entry.File = &web.File{Name: row.File.Name, Type: row.File.Type, Body: body}
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// submitForm sends a form with what its page's scripts say it sends. One
// its reader sent goes as Send has it. One a script sent has the tab
// open where it leads, or sent there with what a POST carries, unless
// its target opens it in a window of its own. What was held of the form
// is dropped for it, and it is held itself while its button is clicked.
func (r *Runtime) submitForm(form *ui.Node, a arguments) (any, error) {
	var submitter *ui.Node
	if pressed := r.nodes[int(a.number(1))]; pressed != nil {
		submitter = r.tree.Make(pressed)
	}

	files, _ := a[3].([]byte)
	entries, err := entriesOf(a.text(2), files)
	if err != nil {
		return nil, err
	}

	delete(r.heldForms, form)
	if byReader := a.flag(4); byReader {
		if unsent := r.tree.SendEntries(form, submitter, entries); unsent != nil {
			r.unsent(unsent)
		}
		return nothing()
	}

	sent, err := r.tree.Submission(form, submitter, entries)
	if err != nil {
		r.unsent(err)
		return nothing()
	}

	if holds := a.flag(5); !holds {
		r.depart(sent)
		return nothing()
	}
	if r.heldForms == nil {
		r.heldForms = map[*ui.Node]web.Submission{}
	}
	r.heldForms[form] = sent
	return nothing()
}

// sendHeld sends what was held of form, if anything still is.
func (r *Runtime) sendHeld(form *ui.Node, _ arguments) (any, error) {
	sent, held := r.heldForms[form]
	delete(r.heldForms, form)

	if held {
		r.depart(sent)
	}
	return nothing()
}

// depart has the tab, or the window the form aims at, go where sent
// leads.
func (r *Runtime) depart(sent web.Submission) {
	switch {
	case !r.sends(sent.Address, true):
	case r.host.Aimed != nil && r.host.Aimed(sent):
	case sent.Form != nil && r.host.Post != nil:
		r.host.Post(sent)
	case sent.Form == nil && r.host.Navigate != nil:
		r.host.Navigate(sent.Address, false)
	}
}

// formCharset is the encoding form is sent in.
func (r *Runtime) formCharset(form *ui.Node, _ arguments) (any, error) {
	return r.tree.Charset(form), nil
}
