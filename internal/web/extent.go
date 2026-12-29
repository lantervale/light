package web

import "github.com/lantervale/light/internal/webdom"

// extent is how much of a page was read.
type extent struct {
	// last is the last element read of a page that goes on, nil for one that is whole.
	last *webdom.Node
	// most is how many elements it was read up to.
	most int
	// told is set once the reader closed what said so.
	told bool
}

// lacks reports whether the page's end is missing where it stood: a script may have
// taken away what it would follow.
func (e *extent) lacks(tree *Tree) bool {
	return e.last != nil && (tree == nil || tree.Connected(e.last))
}
