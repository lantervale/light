package devtools

import (
	"fmt"
	"time"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// laneTip tells of the moment of a recording that the pointer is over, with the band and the tip
// of the Performance chart.
type laneTip struct {
	band, tip *ui.Node
}

func newLaneTip() *laneTip {
	return &laneTip{
		band: html.Div(ui.ID("dt-caches-hover"), ui.Class("dt-perf-hover", "away")),
		tip:  html.Div(ui.ID("dt-caches-tip"), ui.Class("dt-perf-tip", "away")),
	}
}

// say marks the sample s of a lane that ends at last, and tells of it as of now; nil hides both.
func (t *laneTip) say(s *cacheSample, last, now time.Duration) {
	toggle(t.band, "away", s == nil)
	toggle(t.tip, "away", s == nil)
	if s == nil {
		return
	}

	const whole = 100
	along := whole * (1 - float64(last-s.at)/float64(cachesKept))
	wide := whole * float64(cachesLook) / float64(cachesKept)
	left := min(max(along-wide/2, 0), whole-wide)
	css.SetStyle(t.band, fmt.Sprintf("left: %.2f%%; width: %.2f%%", left, wide))

	// As far along its own width as along the lane's: it never leaves the lane.
	css.SetStyle(t.tip, fmt.Sprintf("left: %.2f%%; transform: translateX(-%.2f%%)", along, along))
	setText(t.tip, s.told(now))
}

// told is what the tip says of s: how long ago it was, what was held, and what was let go of.
func (s *cacheSample) told(now time.Duration) string {
	told := ago(now-s.at) + " · " + keptBytes(s.bytes)
	if s.dropped > 0 {
		told += " · " + times(s.dropped) + " dropped"
	}

	return told
}

// sampleAt is the sample of the cache of id at a share of its lane's width, nil where nothing was
// noted.
func (r *cacheRecording) sampleAt(id string, share float64) *cacheSample {
	at := r.last - time.Duration((1-share)*float64(cachesKept))
	var nearest *cacheSample
	away := cachesLook
	samples := r.samples[id]
	for i := range samples {
		if d := (samples[i].at - at).Abs(); d <= away {
			nearest, away = &samples[i], d
		}
	}

	return nearest
}

// point has the lane tell of the moment under the pointer, of the cache chosen.
func (c *cachesTool) point() {
	lane := c.pane.lane
	share, over := c.along(lane.picture)
	if !over {
		lane.tip.say(nil, 0, 0)
		return
	}

	lane.tip.say(c.recording.sampleAt(c.state().Chosen, share), c.recording.last, c.p.now())
}

// along is how far along n the pointer is, from 0 to 1, and whether it is over n.
func (c *cachesTool) along(n *ui.Node) (float64, bool) {
	if c.p.host.Pointer == nil {
		return 0, false
	}
	at, _ := c.p.host.Pointer()
	under := c.p.doc.ElementAt(at)
	for under != nil && under != n {
		under = under.Parent()
	}
	box, shown := c.p.doc.BoxOf(n)
	if under == nil || !shown || box.W <= 0 {
		return 0, false
	}

	return float64((at.X - box.X) / box.W), true
}
