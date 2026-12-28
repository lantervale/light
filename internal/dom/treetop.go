package dom

import "github.com/lantervale/light/internal/webdom"

// treeTop is the root of the tree a node is in: the page's document, a
// document a script made, a fragment, or the node itself when nothing
// holds it.
func (r *Runtime) treeTop(n *webdom.Node, _ arguments) (any, error) {
	for webdom.Parent(n) != nil {
		n = webdom.Parent(n)
	}
	if n == r.tree.Root() {
		return r.pageOr(nil, "document"), nil
	}
	return r.ref(n), nil
}
