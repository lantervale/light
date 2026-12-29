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

// TestTheSweepIsNoneOfThePagesTime has the scripts of a page run for 250 ms at most, and hold more
// nodes than are gone through in that time.
func TestTheSweepIsNoneOfThePagesTime(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<body><script>const kept = [];</script>`, dom.Host{Budget: 250 * time.Millisecond})
	for held := ""; held != "300000"; {
		held, _ = s.rt.Evaluate(`(() => { for (let i = 0; i < 250; i++) kept.push(document.createElement("b"));
			kept.length = Math.floor(kept.length / 250) * 250; return kept.length; })()`)
	}
	s.console = nil // a machine that is busy may have stopped one of these

	s.rt.Sweep()

	s.quiet()
	if got := s.eval(`String(kept.length)`); got != "300000" {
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

// TestAPageCannotHoldLightInItsSweep has a page replace a function that light's own script calls.
func TestAPageCannotHoldLightInItsSweep(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<body><b></b><script>
		document.querySelector("b").remove();
	</script>`, dom.Host{Budget: waitAtMost})
	s.rt.Sweep()
	s.eval(`(() => { WeakRef.prototype.deref = () => { for (;;); }; })()`)

	ended := make(chan struct{})
	go func() {
		s.rt.Sweep()
		close(ended)
	}()

	select {
	case <-ended:
	case <-time.After(waitAtMost):
		t.Fatal("the sweep never ends")
	}
	if got := s.eval(`"still " + 1`); got != "still 1" {
		t.Errorf("the page's scripts answer %q after it", got)
	}
}

// TestAnEngineThatClosedTakesWhatItWasToldAlong opens and closes the only document of a site, with
// many nodes and then with few: each is a new engine, which knows of no memory yet.
func TestAnEngineThatClosedTakesWhatItWasToldAlong(t *testing.T) {
	kin := dom.NewKin("https://site.test")

	for _, thousands := range []int{20, 0, 20, 0} {
		s := &scripted{t: t}
		s.start(`<body><script>const kept = [];</script>`, dom.Host{Budget: waitAtMost, Kin: kin})
		for range thousands {
			s.eval(`(() => { for (let i = 0; i < 1000; i++) kept.push(document.createElement("b")); })()`)
		}
		s.rt.Frame()
		s.quiet()
		s.rt.Close()
	}
}
