package dom

import "github.com/lantervale/light/internal/webdom"

// indeterminate answers whether a script said of an input that it shows neither ticked nor not, as
// the box above a list of which some are chosen. An input of any type keeps it, and a checkbox shows
// it.
func (r *Runtime) indeterminate(n *webdom.Node, _ arguments) (any, error) {
	return about(n).undecided, nil
}

func (r *Runtime) setIndeterminate(n *webdom.Node, a arguments) (any, error) {
	on := a.flag(1)
	if about(n).undecided != on {
		r.note(n, func(k *nodeRecord) { k.undecided = on })
		r.showIndeterminate(n)
	}

	return nothing()
}

// staysIndeterminate has the box n show it again after a change that ui takes for its end: in a
// browser only a click ends it, or a script.
func (r *Runtime) staysIndeterminate(n *webdom.Node) {
	if about(n).undecided {
		r.showIndeterminate(n)
	}
}

func (r *Runtime) showIndeterminate(n *webdom.Node) {
	if u := r.tree.Node(n); u != nil {
		r.doc.SetIndeterminate(u, about(n).undecided)
	}
}

// showsNeither reports whether n is a checkbox that shows neither ticked nor not.
func showsNeither(n *webdom.Node) bool {
	return about(n).undecided && inputOf(n, checkbox)
}
