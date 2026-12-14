//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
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
// 2,000 reads of one element's take a fraction of the CPU of 2,000 reads
// that each ask light, those of 200 elements' 10 properties once each.
// Each round first changes the page, so that no round answers from the
// one before.
func TestReadingAComputedStyleAgainInATaskAsksLightOnce(t *testing.T) {
	s := run(t, `<!DOCTYPE html><body><div id="box" style="width: 100px; overflow: hidden">box</div>`+
		strings.Repeat(`<div class="other" style="width: 100px; overflow: hidden">other</div>`, 200))
	s.eval(`getComputedStyle(box).width`)
	const properties = `["overflow", "overflowX", "overflowY", "display", "position", "transform", "willChange",
		"contain", "direction", "width"]`

	again := perRound(s, `(() => { document.body.dataset.round = Math.random(); const cs = getComputedStyle(box);
		let n = 0; for (let i = 0; i < 200; i++) for (const p of `+properties+`) n += cs[p].length;
		return n })()`)
	asked := perRound(s, `(() => { document.body.dataset.round = Math.random(); let n = 0;
		for (const other of document.querySelectorAll(".other")) { const cs = getComputedStyle(other);
			for (const p of `+properties+`) n += cs[p].length; }
		return n })()`)

	if again*3 > asked {
		t.Errorf("2,000 reads of one computed style took %s of CPU a round, 2,000 that each ask light %s: "+
			"want a third or less", again, asked)
	} else {
		t.Logf("2,000 reads again took %s a round, 2,000 that each ask light %s", again, asked)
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
