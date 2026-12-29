//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"
	"time"

	"github.com/lantervale/light/internal/dom"
)

const renewingPage = `<body><div id="list"></div><script>
	const list = document.getElementById("list");
	const renew = (rows) => {
		list.innerHTML = "<p><b>row</b><button>x</button></p>".repeat(rows);
		for (const row of list.children) row.lastChild.addEventListener("click", () => row.remove());
	};
</script>`

// TestTheSweepIsNoneOfThePagesTime has the scripts of a page run for 60 ms at most, and drop more
// nodes than are gone through in that time.
func TestTheSweepIsNoneOfThePagesTime(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<body><script>const kept = [];</script>`, dom.Host{Budget: 60 * time.Millisecond})
	for range 150 {
		s.eval(`(() => { for (let i = 0; i < 1000; i++) kept.push(document.createElement("b")); })()`)
	}

	s.rt.Sweep()

	s.quiet()
	if got := s.eval(`String(kept.length)`); got != "150000" {
		t.Errorf("the page holds %s nodes", got)
	}
}

// TestAPageThatRenewsItselfDoesNotPileUpWhatItDropped renews 1,500 nodes at each sweep, and asks for
// no memory that would have the engine collect by itself.
func TestAPageThatRenewsItselfDoesNotPileUpWhatItDropped(t *testing.T) {
	s := &scripted{t: t}
	s.start(renewingPage, dom.Host{Budget: waitAtMost})

	most := 0
	for range 100 {
		s.eval(`renew(500)`)
		s.rt.Frame()
		s.rt.Sweep()
		most = max(most, s.rt.Nodes())
	}

	t.Logf("of 150,000 nodes made, %d waited at once", most)
	if most > 75_000 { // 100,000 where the engine is told nothing, 19,000 here on a quiet machine
		t.Errorf("%d nodes waited at once", most)
	}
	s.quiet()
}
