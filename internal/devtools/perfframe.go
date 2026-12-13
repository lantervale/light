package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/profiler"
)

// lane is a row of a frame's view: what ran, its blocks in time, and the
// lanes it opens into.
type lane struct {
	id, name string
	tone     string
	// hint says what the lane is, with the pointer over its name.
	hint     string
	blocks   []block
	children []*lane
}

// block is a span of a lane: what it is, when it began from the frame's
// start and for how long; share when it is placed by its share of what
// holds it, not at the moment it ran.
type block struct {
	label       string
	begin, took time.Duration
	share       bool
}

// inputMark is how wide an input's mark is in a frame's view: input has
// no length of its own.
const inputMark = 300 * time.Microsecond

// The places a frame's time goes that a lane, a cost and a fact share.
const (
	inputTrack  = "input"
	scriptPlace = "Script"
	scriptTone  = "script"
	gpuPlace    = "GPU"
	gpuTone     = "gpu"
)

// showFrame is one frame opened: its lanes in time on a ruler of
// milliseconds, each opening into what it holds, and the details of the
// one chosen.
func (f *performance) showFrame(r *profiler.Recorder) {
	frames := r.Frames()
	f.opened = min(f.opened, len(frames)-1)
	fr := frames[f.opened]
	lanes := frameLanes(fr)
	span := frameSpan(fr, lanes)
	f.showFrameBar(frames, fr)
	view := ui.Div(ui.Class("dt-perf-frameview"),
		ruler(span),
		f.laneRows(lanes, span),
		ui.Div(ui.Class("dt-perf-legend"),
			ui.Span(ui.Class("dt-perf-hatch")),
			ui.Span(ui.Text("JS functions: placed by their share of the entry, not at the moment they ran"))))
	fill(f.body, ui.Div(ui.Class("dt-perf-split"), view, f.framePane(fr, lanes)))
	f.p.SetFoot(frameStatus(fr))
}

func (f *performance) showFrameBar(frames []profiler.Frame, fr profiler.Frame) {
	took := ui.Span(ui.Text(ms(fr.Took)))
	toggle(took, "dt-perf-slow", fr.Slow())
	title := fmt.Sprintf("Frame %d at %s", f.opened+1, seconds(fr.At))
	fill(f.bar,
		f.p.Button(AllFramesID, "‹ All frames", func() { f.opened = overview }),
		ui.Div(ui.Class("dt-rule")),
		ui.Span(ui.ID("dt-perf-frame-title"), ui.Class("dt-perf-title"), ui.Text(title)),
		took,
		ui.Div(ui.Class("dt-space")),
		f.p.Button(PreviousSlowID, "‹ Previous slow", func() { f.openSlow(frames, -1) }),
		f.p.Button(NextSlowID, "Next slow ›", func() { f.openSlow(frames, 1) }))
}

// openSlow opens the slow frame before the one opened, or after, step
// saying which; the one opened stays when there is none.
func (f *performance) openSlow(frames []profiler.Frame, step int) {
	for i := f.opened + step; i >= 0 && i < len(frames); i += step {
		if frames[i].Slow() {
			f.opened, f.lane = i, ""
			return
		}
	}
}

// frameLanes are a frame's lanes, those it did nothing in left out:
// input, scripts, style, layout, pictures, paint and the GPU.
func frameLanes(fr profiler.Frame) []*lane {
	cpuEnd := cpuEnd(fr)
	all := []*lane{
		inputLane(fr),
		scriptLane(fr),
		runLane(fr, "style", "Style", "restyle"),
		runLane(fr, "layout", "Layout", "layout"),
		runLane(fr, "decode", "Picture", "decode"),
		runLane(fr, "paint", "Paint", "paint"),
		gpuLane(fr, cpuEnd),
	}
	var shown []*lane
	for _, l := range all {
		if len(l.blocks) > 0 {
			shown = append(shown, l)
		}
	}
	return shown
}

func inputLane(fr profiler.Frame) *lane {
	l := &lane{id: inputTrack, name: "Input", tone: inputTrack}
	for _, in := range fr.Inputs {
		l.blocks = append(l.blocks, block{label: in, took: inputMark})
	}
	return l
}

// scriptTone is the scripts' entries, each opening into the functions V8
// sampled in it, by their share.
func scriptLane(fr profiler.Frame) *lane {
	l := &lane{id: scriptTone, name: scriptPlace, tone: scriptTone}
	for i, e := range fr.Entries {
		entry := &lane{id: scriptTone + "-" + strconv.Itoa(i), name: entryName(e), tone: scriptTone}
		entry.blocks = []block{{label: e.Kind, begin: e.Begin, took: e.Took}}
		entry.children = shareLanes(entry.id, e.Functions, e.Begin, e.Took)
		l.blocks = append(l.blocks, block{label: e.Kind, begin: e.Begin, took: e.Took})
		l.children = append(l.children, entry)
	}
	return l
}

func entryName(e profiler.Entry) string {
	if e.Name == "" {
		return e.Kind
	}
	return e.Kind + " · " + e.Name
}

// shareLanes are functions laid out in the span from begin for took by
// their shares of it, each opening into what it called.
func shareLanes(parent string, shares []profiler.Share, begin, took time.Duration) []*lane {
	if len(shares) == 0 {
		return nil
	}
	row := &lane{id: parent + "-fns", name: "functions · by share", tone: "share"}
	at := begin
	for i, s := range shares {
		width := time.Duration(float64(took) * s.Share)
		label := strconv.Itoa(int(100*s.Share)) + "% " + s.Name
		row.blocks = append(row.blocks, block{label: label, begin: at, took: width, share: true})
		row.children = append(row.children, shareLanes(parent+"-"+strconv.Itoa(i), s.Children, at, width)...)
		at += width
	}
	return []*lane{row}
}

// runLane is the page's runs of kind, those within no other of their
// kind, each opening into those within it, by name.
func runLane(fr profiler.Frame, kind, name, label string) *lane {
	l := &lane{id: kind, name: name, tone: kind}
	byID := map[int]profiler.Run{}
	for _, r := range fr.Runs {
		byID[r.ID] = r
	}
	for _, r := range fr.Runs {
		if r.Kind != kind || byID[r.Parent].Kind == kind {
			continue
		}
		l.blocks = append(l.blocks, block{label: cmpLabel(r.Name, label), begin: r.Begin, took: r.Took})
		l.children = append(l.children, runChildren(fr.Runs, r, kind)...)
	}
	return l
}

// runChildren are the runs of kind within r, as lanes opening into
// theirs.
func runChildren(runs []profiler.Run, r profiler.Run, kind string) []*lane {
	var lanes []*lane
	for _, c := range runs {
		if c.Parent != r.ID || c.Kind != kind {
			continue
		}
		name := cmpLabel(c.Name, kind)
		l := &lane{id: kind + "-" + strconv.Itoa(c.ID), name: name, tone: kind}
		l.blocks = []block{{label: name, begin: c.Begin, took: c.Took}}
		l.children = runChildren(runs, c, kind)
		lanes = append(lanes, l)
	}
	return lanes
}

func cmpLabel(name, otherwise string) string {
	if name == "" {
		return otherwise
	}
	return name
}

// gpuTone is the GPU's passes after the frame's CPU work, by what they
// draw, each opening into its passes, each from when the one before it
// ended (profiler.OwnTimes). They are the GPU's own times, on its clock,
// of a frame a few back: placed where the GPU takes the frame's work
// over.
func gpuLane(fr profiler.Frame, from time.Duration) *lane {
	l := &lane{id: gpuTone, name: gpuPlace, tone: gpuTone}
	groups := map[string]*lane{}
	for _, p := range profiler.OwnTimes(fr.Passes) {
		what := profiler.PassWhat(p.Name)
		g := groups[what]
		if g == nil {
			g = &lane{id: gpuTone + "-" + strconv.Itoa(len(groups)), name: what, tone: gpuTone}
			groups[what] = g
			l.children = append(l.children, g)
		}
		g.blocks = append(g.blocks, block{label: profiler.PassDoes(p.Name), begin: from + p.Begin, took: p.End - p.Begin})
	}
	for _, g := range l.children {
		first, last := g.blocks[0].begin, g.blocks[0].begin
		names := passNames(g.blocks)
		for i, b := range g.blocks {
			first, last = min(first, b.begin), max(last, b.begin+b.took)
			pass := &lane{id: g.id + "-" + strconv.Itoa(i), name: names[i], tone: gpuTone, hint: passHint}
			pass.blocks = []block{{label: names[i] + " · " + ms(b.took), begin: b.begin, took: b.took}}
			g.children = append(g.children, pass)
		}
		if len(g.children) == 1 {
			g.children = nil
		}
		whole := block{label: g.name, begin: first, took: last - first}
		g.blocks = []block{whole}
		l.blocks = append(l.blocks, whole)
	}
	return l
}

// passHint is what a GPU pass is, told with the pointer over one.
const passHint = "A GPU pass: one draw of the frame's pictures, or one step of an effect on them, " +
	"run by the GPU after the CPU's work"

// passNames are the names of a cause's passes, in their order: what each
// does, numbered when the cause does it more than once.
func passNames(passes []block) []string {
	count := map[string]int{}
	for _, b := range passes {
		count[b.label]++
	}
	seen := map[string]int{}
	names := make([]string, len(passes))
	for i, b := range passes {
		names[i] = b.label
		if count[b.label] > 1 {
			seen[b.label]++
			names[i] = fmt.Sprintf("%s (%d of %d)", b.label, seen[b.label], count[b.label])
		}
	}
	return names
}

// cpuEnd is when the frame's CPU work ended: its last run or entry.
func cpuEnd(fr profiler.Frame) time.Duration {
	var end time.Duration
	for _, r := range fr.Runs {
		end = max(end, r.Begin+r.Took)
	}
	for _, e := range fr.Entries {
		end = max(end, e.Begin+e.Took)
	}
	return end
}

// frameSpan is how long a frame's view runs: the frame, its lanes and the
// budget, whichever is longest.
func frameSpan(fr profiler.Frame, lanes []*lane) time.Duration {
	span := max(fr.Took, profiler.Budget)
	for _, l := range lanes {
		for _, b := range l.blocks {
			span = max(span, b.begin+b.took)
		}
	}
	return span
}

// ruler marks the frame's milliseconds every 5.
func ruler(span time.Duration) *ui.Node {
	marks := ui.Div(ui.Class("dt-perf-marks"))
	for at := time.Duration(0); at <= span; at += 5 * time.Millisecond {
		label := strconv.Itoa(int(at.Milliseconds()))
		mark := ui.Span(ui.Class("dt-perf-mark"), ui.Style("left: "+percent(at, span)), ui.Text(label))
		marks.Append(mark)
	}
	name := ui.Span(ui.Class("dt-perf-lane-name"), ui.Text("ms · click a row to open it"))
	return ui.Div(ui.Class("dt-perf-ruler"), name, marks)
}

// laneRows are the lanes shown, those opened shown with what they hold.
func (f *performance) laneRows(lanes []*lane, span time.Duration) *ui.Node {
	rows := ui.Div(ui.ID("dt-perf-lanes"), ui.Class("dt-perf-lanes"))
	var walk func(ls []*lane, depth int)
	walk = func(ls []*lane, depth int) {
		for _, l := range ls {
			rows.Append(f.laneRow(l, depth, span))
			if f.lanes[l.id] {
				walk(l.children, depth+1)
			}
		}
	}
	walk(lanes, 0)
	return rows
}

// laneRow is one lane: its name, opening it when it holds more, and its
// blocks on the frame's time with the budget's line.
func (f *performance) laneRow(l *lane, depth int, span time.Duration) *ui.Node {
	arrow := ""
	if len(l.children) > 0 {
		arrow = "▸"
		if f.lanes[l.id] {
			arrow = "▾"
		}
	}
	name := ui.Div(ui.Class("dt-perf-lane-name"), ui.Style("padding-left: "+strconv.Itoa(6+14*depth)+"px"),
		ui.Span(ui.Class("dt-perf-arrow"), ui.Text(arrow)), ui.Span(ui.Text(l.name)))
	if l.hint != "" {
		name.SetAttr("title", l.hint)
	}
	track := ui.Div(ui.Class("dt-perf-lane-track"),
		ui.Div(ui.Class("dt-perf-budget"), ui.Style("left: "+percent(profiler.Budget, span))))
	for _, b := range l.blocks {
		track.Append(blockNode(b, l.tone, span))
	}
	choose := ui.OnClick(func() {
		if len(l.children) > 0 {
			f.lanes[l.id] = !f.lanes[l.id]
		}
		f.lane = l.id
		f.p.Refresh()
	})
	row := ui.Div(ui.ID("dt-perf-lane-"+l.id), ui.Class("dt-perf-lane"), ui.TabIndex(0), name, track, choose)
	toggle(row, "dt-chosen", l.id == f.lane)
	return row
}

// trackPoints is about how many points wide a lane's track is, and
// labelPoints a character of a label: a block shows its label when it
// fits (fits).
const (
	trackPoints = 840
	labelPoints = 6.5
)

// blockNode is a block on its lane's track, its label in it when it fits
// and over it with the pointer always.
func blockNode(b block, tone string, span time.Duration) *ui.Node {
	style := "left: " + percent(b.begin, span) + "; width: " + percent(max(b.took, span/1000), span)
	label := ""
	if fits(b, span) {
		label = b.label
	}
	n := ui.Div(ui.Class("dt-perf-block", "dt-perf-"+tone), ui.Style(style), ui.Text(label))
	toggle(n, "dt-perf-share", b.share)
	n.SetAttr("title", b.label+", "+ms(b.took)+" at "+ms(b.begin))
	return n
}

// fits reports whether b's label fits in it on a track of trackPoints.
func fits(b block, span time.Duration) bool {
	if span <= 0 {
		return false
	}
	width := trackPoints * float64(b.took) / float64(span)
	return width >= labelPoints*float64(len([]rune(b.label)))+8
}

// percent is part of whole as a CSS percentage.
func percent(part, whole time.Duration) string {
	if whole <= 0 {
		return "0%"
	}
	return strconv.FormatFloat(100*float64(part)/float64(whole), 'f', 3, 64) + "%"
}

// framePane is the details of the lane chosen, or the frame's numbers.
func (f *performance) framePane(fr profiler.Frame, lanes []*lane) *ui.Node {
	tabs := ui.Div(ui.Class("dt-perf-tabs"),
		f.paneTab("dt-perf-pane-lane", "Details", !f.frameTab, func() { f.frameTab = false }),
		f.paneTab("dt-perf-pane-frame", "This frame", f.frameTab, func() { f.frameTab = true }))
	content := ui.Div(ui.ID("dt-perf-details"), ui.Class("dt-perf-pane-body"))
	if f.frameTab {
		content.Append(frameNumbers(fr))
	} else {
		content.Append(laneDetails(findLane(lanes, f.lane))...)
	}
	return ui.Div(ui.Class("dt-perf-pane"), tabs, content)
}

func findLane(lanes []*lane, id string) *lane {
	for _, l := range lanes {
		if l.id == id {
			return l
		}
		if found := findLane(l.children, id); found != nil {
			return found
		}
	}
	return nil
}

// laneDetails tells of a lane chosen: what it is, when it began and how
// long it ran; or how to choose one.
func laneDetails(l *lane) []*ui.Node {
	if l == nil {
		return []*ui.Node{ui.Div(ui.Class("dt-perf-faint"), ui.Text("Click a row to see what it is."))}
	}
	var took time.Duration
	first := l.blocks[0].begin
	for _, b := range l.blocks {
		took += b.took
		first = min(first, b.begin)
	}
	nodes := []*ui.Node{
		ui.Div(ui.Class("dt-perf-title"), ui.Text(l.name)),
		ui.Div(ui.Class("dt-perf-facts"),
			ui.Span(ui.Class("dt-perf-faint"), ui.Text("Took")), ui.Span(ui.Text(ms(took)+", in this frame")),
			ui.Span(ui.Class("dt-perf-faint"), ui.Text("Starts at")), ui.Span(ui.Text(ms(first))),
			ui.Span(ui.Class("dt-perf-faint"), ui.Text("Holds")), ui.Span(ui.Text(plural(len(l.children), "row")))),
	}
	if l.tone == gpuTone {
		nodes = append(nodes, ui.Div(ui.Class("dt-perf-faint"), ui.Text(
			"The GPU's own times, read back a few frames later, placed after the frame's CPU work; "+
				"each pass from when the one before it ended, as the GPU overlaps them.")))
	}
	return nodes
}

// frameNumbers are what a frame took where and what it touched.
func frameNumbers(fr profiler.Frame) *ui.Node {
	facts := ui.Div(ui.Class("dt-perf-facts"))
	for _, fact := range [][2]string{
		{"Frame", ms(fr.Took)},
		{scriptPlace, ms(fr.Script)},
		{"Style", ms(fr.Style)},
		{"Layout", ms(fr.Layout)},
		{"Paint", ms(fr.Paint)},
		{gpuPlace, ms(fr.GPU)},
		{"Pictures decoded on it", ms(fr.Decode)},
		{"Garbage collection", ms(fr.GC)},
		{"Elements restyled", strconv.Itoa(fr.Restyled)},
		{"Boxes laid out", strconv.Itoa(fr.LaidOut)},
		{"Pictures arrived", strconv.Itoa(fr.Pictures)},
		{"Requests that ended", strconv.Itoa(len(fr.Requests))},
	} {
		facts.Append(ui.Span(ui.Class("dt-perf-faint"), ui.Text(fact[0])), ui.Span(ui.Text(fact[1])))
	}
	return facts
}

// frameStatus is the status bar under a frame: its CPU and GPU time and
// what it touched.
func frameStatus(fr profiler.Frame) string {
	cpu := fr.Script + fr.Style + fr.Layout + fr.Paint + fr.Decode
	gc := "no GC"
	if fr.GC > 0 {
		gc = "GC " + ms(fr.GC)
	}
	return "CPU " + ms(cpu) + " · GPU " + ms(fr.GPU) + " · restyled " + strconv.Itoa(fr.Restyled) +
		" · laid out " + strconv.Itoa(fr.LaidOut) + " · " + plural(fr.Pictures, "picture") + " · " + gc
}
