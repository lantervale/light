//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
)

// TestATimerThatIsDroppedIsTold has an interval whose turn never ends, and a timeout that does the same.
func TestATimerThatIsDroppedIsTold(t *testing.T) {
	const runsNoMore = "a timer set for every 40ms runs no more"
	for name, c := range map[string]struct {
		page string
		want []string
	}{
		"an interval": {`setInterval(() => { for (;;) {} }, 40)`, []string{"the script ran too long", runsNoMore}},
		"a timeout":   {`setTimeout(() => { for (;;) {} }, 40)`, []string{"the script ran too long"}},
	} {
		t.Run(name, func(t *testing.T) {
			var stops []string
			s := &scripted{t: t}
			s.start(`<script>`+c.page+`</script>`, dom.Host{
				Budget:  time.Second,
				Stopped: func(what string) { stops = append(stops, what) },
			})

			s.frames("the stop", func() bool { return strings.Contains(s.said(), "too long") })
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
