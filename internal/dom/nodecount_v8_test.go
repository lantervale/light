//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
)

// roundsOfNodes makes 100,000 nodes a round by each of the ways a script has, and keeps them in
// kept or drops them. round answers "on", or the error that stopped it.
const roundsOfNodes = `<body><div id="out"></div><script>
	const many = 100000, kept = [], out = document.getElementById("out");
	const markup = "<b></b>".repeat(many), full = document.createElement("div");
	full.innerHTML = markup;
	const ways = {
		createElement: () => {
			const all = [];
			for (let i = 0; i < many; i++) all.push(document.createElement("b"));
			return all;
		},
		innerHTML: () => { const holder = document.createElement("div"); holder.innerHTML = markup; return holder; },
		cloneNode: () => full.cloneNode(true),
	};
	const round = (way, keeps) => {
		try {
			const made = ways[way]();
			if (keeps) kept.push(made);
			return "on";
		} catch (e) { return e.message; }
	};
</script>`

const tooManyNodes = "light: the page's scripts hold more than 500000 nodes"

// makesAgain has the page swept until a round goes on.
func (s *scripted) makesAgain(way string, keeps bool) {
	s.t.Helper()
	s.frames("the page makes nodes again", func() bool {
		s.rt.Sweep()

		return s.eval(fmt.Sprintf(`round(%q, %t)`, way, keeps)) == "on"
	})
}

func TestAPageThatDropsItsNodesGoesOnMakingThem(t *testing.T) {
	const rounds = 8 // 800,000 nodes, past the limit
	for _, way := range []string{"createElement", "innerHTML", "cloneNode"} {
		t.Run(way, func(t *testing.T) {
			s := &scripted{t: t}
			s.start(roundsOfNodes, dom.Host{Budget: waitAtMost})

			for range rounds {
				s.makesAgain(way, false)
			}
		})
	}
}

func TestAPageThatKeepsItsNodesIsStoppedAtTheLimit(t *testing.T) {
	for _, way := range []string{"createElement", "innerHTML", "cloneNode"} {
		t.Run(way, func(t *testing.T) {
			s := &scripted{t: t}
			s.start(roundsOfNodes, dom.Host{Budget: waitAtMost})

			var told string
			rounds := 0
			for told = "on"; told == "on" && rounds < 10; rounds++ {
				told = s.eval(fmt.Sprintf(`round(%q, true)`, way))
			}

			assert.Contains(t, told, tooManyNodes)
			assert.Equal(t, 4, rounds, "the page holds 100,001 beside, which its script made first")
		})
	}
}

func TestAPageStoppedAtTheLimitGoesOnOnceItDropped(t *testing.T) {
	s := &scripted{t: t}
	s.start(roundsOfNodes, dom.Host{Budget: waitAtMost})
	for range 5 {
		s.eval(`round("innerHTML", true)`)
	}
	assert.Contains(t, s.eval(`round("innerHTML", true)`), tooManyNodes)

	s.eval(`kept.length = 0; 0`)

	s.makesAgain("innerHTML", true)
}
