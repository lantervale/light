package dom

import (
	"github.com/lantervale/light/internal/webdom"
)

// nodeRecord is what light knows of a node besides what the page says of it. The
// documents of a kin share the records, as they share the nodes: a node that
// moves from one to another takes its own along.
type nodeRecord struct {
	// number is the one scripts know the node by, 0 for a node none holds: a
	// text's is negative, any other's positive, a CDATA section's among them.
	number int
	// keeper is the document whose tree the node is among, or whose nodes out
	// of any tree. It does every operation on the node.
	keeper *Runtime
	// document is what a script made the node as, nil for one that is no
	// document of a script's, and owner the document of a script's it is of,
	// nil for a node of the page (documents.go).
	document *made
	owner    *webdom.Node
	// ran is whether a script element ran, or never will, and forced whether
	// its async is true while its attribute does not say so.
	ran, forced bool
	// nonce is the one a script gave the script element, nil while its attribute says it.
	nonce *string
	// loose is a node out of any tree that a template's document made.
	loose bool
	// byHand is whether a script or the reader chose the option it is, or let go of it: its
	// selected attribute says no more then whether it is chosen (options.go). So it is with the
	// checked attribute of an input (ticks.go).
	byHand bool
	// ticked is whether an input that shows nothing of it is ticked (ticks.go).
	ticked bool
	// undecided is whether a script said of the input it is that it shows neither state
	// (undecided.go).
	undecided bool
	// pictured is whether an img told of its picture, or will once ui has it (images.go).
	pictured bool
}

// blank reports whether a record says nothing: who keeps a node is known by
// the rest.
func (k nodeRecord) blank() bool {
	k.keeper = nil

	return k == nodeRecord{}
}

// recordOn is the record kept on n, nil for nothing known.
func recordOn(n *webdom.Node) *nodeRecord {
	known, _ := webdom.RecordOf(n).(*nodeRecord)

	return known
}

// about is what is known of n, a blank record for nothing.
func about(n *webdom.Node) nodeRecord {
	if n == nil {
		return nodeRecord{}
	}
	if known := recordOn(n); known != nil {
		return *known
	}

	return nodeRecord{}
}

// note changes what is known of n, and lets go of a record left blank. A node
// nothing was known of is r's from then on.
func (r *Runtime) note(n *webdom.Node, change func(k *nodeRecord)) {
	known := recordOn(n)
	fresh := known == nil
	if fresh {
		known = &nodeRecord{keeper: r}
	}
	was := known.owner
	change(known)
	if known.owner != was {
		owned(was, -1)
		owned(known.owner, 1)
	}

	switch blank := known.blank(); {
	case blank && !fresh:
		webdom.SetRecord(n, nil)
	case !blank && fresh:
		webdom.SetRecord(n, known)
	}
}

// owned counts a node that came to a document of a script's, or left it.
func owned(document *webdom.Node, by int) {
	if document == nil {
		return
	}
	if known := recordOn(document); known != nil && known.document != nil {
		known.document.nodes += by
	}
}

// drop lets go of all that is known of n.
func drop(n *webdom.Node) {
	owner := about(n).owner
	webdom.SetRecord(n, nil)
	owned(owner, -1)
}

// documentOf is what r made n as when it is a document of its own scripts, nil
// for any other node, one of a kin's scripts among them.
func (r *Runtime) documentOf(n *webdom.Node) *made {
	if known := recordOn(n); known != nil && known.keeper == r {
		return known.document
	}

	return nil
}

// ownerOf is the document of r's scripts that n is of, nil for a node of the
// page and for one a kin keeps.
func (r *Runtime) ownerOf(n *webdom.Node) *webdom.Node {
	if known := recordOn(n); known != nil && known.keeper == r {
		return known.owner
	}

	return nil
}

// unnoted lets go of what r alone knew, as it closes and its kin live on: the
// nodes a script of theirs holds keep their records, those beside them in their trees
// do not.
func (r *Runtime) unnoted() {
	tops := map[*webdom.Node]bool{r.tree.Root(): true}
	for _, n := range r.nodes {
		if about(n).keeper == r {
			tops[r.outermost(n)] = true
		}
	}

	for top := range tops {
		r.each(top, func(n *webdom.Node) {
			if known := about(n); known.keeper == r && known.number == 0 {
				drop(n)
			}
		})
	}
}
