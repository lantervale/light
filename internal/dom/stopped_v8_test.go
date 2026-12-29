//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
)

// TestATimerThatIsDroppedIsTold has an interval whose turns never end, and a timeout that does the same.
func TestATimerThatIsDroppedIsTold(t *testing.T) {
	const (
		tooLong    = "the script ran too long"
		runsNoMore = "a timer set for every 40ms runs no more"
	)
	for name, c := range map[string]struct {
		page, until string
		want        []string
	}{
		"an interval": {
			page:  `setInterval(() => { for (;;) {} }, 40)`,
			until: runsNoMore,
			want:  []string{tooLong, tooLong, tooLong, runsNoMore},
		},
		"a timeout": {
			page:  `setTimeout(() => { for (;;) {} }, 40)`,
			until: tooLong,
			want:  []string{tooLong},
		},
	} {
		t.Run(name, func(t *testing.T) {
			var stops []string
			s := &scripted{t: t}
			s.start(`<script>`+c.page+`</script>`, dom.Host{
				Budget:  shortBudget,
				Stopped: func(what string) { stops = append(stops, what) },
			})

			s.frames("the stop", func() bool { return strings.Contains(s.said(), c.until) })
			s.rt.Frame()

			if assert.Len(t, stops, len(c.want)) {
				for i, want := range c.want {
					assert.Contains(t, stops[i], want)
					assert.Contains(t, s.said(), want, "the Console says it too")
				}
			}
		})
	}
}

// shortBudget is how long a script may run where a test waits for its stop.
const shortBudget = 400 * time.Millisecond

// TestAnIntervalGoesOnAfterATurnThatRanTooLong has the turns of those numbers never end by themselves.
func TestAnIntervalGoesOnAfterATurnThatRanTooLong(t *testing.T) {
	for name, slow := range map[string]string{
		"one turn":                         "[1]",
		"two in a row":                     "[1, 2]",
		"four, with one that ended amidst": "[1, 2, 4, 5]",
	} {
		t.Run(name, func(t *testing.T) {
			s := &scripted{t: t}
			s.start(`<p id="p"></p><script>
				let turn = 0;
				setInterval(() => {
					turn++;
					if (`+slow+`.includes(turn)) for (;;) {}
					document.getElementById("p").textContent = "turn " + turn;
				}, 40);
				</script>`, dom.Host{Budget: shortBudget})

			s.frames("the eighth turn", func() bool { return s.byID("p").Text() == "turn 8" })

			assert.NotContains(t, s.said(), "runs no more")
		})
	}
}
