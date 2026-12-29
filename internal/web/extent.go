package web

import "github.com/lantervale/light/internal/webdom"

// extent is how much of a page was read.
type extent struct {
	// last is the last element read of a page that goes on, nil for one that is whole.
	last *webdom.Node
	// most is how many elements it was read up to, 0 where its text ran out first.
	most int
	// told is set once the reader closed what said so.
	told bool
}

// textRanOut notes that the text of the page under root was cut, at maxBytes: what was
// read of it ends before most elements, but where last says that it does not.
func (e *extent) textRanOut(root *webdom.Node) {
	if e.last != nil {
		return
	}

	eachElement(root, func(n *webdom.Node) { e.last = n })
	e.most = 0
}

// lacks reports whether the page's end is missing where it stood: a script may have
// taken away what it would follow.
func (e *extent) lacks(tree *Tree) bool {
	return e.last != nil && (tree == nil || tree.Connected(e.last))
}
