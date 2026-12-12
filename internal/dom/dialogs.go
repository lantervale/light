package dom

import "golang.org/x/net/html"

// dialogOps are the operations of the page's dialogs (js/42-dialogs.js).
func (r *Runtime) dialogOps() {
	r.modals = map[*html.Node]bool{}
	r.ops["setModal"] = r.of(r.setModal)
}

// setModal notes the dialog n shown modal, or no longer: :modal matches
// the dialogs shown modal.
func (r *Runtime) setModal(n *html.Node, a arguments) (any, error) {
	if a.flag(1) {
		r.modals[n] = true
	} else {
		delete(r.modals, n)
	}
	return nothing()
}
