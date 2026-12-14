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

// setModal notes the dialog n shown modal, or no longer, closed or, taken
// from the page, still open as HTML's removing steps leave it: :modal matches
// the dialogs shown modal. ui then shows it modal, above the page, which
// a backdrop covers and which takes neither the pointer nor the focus;
// its closing stays the page's (CallerCloses). Closed by the page's
// script, it is closed in ui at once, its focus trap with it, so the
// focus the script gives back next lands outside the dialog.
func (r *Runtime) setModal(n *html.Node, a arguments) (any, error) {
	if !a.flag(1) {
		delete(r.modals, n)
		r.unmodal(n)
		if stillOpen := a.flag(2); stillOpen {
			r.reshow(n)
		}
		return nothing()
	}
	r.modals[n] = true
	if shown := r.tree.Make(n); shown != nil {
		r.doc.ShowModal(shown, ui.CallerCloses())
	}
	return nothing()
}

// unmodal closes in ui the dialog n the page's script closed, when ui
// still has it open.
func (r *Runtime) unmodal(n *html.Node) {
	shown := r.tree.Node(n)
	if shown == nil || !r.doc.Open(shown) {
		return
	}
	r.doc.Close(shown, "")
}

// reshow shows in ui, not modal, the dialog n the page's script keeps
// open though it left the top layer.
func (r *Runtime) reshow(n *html.Node) {
	shown := r.tree.Node(n)
	if shown == nil {
		return
	}
	r.doc.Show(shown)
}
