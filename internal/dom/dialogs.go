package dom

import (
	"slices"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// dialogOps are the operations of the page's dialogs (js/42-dialogs.js).
func (r *Runtime) dialogOps() {
	r.ops["setModal"] = r.of(r.setModal)
}

// setModal notes the dialog n shown modal, or no longer, closed or, taken
// from the page, still open as HTML's removing steps leave it: :modal matches
// the dialogs shown modal. ui then shows it modal, above the page, which
// a backdrop covers and which takes neither the pointer nor the focus;
// its closing stays the page's (CallerCloses). Closed by the page's
// script, it is closed in ui at once, its focus trap with it, so the
// focus the script gives back next lands outside the dialog.
func (r *Runtime) setModal(n *webdom.Node, a arguments) (any, error) {
	r.modals = slices.DeleteFunc(r.modals, func(open *webdom.Node) bool { return open == n })
	if !a.flag(1) {
		r.unmodal(n)
		if stillOpen := a.flag(2); stillOpen {
			r.reshow(n)
		}
		return nothing()
	}
	r.modals = append(r.modals, n)
	if shown := r.tree.Make(n); shown != nil {
		r.doc.ShowModal(shown, ui.CallerCloses())
	}
	return nothing()
}

// inert reports whether n takes neither the pointer nor the focus: it, or
// what holds it, has the inert attribute, or it is behind the modal dialog
// opened last.
func (r *Runtime) inert(n *ui.Node) bool {
	var front *ui.Node
	if len(r.modals) > 0 {
		front = r.tree.Node(r.modals[len(r.modals)-1])
	}

	behind := front != nil
	for at := n; at != nil; at = at.Parent() {
		if _, set := at.Attr("inert"); set {
			return true
		}
		if at == front {
			return false
		}
	}
	return behind
}

// unmodal closes in ui the dialog n the page's script closed, when ui
// still has it open.
func (r *Runtime) unmodal(n *webdom.Node) {
	shown := r.tree.Node(n)
	if shown == nil || !r.doc.Open(shown) {
		return
	}
	r.doc.Close(shown, "")
}

// reshow shows in ui, not modal, the dialog n the page's script keeps
// open though it left the top layer.
func (r *Runtime) reshow(n *webdom.Node) {
	shown := r.tree.Node(n)
	if shown == nil {
		return
	}
	r.doc.Show(shown)
}
