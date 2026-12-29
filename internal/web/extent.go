package web

import "github.com/lantervale/light/internal/webdom"

// extent is how much of a page is built.
type extent struct {
	// cut is set while the page has elements left out, and told once the
	// reader closed what said so.
	cut, told bool
	// in is the element whose child was the first left out, of tree, nil
	// for a page without scripts, and seen the changes of the tree cut
	// was last found after.
	in   *webdom.Node
	tree *Tree
	seen int
}

// stopped is told that the page is built up to a child of in.
func (e *extent) stopped(in *webdom.Node, tree *Tree) {
	e.cut = true
	e.in, e.tree, e.seen = in, tree, -1
}

// lacks reports whether elements of the page are left out still: a script
// may have taken them out of it.
func (e *extent) lacks() bool {
	if !e.cut || e.tree == nil || e.seen == e.tree.changes {
		return e.cut
	}

	e.seen = e.tree.changes
	e.cut = e.tree.Connected(e.in)
	if !e.cut {
		e.in = nil
	}

	return e.cut
}
