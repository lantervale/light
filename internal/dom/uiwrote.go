package dom

import "github.com/lantervale/ember/ui"

// uiWrote tells the page's scripts of an attribute ui wrote on n by itself: its observers, the
// element's own class, and a details' toggle (js/43-details.js).
func (r *Runtime) uiWrote(n *ui.Node, name, was string, had bool) {
	r.whenFree(func() {
		var before any
		if had {
			before = was
		}

		r.enter("uiWrote", r.ref(n), name, before)
	})
}
