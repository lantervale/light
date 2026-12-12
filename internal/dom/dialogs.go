package dom

import (
	"github.com/lantervale/ember/ui"
	"golang.org/x/net/html"
)

// dialogOps are the operations of the page's dialogs (js/42-dialogs.js).
func (r *Runtime) dialogOps() {
	r.modals = map[*html.Node]bool{}
	r.ops["setModal"] = r.of(r.setModal)
}

// setModal notes the dialog n shown modal, or no longer: :modal matches
// the dialogs shown modal. ui then shows it modal, above the page, which
// a backdrop covers and which takes neither the pointer nor the focus;
// its closing stays the page's (CallerCloses), the open attribute the
// page's script takes off closing it in ui too.
func (r *Runtime) setModal(n *html.Node, a arguments) (any, error) {
	if !a.flag(1) {
		delete(r.modals, n)
		return nothing()
	}
	r.modals[n] = true
	if shown := r.tree.Make(n); shown != nil {
		r.doc.ShowModal(shown, ui.CallerCloses())
	}
	return nothing()
}
