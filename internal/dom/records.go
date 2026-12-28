package dom

import (
	"iter"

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
	// prefix is the one a script, or XML, gave the element.
	prefix string
	// ran is whether a script element ran, or never will, and forced whether
	// its async is true while its attribute does not say so.
	ran, forced bool
	// loose is a node out of any tree that a template's document made.
	loose bool
}

// blank reports whether a record says nothing: who keeps a node is known by
// the rest.
func (k nodeRecord) blank() bool {
	k.keeper = nil

	return k == nodeRecord{}
}

// nodeRecords are what a kin knows of its nodes. This map is to go once a node has
// a place for its record (lantervale/ember#1656, piece D).
type nodeRecords map[*webdom.Node]*nodeRecord

// about is what is known of n, a blank record for nothing.
func (s nodeRecords) about(n *webdom.Node) nodeRecord {
	if known := s[n]; known != nil {
		return *known
	}

	return nodeRecord{}
}

// note changes what is known of n, and lets go of a record left blank. A node
// nothing was known of is r's from then on.
func (r *Runtime) note(n *webdom.Node, change func(k *nodeRecord)) {
	known := r.records[n]
	if known == nil {
		known = &nodeRecord{keeper: r}
	}
	was := known.owner
	change(known)
	if known.owner != was {
		r.records.owned(was, -1)
		r.records.owned(known.owner, 1)
	}

	if known.blank() {
		delete(r.records, n)
		return
	}
	r.records[n] = known
}

// owned counts a node that came to a document of a script's, or left it.
func (s nodeRecords) owned(document *webdom.Node, by int) {
	if known := s[document]; known != nil && known.document != nil {
		known.document.nodes += by
	}
}

// drop lets go of all that is known of n.
func (s nodeRecords) drop(n *webdom.Node) {
	owner := s.about(n).owner
	delete(s, n)
	s.owned(owner, -1)
}

// documentOf is what r made n as when it is a document of its own scripts, nil
// for any other node, one of a kin's scripts among them.
func (r *Runtime) documentOf(n *webdom.Node) *made {
	if known := r.records[n]; known != nil && known.keeper == r {
		return known.document
	}

	return nil
}

// ownerOf is the document of r's scripts that n is of, nil for a node of the
// page and for one a kin keeps.
func (r *Runtime) ownerOf(n *webdom.Node) *webdom.Node {
	if known := r.records[n]; known != nil && known.keeper == r {
		return known.owner
	}

	return nil
}

// prefixed notes the prefixes XML gave the elements of what it read.
func (r *Runtime) prefixed(all iter.Seq2[*webdom.Node, string]) {
	for n, prefix := range all {
		r.note(n, func(k *nodeRecord) { k.prefix = prefix })
	}
}

// unnoted lets go of what r alone knew, as it closes and its kin live on: the
// nodes a script of theirs holds keep their records.
func (r *Runtime) unnoted() {
	for n, known := range r.records {
		if known.keeper == r && known.number == 0 {
			r.records.drop(n)
		}
	}
}
