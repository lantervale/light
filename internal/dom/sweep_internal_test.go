package dom

import (
	"testing"
	"time"

	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/script"
)

// scale is an engine that keeps what it is told of the host's memory.
type scale struct {
	script.Context
	told int64
}

func (s *scale) Outside(bytes int64) { s.told = bytes }

// TestADocumentLeftAloneWeighsWhatIsLeft has two documents of a kin number nodes, and the one that
// told the engine of them all leave.
func TestADocumentLeftAloneWeighsWhatIsLeft(t *testing.T) {
	first, second := kinOfTwo()
	engine := &scale{}
	first.ctx, second.ctx = engine, engine
	number := func(r *Runtime, count int) {
		for range count {
			r.ref(webdom.NewElementNS(webdom.NamespaceHTML, "p"))
		}
	}

	number(second, 1000)
	second.weigh()
	number(first, 1000)
	first.weigh()
	for id, n := range first.nodes {
		if about(n).keeper == first {
			delete(first.nodes, id)
		}
	}
	reweigh([]*Runtime{second})
	second.weigh()

	if want := int64(1000 * nodeWeight); engine.told != want {
		t.Errorf("the engine knows of %d bytes, want %d", engine.told, want)
	}
}

// nodeCost is what a sweep takes for a node on a quiet machine, about.
const nodeCost = 2 * time.Microsecond

// renewed has a page drop 2,000 nodes a second and be swept at its pace, a sweep held up by so
// much where held says so. It answers the most nodes that waited at once.
func renewed(sweeps int, held func(sweep int) time.Duration) int {
	const kept, droppedEachSecond = 4_000, 2_000
	var pace sweepPace
	nodes, most := kept, 0

	for sweep := range sweeps {
		took := time.Duration(nodes)*nodeCost + held(sweep)
		wait := pace.wait(took, nodes)
		nodes = kept + int((took+wait).Seconds()*droppedEachSecond)
		most = max(most, nodes)
	}

	return most
}

func TestASweepHeldUpDoesNotPutOffTheNext(t *testing.T) {
	const most = 30_000
	for name, held := range map[string]func(sweep int) time.Duration{
		"the first":         func(sweep int) time.Duration { return heldAt(sweep == 0) },
		"one":               func(sweep int) time.Duration { return heldAt(sweep == 20) },
		"three in a row":    func(sweep int) time.Duration { return heldAt(sweep >= 20 && sweep < 23) },
		"three out of four": func(sweep int) time.Duration { return heldAt(sweep%4 != 1) },
	} {
		t.Run(name, func(t *testing.T) {
			if got := renewed(60, held); got > most {
				t.Errorf("%d nodes waited at once, want %d at most", got, most)
			}
		})
	}
}

func heldAt(now bool) time.Duration {
	if now {
		return 4 * time.Second
	}

	return 0
}

// TestATreeThatCostsMoreIsSweptLessOften has a small young tree grow, and each node of it cost
// more: within a few sweeps they take their share of the time again, and no more.
func TestATreeThatCostsMoreIsSweptLessOften(t *testing.T) {
	var pace sweepPace
	for range 20 {
		pace.wait(1_000*nodeCost, 1_000)
	}

	const nodes = 300_000
	took := nodes * 3 * nodeCost
	var wait time.Duration
	for range sweepsKnown {
		wait = pace.wait(took, nodes)
	}

	if want := took * sweepShare; wait != want {
		t.Errorf("the next sweep comes after %v, want %v", wait, want)
	}
}

func TestSweepsOfALargeTreeKeepToTheirShare(t *testing.T) {
	const nodes = 300_000
	const took = nodes * nodeCost
	var pace sweepPace
	var spent, passed time.Duration

	for range 50 {
		spent += took
		passed += took + pace.wait(took, nodes)
	}

	if share := float64(spent) / float64(passed); share > 1.1/sweepShare {
		t.Errorf("sweeps take %.1f %% of the time", 100*share)
	}
}

// TestAPageCannotHaveSweepsTakeTheTime has a page let one sweep in four through, and hold the
// other three to their limit, or to just under it.
func TestAPageCannotHaveSweepsTakeTheTime(t *testing.T) {
	for name, c := range map[string]struct {
		held time.Duration
		most float64
	}{
		"to the limit":   {sweepAtMost, 0.08},
		"just under it":  {sweepAtMost - time.Millisecond, 0.34},
		"for half of it": {sweepAtMost / 2, 0.34},
		"for a second":   {time.Second, 0.34},
	} {
		t.Run(name, func(t *testing.T) {
			const nodes = 100
			var pace sweepPace
			var spent, passed time.Duration

			for sweep := range 40 {
				took := nodes * nodeCost
				if sweep%4 != 0 {
					took = c.held
				}
				spent += took
				passed += took + pace.wait(took, nodes)
			}

			if share := float64(spent) / float64(passed); share > c.most {
				t.Errorf("sweeps take %.1f %% of the time", 100*share)
			}
		})
	}
}
