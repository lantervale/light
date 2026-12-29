package devtools

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// cachesKept is how long a recording of the caches goes back.
const cachesKept = time.Minute

// The lane's measures, in its own units: it is stretched to the pane's width.
const (
	laneWidth  = 300
	laneHeight = 28
	// laneTop is what the lane leaves free over the most that was held.
	laneTop = 2
)

// cacheSample is what a cache held at one moment of a recording.
type cacheSample struct {
	at    time.Duration
	bytes int
	// dropped is how much it let go of since the sample before.
	dropped uint64
	// resumed is whether nothing was noted just before, as the tools were closed.
	resumed bool
}

// cacheRecording is what each cache held over the last minute, while it is on.
type cacheRecording struct {
	on bool
	// paused is whether it waits for the tools to be open again.
	paused  bool
	samples map[string][]cacheSample
	drops   map[string]uint64
	// last is when it was last added to: where the lane ends.
	last time.Duration
}

// start begins another recording, in place of the one before.
func (r *cacheRecording) start() {
	*r = cacheRecording{
		on:      true,
		samples: map[string][]cacheSample{},
		drops:   map[string]uint64{},
	}
}

// take adds what each cache of list holds now, and forgets what is older than cachesKept.
func (r *cacheRecording) take(list []Cache, now time.Duration) {
	r.last = now
	for _, cache := range list {
		id := knownAs(cache).id
		sum := cache.sum()
		dropped := uint64(0)
		if before, met := r.drops[id]; met && sum.Drops > before {
			dropped = sum.Drops - before
		}
		r.drops[id] = sum.Drops

		kept := slices.DeleteFunc(r.samples[id], func(s cacheSample) bool { return now-s.at > cachesKept })
		r.samples[id] = append(kept, cacheSample{
			at:      now,
			bytes:   sum.Bytes,
			dropped: dropped,
			resumed: r.paused,
		})
	}
	r.paused = false
}

// lane is the picture of what the cache of id held, its right end now, with a mark at each time
// it overflowed: "" with nothing recorded.
func (r *cacheRecording) lane(id, colour string) string {
	samples := r.samples[id]
	if len(samples) == 0 {
		return ""
	}
	most := 1
	for _, s := range samples {
		most = max(most, s.bytes)
	}

	along := func(at time.Duration) float64 {
		return laneWidth * (1 - float64(r.last-at)/float64(cachesKept))
	}
	area := []string{fmt.Sprintf("%.1f,%d", along(samples[0].at), laneHeight)}
	var marks strings.Builder
	for i, s := range samples {
		x := along(s.at)
		if s.resumed && i > 0 {
			area = append(area,
				fmt.Sprintf("%.1f,%d", along(samples[i-1].at), laneHeight),
				fmt.Sprintf("%.1f,%d", x, laneHeight),
			)
		}
		y := laneHeight - (laneHeight-laneTop)*float64(s.bytes)/float64(most)
		area = append(area, fmt.Sprintf("%.1f,%.1f", x, y))
		if s.dropped > 0 {
			fmt.Fprintf(&marks, `<path d="M%.1f 0V%d" stroke="%s" stroke-dasharray="2 2"/>`, x, laneHeight, slowInk)
		}
	}
	area = append(area, fmt.Sprintf("%d,%d", laneWidth, laneHeight))

	return `<polygon points="` + strings.Join(area, " ") + `" fill="` + colour + `" fill-opacity="0.8"/>` + marks.String()
}

// recordSwitch is a button that starts and stops the recording: there is one in the bar and one
// in the pane, and they say the same.
type recordSwitch struct {
	node, label *ui.Node
}

func newRecordSwitch(id string, does func()) *recordSwitch {
	s := &recordSwitch{label: html.Span()}
	s.node = html.Button(
		ui.ID(id),
		ui.Class("dt-perf-record"),
		html.Span(ui.Class("dt-perf-dot")),
		s.label,
		ui.OnClick(does),
	)

	return s
}

func (s *recordSwitch) say(on bool) {
	label := "Record"
	if on {
		label = "Stop"
	}
	setText(s.label, label)
	toggle(s.node, "dt-recording", on)
}

// cacheLane is the end of the pane: what the cache held over the last minute.
type cacheLane struct {
	node, title, picture *ui.Node
	drawn                string
	record               *recordSwitch
	tip                  *laneTip
}

func newCacheLane(records func()) *cacheLane {
	l := &cacheLane{
		title:   html.H4(),
		picture: html.Div(ui.ID("dt-caches-lane")),
		record:  newRecordSwitch("dt-caches-watch", records),
		tip:     newLaneTip(),
	}
	l.node = html.Div(
		ui.Class("dt-caches-part"),
		html.Div(ui.Class("dt-caches-watched"), l.title, l.record.node),
		html.Div(ui.Class("dt-caches-chart"), l.picture, l.tip.band, l.tip.tip),
	)

	return l
}

// say draws lane, the picture of a recording, or none for "".
func (l *cacheLane) say(lane string, on bool) {
	l.record.say(on)
	title := "Last minute"
	if lane == "" {
		title = "Watch it"
	}
	setText(l.title, title)
	toggle(l.picture, "away", lane == "")
	if lane == l.drawn {
		return
	}
	l.drawn = lane
	fill(l.picture, html.Svg(
		lane,
		ui.Attr("viewBox", fmt.Sprintf("0 0 %d %d", laneWidth, laneHeight)),
		ui.Attr("preserveAspectRatio", "none"),
		ui.Attr("role", "img"),
		ui.Attr("aria-label", "Held over the last minute"),
	))
}
