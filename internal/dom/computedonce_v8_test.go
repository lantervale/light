//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// A computed style read again in the same task answers what changed in
// it: a style written, a class set, an element moved, its width as laid
// out after, an em of the new font size, a shorthand and a custom
// property, a pseudo-element's.
func TestAComputedStyleFollowsWhatTheTaskChanges(t *testing.T) {
	s := run(t, `<!DOCTYPE html><style>.gone { display: none } .big { font-size: 20px }
		#box::before { content: "x"; width: 3em }</style>
		<body><div id="box" style="width: 100px; --accent: red; margin: 1px 2px"><span id="in">in</span></div>
		<div id="other" class="big"></div>`)
	got := s.eval(`(() => { const box = document.getElementById("box"), cs = getComputedStyle(box);
		const seen = [cs.width, cs.display, cs.marginLeft, cs.getPropertyValue("--accent").trim(), cs.margin];
		box.style.width = "50px"; seen.push(cs.width);
		box.classList.add("gone"); seen.push(cs.display);
		box.classList.remove("gone"); seen.push(cs.display);
		box.style.fontSize = "10px"; box.style.paddingLeft = "2em"; seen.push(cs.paddingLeft);
		box.style.setProperty("--accent", "blue"); seen.push(cs.getPropertyValue("--accent").trim());
		box.style.margin = "3px"; seen.push(cs.margin, cs.cssFloat);
		box.style.cssFloat = "left"; seen.push(cs.cssFloat);
		document.getElementById("other").appendChild(document.getElementById("in"));
		seen.push(getComputedStyle(document.getElementById("in")).fontSize);
		seen.push(getComputedStyle(box, "::before").content);
		return seen.join(" ") })()`)
	assert.Equal(t, `100px block 2px red 1px 2px 50px none block 20px blue 3px none left 20px "x"`, got)
}

// Reading the same properties of a computed style again in one task,
// where nothing changes, asks light once a property, not once a read:
// 2,000 reads take less CPU than 1,000 of the cheapest host call, where
// each read was one of light's slowest.
func TestReadingAComputedStyleAgainInATaskAsksLightOnce(t *testing.T) {
	s := run(t, `<!DOCTYPE html><body><div id="box" style="width: 100px; overflow: hidden">box</div>`)
	s.eval(`getComputedStyle(box).width`)

	reads := perRound(s, `(() => { const cs = getComputedStyle(box); let n = 0;
		for (let i = 0; i < 200; i++) for (const p of ["overflow", "overflowX", "overflowY", "display", "position",
			"transform", "willChange", "contain", "direction", "width"]) n += cs[p].length;
		return n })()`)
	calls := perRound(s, `(() => { let n = 0; for (let i = 0; i < 1000; i++) n += box.isConnected ? 1 : 0; return n })()`)

	if reads >= calls {
		t.Errorf("2,000 reads of a computed style took %s of CPU a round, 1,000 host calls %s", reads, calls)
	}
}

// measured is the least CPU perRound runs its script over: many ticks of
// the coarsest CPU clock, Windows' 15.6 ms, so the ticks' rounding is lost
// in it.
const measured = 250 * time.Millisecond

// perRound runs expr in s, each run a task of its own, over as many rounds
// as take measured of CPU, and gives the CPU a round took.
func perRound(s *scripted, expr string) time.Duration {
	rounds, began := 0, cpu()
	for {
		s.eval(expr)
		rounds++
		if spent := cpu() - began; spent >= measured {
			return spent / time.Duration(rounds)
		}
	}
}
