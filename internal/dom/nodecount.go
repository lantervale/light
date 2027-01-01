package dom

import (
	"fmt"

	"github.com/lantervale/light/internal/webdom"
)

const (
	// maxNodes is how many nodes a page's scripts may add to those it came with.
	maxNodes = 500_000
	// recountEvery is the least a page makes between two counts of the nodes it holds: near the
	// limit, each node made would have them all counted.
	recountEvery = maxNodes / 20
)

var errTooManyNodes = fmt.Errorf("light: the page's scripts hold more than %d nodes", maxNodes)

// nodeCount holds a page to its number of nodes.
//
// Nodes are counted as they are made, which costs nothing. Those the page still holds are counted
// one by one after a sweep, and once that count is past what is allowed; it goes on from there.
type nodeCount struct {
	// own is how many nodes the page came with.
	own int
	// made is how many there were at the last count, and those made since.
	made int
	// counted is what made was at the last count after a sweep.
	counted int
	// allowed is how far made may go before the next count.
	allowed int
	// full says that the last count was past the limit: nothing more is made until a sweep.
	full bool
}

// added is how many nodes there are beside those the page came with, or a few more.
func (c *nodeCount) added() int { return max(c.made-c.own, 0) }

// crowded reports whether the page is far on its way to the limit, or past it, with what it may
// have dropped since the last count: its engine does not hurry to collect that by itself.
func (c *nodeCount) crowded() bool {
	return c.full || c.added() > maxNodes/2 && c.made-c.counted > recountEvery
}

// startCount counts the nodes the page came with.
func (r *Runtime) startCount() {
	own := r.nodesIn(r.tree.Root())
	r.count = nodeCount{own: own, made: own, allowed: own + maxNodes}
}

// makes counts n nodes about to be made, or just made and in nothing yet, and refuses them when
// the page would hold too many.
func (r *Runtime) makes(n int) error {
	if r.count.full {
		return errTooManyNodes
	}
	r.count.made += n
	if r.count.made <= r.count.allowed {
		return nil
	}

	held := r.holds() + n
	limit := r.count.own + maxNodes
	if held > limit {
		r.count.full = true

		return errTooManyNodes
	}

	r.count.made = held
	r.count.allowed = max(limit, held+recountEvery)

	return nil
}

// recount counts again what the page holds, after a sweep: a page that added few is left alone.
func (r *Runtime) recount() {
	if !r.count.full && r.count.added() < recountEvery {
		return
	}

	r.count.made = r.holds()
	r.count.counted = r.count.made
	r.count.allowed = r.count.own + maxNodes
	r.count.full = false
}

// holds is how many nodes there are in the page, and in the trees out of it that a script holds a
// node of.
func (r *Runtime) holds() int {
	tops := map[*webdom.Node]bool{r.tree.Root(): true}
	for _, n := range r.nodes {
		if r.keeper(n) == r {
			tops[r.outermost(n)] = true
		}
	}

	held := 0
	for top := range tops {
		held += r.nodesIn(top)
	}

	return held
}

// nodesIn is how many nodes n is, with what is under it and what its templates hold.
func (r *Runtime) nodesIn(n *webdom.Node) int {
	size := 0
	r.each(n, func(*webdom.Node) { size++ })

	return size
}

// nodesInAll is how many nodes are in all of nodes.
func (r *Runtime) nodesInAll(nodes []*webdom.Node) int {
	size := 0
	for _, n := range nodes {
		size += r.nodesIn(n)
	}

	return size
}

// nodesInCopy is how many nodes a copy of n is, of what it holds too when deep.
func (r *Runtime) nodesInCopy(n *webdom.Node, deep bool) int {
	if !deep {
		return 1
	}

	return r.nodesIn(n)
}
