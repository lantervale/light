package profiler

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/google/pprof/profile"
)

// Level is how much a recording keeps of each frame.
type Level int

const (
	// Frames keeps each frame's time in scripts, style, layout, paint and
	// on the GPU.
	Frames Level = iota
	// Touched keeps what each frame touched too: the subtrees it laid
	// out, the stacking contexts it painted, the GPU's passes by element.
	Touched
	// Functions keeps the JS functions under each script entry too, as
	// V8 samples them.
	Functions
)

// Recording is a page's frames from Record to Stop.
type Recording struct {
	Level   Level     `json:"level"`
	Began   time.Time `json:"began"`
	Address string    `json:"address"`
	Frames  []Frame   `json:"frames"`
}

// Frame is what one frame cost: At from the recording's start, Took from
// the frame before to it, and in it the time of the page's scripts, of
// styling, laying out and painting the page, of the GPU and of garbage
// collection; how many elements it restyled, boxes it laid out and
// pictures arrived in it, and the time it decoded pictures itself; the
// bytes the program allocated in it, and why the window drew it again,
// by ember's reasons (a repaint: first, changed, transition, live, input,
// size, canvas, state; a replay of the last picture), each counted.
type Frame struct {
	At       time.Duration  `json:"at"`
	Took     time.Duration  `json:"took"`
	Script   time.Duration  `json:"script"`
	Style    time.Duration  `json:"style"`
	Layout   time.Duration  `json:"layout"`
	Paint    time.Duration  `json:"paint"`
	GPU      time.Duration  `json:"gpu"`
	GC       time.Duration  `json:"gc"`
	Restyled int            `json:"restyled"`
	LaidOut  int            `json:"laidOut"`
	Pictures int            `json:"pictures"`
	Decode   time.Duration  `json:"decode"`
	Alloc    uint64         `json:"alloc,omitempty"`
	Repaints map[string]int `json:"repaints,omitempty"`
	// Runs are the page's runs of work, Passes the GPU's, Entries the
	// scripts', in time from the frame's start; Inputs the input it
	// read and Requests what ended in it.
	Runs     []Run     `json:"runs,omitempty"`
	Passes   []Pass    `json:"passes,omitempty"`
	Entries  []Entry   `json:"entries,omitempty"`
	Inputs   []string  `json:"inputs,omitempty"`
	Requests []Request `json:"requests,omitempty"`
}

// Slow reports whether f took longer than Budget.
func (f Frame) Slow() bool { return f.Took > Budget }

// Run is one run of the page's work in a frame, as ui.Run, its Begin from
// the frame's start.
type Run struct {
	ID     int           `json:"id"`
	Parent int           `json:"parent"`
	Kind   string        `json:"kind"`
	Name   string        `json:"name,omitempty"`
	Begin  time.Duration `json:"begin"`
	Took   time.Duration `json:"took"`
}

// Pass is one pass of the GPU in a frame, from the frame's first.
type Pass struct {
	Name  string        `json:"name"`
	Begin time.Duration `json:"begin"`
	End   time.Duration `json:"end"`
}

// Entry is one entry of the page's scripts in a frame: its kind (timer,
// event, frame, message), what it ran (a source's file:line, an event's
// type), when and for how long, and the functions V8 sampled in it.
type Entry struct {
	Kind      string        `json:"kind"`
	Name      string        `json:"name,omitempty"`
	Begin     time.Duration `json:"begin"`
	Took      time.Duration `json:"took"`
	Functions []Share       `json:"functions,omitempty"`
}

// Share is a JS function's share of the samples of what called it, when
// it ran, and the shares of what it called. Ran is each stretch of
// samples in a row it was in, from the entry's begin: a recording made
// before light kept when V8 sampled has none, and its functions are
// placed by their share.
type Share struct {
	Name     string    `json:"name"`
	Share    float64   `json:"share"`
	Ran      []Stretch `json:"ran,omitempty"`
	Children []Share   `json:"children,omitempty"`
}

// Stretch is a span of an entry, from its begin.
type Stretch struct {
	Begin time.Duration `json:"begin"`
	Took  time.Duration `json:"took"`
}

// Request is a request that ended in a frame.
type Request struct {
	Address string        `json:"address"`
	Kind    string        `json:"kind"`
	Took    time.Duration `json:"took"`
}

// Cost is one thing a recording spent time on, where (GPU, Paint,
// Layout, Style, Script, Picture, GC) and what: its Total over the
// recording, and how many Frames it came in.
type Cost struct {
	Where, What string
	Total       time.Duration
	Frames      int
}

// PerFrame is what c took in a frame it came in, on average.
func (c Cost) PerFrame() time.Duration {
	if c.Frames == 0 {
		return 0
	}
	return c.Total / time.Duration(c.Frames)
}

// costing adds a frame's costs up by where and what, each frame counted
// once for each.
type costing struct {
	by    map[[2]string]*Cost
	order [][2]string
	seen  map[[2]string]bool
}

func (c *costing) add(where, what string, took time.Duration) {
	key := [2]string{where, what}
	cost := c.by[key]
	if cost == nil {
		cost = &Cost{Where: where, What: what}
		c.by[key] = cost
		c.order = append(c.order, key)
	}
	cost.Total += took
	if !c.seen[key] {
		c.seen[key] = true
		cost.Frames++
	}
}

// Costs are what the recording spent time on, the costliest first: each
// GPU pass by its cause and element, its effects and its own pass as one;
// each stacking context painted and subtree laid out by name; styling;
// each picture decoded; each script entry; garbage collection.
func (r *Recording) Costs() []Cost { return CostsOf(r.Frames) }

// CostsOf are what frames spent time on, as Costs says: the costs of a
// part of a recording.
func CostsOf(frames []Frame) []Cost {
	c := &costing{by: map[[2]string]*Cost{}}
	for _, f := range frames {
		c.seen = map[[2]string]bool{}
		c.addFrame(f)
	}
	costs := make([]Cost, 0, len(c.order))
	for _, key := range c.order {
		costs = append(costs, *c.by[key])
	}
	slices.SortStableFunc(costs, func(a, b Cost) int { return cmp.Compare(b.Total, a.Total) })
	return costs
}

func (c *costing) addFrame(f Frame) {
	for _, p := range OwnTimes(f.Passes) {
		c.add("GPU", PassWhat(p.Name), p.End-p.Begin)
	}
	for _, run := range f.Runs {
		where, what := runCost(run)
		c.add(where, what, run.Took)
	}
	for _, e := range f.Entries {
		c.add("Script", e.Kind+" "+e.Name, e.Took)
	}
	if f.GC > 0 {
		c.add("GC", "Garbage collection", f.GC)
	}
}

// OwnTimes are a frame's passes in the order they ended, the frame's
// whole left out, each cut to the moments no pass before it took: a tiled
// GPU runs passes overlapped, and their spans add up past the frame's
// whole otherwise.
func OwnTimes(passes []Pass) []Pass {
	sorted := slices.Clone(passes)
	slices.SortStableFunc(sorted, func(a, b Pass) int { return cmp.Compare(a.End, b.End) })
	var own []Pass
	var reached time.Duration
	for _, p := range sorted {
		if p.Name == FrameSpan || p.End <= reached {
			continue
		}
		p.Begin = max(p.Begin, reached)
		reached = p.End
		own = append(own, p)
	}
	return own
}

// FrameSpan is the GPU's span for a frame's whole, which is no cost of
// its own.
const FrameSpan = "frame"

// PassWhat is what a GPU pass draws, by its name: an element's picture
// and its effects as one, by cause and element.
func PassWhat(name string) string {
	whole, _, _ := strings.Cut(name, effectMark)
	what := strings.TrimPrefix(strings.TrimPrefix(whole, effectsSpan), drawSpan)
	switch what {
	case "2d window":
		return "Page picture"
	case "picture":
		return "Pictures"
	}
	return what
}

// The words a GPU span's name begins with: drawing a picture, or an
// effect on it; and what comes before the effect's own name.
const (
	drawSpan    = "pass "
	effectsSpan = "effects "
	effectMark  = " · "
)

// PassDoes is what a GPU pass does, by its name: "draw" a picture, an
// effect by its name, as "blur horizontal, step 4 px", or "effect" when
// it has none.
func PassDoes(name string) string {
	if !strings.HasPrefix(name, effectsSpan) {
		return "draw"
	}
	_, does, named := strings.Cut(name, effectMark)
	if !named {
		return "effect"
	}
	return does
}

// runCost is where a run of the page's work goes among the costs, and
// what it is.
func runCost(run Run) (string, string) {
	switch run.Kind {
	case "decode":
		return "Picture", run.Name
	case "style":
		return "Style", "Restyle"
	case "layout":
		return "Layout", cmp.Or(run.Name, "Layout")
	}
	return "Paint", cmp.Or(run.Name, "Page paint")
}

// recordingNote is what a CPU profile's comment holding a recording
// starts with, then its version.
const recordingNote = "light-recording/1:"

// errNoRecording is why a profile without a recording does not open.
var errNoRecording = errors.New("profiler: the file holds a CPU profile but no recording of frames")

// Save is the CPU profile cpu with rec in it, as a comment that pprof's
// tools show and pass over: rec as JSON, gzipped and in base64, after
// recordingNote. An empty cpu gives a profile of the recording alone.
func Save(cpu []byte, rec *Recording) ([]byte, error) {
	p, err := cpuProfile(cpu)
	if err != nil {
		return nil, err
	}
	note, err := encoded(rec)
	if err != nil {
		return nil, err
	}
	p.Comments = append(p.Comments, recordingNote+note)
	var out bytes.Buffer
	if unwritten := p.Write(&out); unwritten != nil {
		return nil, fmt.Errorf("profiler: %w", unwritten)
	}
	return out.Bytes(), nil
}

// cpuProfile is cpu read, or an empty CPU profile for none.
func cpuProfile(cpu []byte) (*profile.Profile, error) {
	if len(cpu) == 0 {
		return &profile.Profile{
			SampleType: []*profile.ValueType{{Type: cpuSamples, Unit: "nanoseconds"}},
			PeriodType: &profile.ValueType{Type: cpuSamples, Unit: "nanoseconds"},
		}, nil
	}
	p, err := profile.ParseData(cpu)
	if err != nil {
		return nil, fmt.Errorf("profiler: %w", err)
	}
	return p, nil
}

func encoded(rec *Recording) (string, error) {
	var zipped bytes.Buffer
	w := gzip.NewWriter(&zipped)
	if err := json.NewEncoder(w).Encode(rec); err != nil {
		return "", fmt.Errorf("profiler: %w", err)
	}
	if err := w.Close(); err != nil {
		return "", fmt.Errorf("profiler: %w", err)
	}
	return base64.StdEncoding.EncodeToString(zipped.Bytes()), nil
}

// Open reads a recording and its CPU profile back from a file Save
// wrote; a profile with no recording in it does not open.
func Open(data []byte) (*Recording, []byte, error) {
	p, err := profile.ParseData(data)
	if err != nil {
		return nil, nil, fmt.Errorf("profiler: %w", err)
	}
	for _, comment := range p.Comments {
		note, ok := strings.CutPrefix(comment, recordingNote)
		if !ok {
			continue
		}
		rec, unread := decoded(note)
		return rec, data, unread
	}
	return nil, nil, errNoRecording
}

func decoded(note string) (*Recording, error) {
	zipped, err := base64.StdEncoding.DecodeString(note)
	if err != nil {
		return nil, fmt.Errorf("profiler: %w", err)
	}
	r, err := gzip.NewReader(bytes.NewReader(zipped))
	if err != nil {
		return nil, fmt.Errorf("profiler: %w", err)
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("profiler: %w", err)
	}
	rec := &Recording{}
	if unread := json.Unmarshal(raw, rec); unread != nil {
		return nil, fmt.Errorf("profiler: %w", unread)
	}
	return rec, nil
}
