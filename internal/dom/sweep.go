package dom

import "time"

const (
	// sweepEvery is how often the nodes scripts let go of are forgotten, at most.
	sweepEvery = 2 * time.Second
	// sweepShare is the most of the time that sweeps take: one part in so many.
	sweepShare = 20
	// sweepAtMost ends a sweep: it calls what a page may have replaced by a function that
	// never returns. What it had no time for is the next one's.
	sweepAtMost = 5 * time.Second
	// nodeWeight is what a node costs in Go, about, that a script has an object for: itself,
	// what it holds that no script asked for, and what is drawn of both.
	nodeWeight = 4 << 10
	// weighEvery is how many nodes more or less the engine is told of at once.
	weighEvery = 256
)

// sweep forgets the nodes that scripts let go of. It is light's own work, and none of
// the time a script may run: the more a page dropped, the longer it takes.
func (r *Runtime) sweep() {
	began := time.Now()
	r.ctx.Allowed(sweepAtMost, func() { r.enter("sweep") })

	took := time.Since(began)
	r.sweepAt = time.Now().Add(max(sweepEvery, took*sweepShare))
}

// weigh tells the engine how much memory stands behind its objects of nodes. It sees
// those alone, which are small, and would leave a hundred thousand dropped nodes waiting.
func (r *Runtime) weigh() {
	change := len(r.nodes) - r.weighed
	if max(change, -change) < weighEvery {
		return
	}

	r.weighed = len(r.nodes)
	r.ctx.Outside(int64(r.weighed) * nodeWeight)
}

// reweigh has each of documents tell the engine again at its next frame: one of their kin
// closed, and took nodes along that they told of too.
func reweigh(documents []*Runtime) {
	for _, r := range documents {
		r.weighed = -weighEvery
	}
}
