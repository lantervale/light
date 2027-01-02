package dom

import (
	"slices"
	"time"
)

const (
	// sweepEvery is how often the nodes scripts let go of are forgotten, at most.
	sweepEvery = 2 * time.Second
	// sweepShare is the most of the time that sweeps take: one part in so many.
	sweepShare = 20
	// sweepsKnown is how many of the last sweeps tell what one costs. The best of them does: a
	// machine that is busy, or a collection of the engine's, only ever makes one longer.
	sweepsKnown = 4
	// sweepRest is the least the wait is after a sweep, whatever held it: so many times its
	// length. No page can have sweeps take more than a third of the time.
	sweepRest = 2
	// sweepAtMost ends a sweep: it calls what a page may have replaced by a function that
	// never returns. What it had no time for is the next one's.
	sweepAtMost = 5 * time.Second
	// nodeWeight is what a node costs in Go, about, that a script has an object for: itself,
	// what it holds that no script asked for, and what is drawn of both.
	nodeWeight = 4 << 10
	// weighEvery is how many nodes more or less the engine is told of at once.
	weighEvery = 256
)

// sweepPace says how long to wait after a sweep, by what the last ones cost for each node.
type sweepPace struct {
	costs [sweepsKnown]time.Duration
	// cut says which of them ran to their limit (sweepAtMost).
	cut  [sweepsKnown]bool
	made int
}

// wait is how long to leave the page alone after a sweep that went through so many nodes. The
// first one alone tells nothing: it may have been held up.
//
// One that ran to its limit may have been held up too. Two of the last ones are the page's doing,
// whatever the others cost: the wait is by the last one then.
func (p *sweepPace) wait(took time.Duration, nodes int) time.Duration {
	nodes = max(nodes, 1)
	at := p.made % sweepsKnown
	p.costs[at] = took / time.Duration(nodes)
	p.cut[at] = took >= sweepAtMost
	p.made++
	if p.cutOften() {
		return max(sweepEvery, took*sweepShare)
	}
	if p.made == 1 {
		return sweepEvery
	}

	known := p.costs[:min(p.made, sweepsKnown)]
	work := slices.Min(known) * time.Duration(nodes)

	return max(sweepEvery, work*sweepShare, took*sweepRest)
}

func (p *sweepPace) cutOften() bool {
	const often = 2
	count := 0
	for _, cut := range p.cut {
		if cut {
			count++
		}
	}

	return count >= often
}

// sweep forgets the nodes that scripts let go of. It is light's own work, and none of
// the time a script may run: the more a page dropped, the longer it takes.
func (r *Runtime) sweep() {
	nodes := len(r.nodes)
	began := time.Now()
	if r.count.crowded() {
		r.ctx.Collect()
	}
	r.ctx.Allowed(sweepAtMost, func() { r.enter("sweep") })
	r.recount()

	took := time.Since(began)
	r.sweepAt = time.Now().Add(r.pace.wait(took, nodes))
}

// weigh tells the engine how much memory stands behind its objects of nodes. It sees
// those alone, which are small, and would leave a hundred thousand dropped nodes waiting:
// those of markup hang on one object.
func (r *Runtime) weigh() {
	nodes := max(len(r.nodes), r.count.added())
	change := nodes - r.weighed
	if max(change, -change) < weighEvery {
		return
	}

	r.weighed = nodes
	r.ctx.Outside(int64(r.weighed) * nodeWeight)
}

// reweigh has each of documents tell the engine again at its next frame: one of their kin
// closed, and took nodes along that they told of too.
func reweigh(documents []*Runtime) {
	for _, r := range documents {
		r.weighed = -weighEvery
	}
}
