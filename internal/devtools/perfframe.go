package devtools

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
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
	whole := float64(frameSpan(fr, lanes)) / float64(time.Millisecond)
	shown := f.frameWin.in(whole)
	f.showFrameBar(frames, fr, whole)
	marks := html.Div(ui.Class("dt-perf-marks"))
	view := html.Div(ui.ID("dt-perf-frameview"), ui.Class("dt-perf-frameview"),
		f.ruler(marks, shown),
		f.laneRows(lanes, shown),
		frameLegend(fr))
	fill(f.body, html.Div(ui.Class("dt-perf-split"), view, f.framePane(fr, lanes)))
	f.area = zoomArea{across: marks, down: view, whole: whole, win: &f.frameWin}
	f.p.SetFoot(frameStatus(fr))
}

// frameLegend says how a frame's JS functions are placed: when V8
// sampled them, or, in a recording that does not know, by their share of
// the entry, hatched.
func frameLegend(fr profiler.Frame) *ui.Node {
	for _, e := range fr.Entries {
		if len(e.Functions) > 0 && !timed(e.Functions) {
			return html.Div(ui.Class("dt-perf-legend"),
				html.Span(ui.Class("dt-perf-hatch")),
				html.Span(ui.Text("JS functions: placed by their share of the entry, not at the moment they ran")))
		}
	}
	return html.Div(ui.Class("dt-perf-legend"),
		html.Span(ui.Class("dt-perf-sampled-mark")),
		html.Span(ui.Text("JS functions: placed when V8 sampled them, about once a millisecond")))
}

func (f *performance) showFrameBar(frames []profiler.Frame, fr profiler.Frame, whole float64) {
	took := html.Span(ui.Text(ms(fr.Took)))
	toggle(took, "dt-perf-slow", fr.Slow())
	title := fmt.Sprintf("Frame %d at %s", f.opened+1, seconds(fr.At))
	fill(f.bar,
		f.p.Button(AllFramesID, "‹ All frames", func() { f.opened = overview }),
		html.Div(ui.Class("dt-rule")),
		html.Span(ui.ID("dt-perf-frame-title"), ui.Class("dt-perf-title"), ui.Text(title)),
		took,
		html.Div(ui.Class("dt-space")),
		f.resetButton(&f.frameWin, whole),
		f.p.Button(PreviousSlowID, "‹ Previous slow", func() { f.openSlow(frames, -1) }),
		f.p.Button(NextSlowID, "Next slow ›", func() { f.openSlow(frames, 1) }))
}

// openSlow opens the slow frame before the one opened, or after, step
// saying which; the one opened stays when there is none.
func (f *performance) openSlow(frames []profiler.Frame, step int) {
	for i := f.opened + step; i >= 0 && i < len(frames); i += step {
		if frames[i].Slow() {
			f.opened, f.lane, f.frameWin = i, "", window{}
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

// shareLanes are the functions sampled in an entry that began at begin
// and took took, each opening into what it called: placed when they ran
// when the recording knows, by their shares of it otherwise.
func shareLanes(parent string, shares []profiler.Share, begin, took time.Duration) []*lane {
	if len(shares) == 0 {
		return nil
	}
	if timed(shares) {
		return sampledLanes(parent, shares, begin)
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

// timed reports whether each of shares tells when it ran.
func timed(shares []profiler.Share) bool {
	for _, s := range shares {
		if len(s.Ran) == 0 {
			return false
		}
	}
	return true
}

// sampledLanes are functions placed when V8 sampled them in an entry
// that began at begin, each opening into what it called.
func sampledLanes(parent string, shares []profiler.Share, begin time.Duration) []*lane {
	row := &lane{id: parent + "-fns", name: "functions · sampled", tone: "sampled"}
	for i, s := range shares {
		label := strconv.Itoa(int(100*s.Share)) + "% " + s.Name
		for _, ran := range s.Ran {
			row.blocks = append(row.blocks, block{label: label, begin: begin + ran.Begin, took: ran.Took})
		}
		row.children = append(row.children, shareLanes(parent+"-"+strconv.Itoa(i), s.Children, begin, 0)...)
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

// ruler marks the milliseconds of the part of the frame shown, a tick
// as often as their labels leave room for (tickStep), into marks.
func (f *performance) ruler(marks *ui.Node, shown window) *ui.Node {
	span := msDuration(shown.to - shown.from)
	step := tickStep(span, f.trackWidth)
	first := time.Duration(math.Ceil(shown.from/msOf(step))) * step
	for at := first; msOf(at) <= shown.to; at += step {
		mark := html.Span(ui.Class("dt-perf-mark"), css.Style("left: "+placed(msOf(at), shown)),
			ui.Text(tickLabel(at, step)))
		marks.Append(mark)
	}
	name := html.Span(ui.Class("dt-perf-lane-name"), ui.Text("ms · wheel zooms, drag pans"))
	return html.Div(ui.Class("dt-perf-ruler"), name, marks)
}

// msOf is d in milliseconds, msDuration the other way.
func msOf(d time.Duration) float64       { return float64(d) / float64(time.Millisecond) }
func msDuration(v float64) time.Duration { return time.Duration(v * float64(time.Millisecond)) }

// placed is where at is across the part shown, as a CSS percentage.
func placed(at float64, shown window) string {
	width := shown.to - shown.from
	if width <= 0 {
		return "0%"
	}
	return strconv.FormatFloat(100*(at-shown.from)/width, 'f', 3, 64) + "%"
}

// resetButton shows the whole again when win shows less of it, else is
// nothing.
func (f *performance) resetButton(win *window, whole float64) *ui.Node {
	if !win.zoomed(whole) {
		return html.Span()
	}
	return f.p.Button(ResetZoomID, "Reset zoom", func() { *win = window{} })
}

// laneRows are the lanes shown, those opened shown with what they hold.
func (f *performance) laneRows(lanes []*lane, shown window) *ui.Node {
	rows := html.Div(ui.ID("dt-perf-lanes"), ui.Class("dt-perf-lanes"))
	var walk func(ls []*lane, depth int)
	walk = func(ls []*lane, depth int) {
		for _, l := range ls {
			rows.Append(f.laneRow(l, depth, shown))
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
func (f *performance) laneRow(l *lane, depth int, shown window) *ui.Node {
	arrow := ""
	if len(l.children) > 0 {
		arrow = "▸"
		if f.lanes[l.id] {
			arrow = "▾"
		}
	}
	name := html.Div(ui.Class("dt-perf-lane-name"), css.Style("padding-left: "+strconv.Itoa(6+14*depth)+"px"),
		html.Span(ui.Class("dt-perf-arrow"), ui.Text(arrow)), html.Span(ui.Text(l.name)))
	if l.hint != "" {
		name.SetAttr("title", l.hint)
	}
	track := html.Div(ui.Class("dt-perf-lane-track"))
	if budget := msOf(profiler.Budget); budget >= shown.from && budget <= shown.to {
		track.Append(html.Div(ui.Class("dt-perf-budget"), css.Style("left: "+placed(budget, shown))))
	}
	var drawn []int
	for i, b := range l.blocks {
		if msOf(b.begin+b.took) < shown.from || msOf(b.begin) > shown.to {
			continue
		}
		track.Append(f.blockNode(b, l.tone, shown))
		drawn = append(drawn, i)
	}
	choose := ui.OnClick(func() {
		if f.swallowed() {
			return
		}
		if at := f.blockAt(track, drawn); at >= 0 && f.clickedTwice(l.id+"/"+strconv.Itoa(at)) {
			f.fit(l.blocks[at])
			f.p.Refresh()
			return
		}
		f.choose(l)
	})
	row := html.Div(ui.ID("dt-perf-lane-"+l.id), ui.Class("dt-perf-lane"), ui.TabIndex(0), name, track, choose)
	toggle(row, "dt-chosen", l.id == f.lane)
	return row
}

// blockSlack is how far beside a block a click still lands on it, in
// points: a block of a moment is a sliver.
const blockSlack = 3

// blockAt is the place among its lane's blocks of the one under the
// pointer on track, whose blocks drawn are those places; -1 for none.
func (f *performance) blockAt(track *ui.Node, drawn []int) int {
	if f.p.host.Pointer == nil {
		return -1
	}
	at, _ := f.p.host.Pointer()
	nth := 0
	for _, n := range track.Children() {
		if !n.HasClass("dt-perf-block") {
			continue
		}
		box, ok := f.p.doc.BoxOf(n)
		if ok && nth < len(drawn) && at.X >= box.X-blockSlack && at.X <= box.X+box.W+blockSlack &&
			at.Y >= box.Y && at.Y <= box.Y+box.H {
			return drawn[nth]
		}
		nth++
	}
	return -1
}

// choose chooses a lane, and opens or folds it when it holds more.
func (f *performance) choose(l *lane) {
	if len(l.children) > 0 {
		f.lanes[l.id] = !f.lanes[l.id]
	}
	f.lane = l.id
	f.p.Refresh()
}

// fitMargin is how much of a block's length the view leaves on each side
// of it when it fits the view to it.
const fitMargin = 0.05

// fit shows b, the view's width its length and a margin on each side.
func (f *performance) fit(b block) {
	from, to := msOf(b.begin), msOf(b.begin+b.took)
	margin := max((to-from)*fitMargin, 0.01)
	f.frameWin = window{from: from - margin, to: to + margin}.held(f.area.whole)
}

// trackPoints is how many points wide a lane's track is before its first
// layout, and labelPoints a character of a label: a block shows its label
// when it fits (fits).
const (
	trackPoints = 840
	labelPoints = 6.5
)

// blockNode is a block on its lane's track within the part shown, its
// label in it when it fits and over it with the pointer always.
func (f *performance) blockNode(b block, tone string, shown window) *ui.Node {
	width := shown.to - shown.from
	style := "left: " + placed(msOf(b.begin), shown) + "; width: " +
		strconv.FormatFloat(100*max(msOf(b.took), width/1000)/width, 'f', 3, 64) + "%"
	label := ""
	if fits(b, width, f.trackWidth) {
		label = b.label
	}
	n := html.Div(ui.Class("dt-perf-block", "dt-perf-"+tone), css.Style(style), ui.Text(label))
	toggle(n, "dt-perf-labelled", label != "")
	toggle(n, "dt-perf-share", b.share)
	n.SetAttr("title", b.label+", "+ms(b.took)+" at "+ms(b.begin)+" · double-click to fit")
	return n
}

// fits reports whether b's label fits in it on a track of points showing
// span milliseconds.
func fits(b block, span, points float64) bool {
	if span <= 0 {
		return false
	}
	width := points * msOf(b.took) / span
	return width >= labelPoints*float64(len([]rune(b.label)))+8
}

// framePane is the details of the lane chosen, or the frame's numbers.
func (f *performance) framePane(fr profiler.Frame, lanes []*lane) *ui.Node {
	tabs := html.Div(ui.Class("dt-perf-tabs"),
		f.paneTab("dt-perf-pane-lane", "Details", !f.frameTab, func() { f.frameTab = false }),
		f.paneTab("dt-perf-pane-frame", "This frame", f.frameTab, func() { f.frameTab = true }))
	content := html.Div(ui.ID("dt-perf-details"), ui.Class("dt-perf-pane-body"))
	if f.frameTab {
		content.Append(frameNumbers(fr))
	} else {
		content.Append(laneDetails(findLane(lanes, f.lane))...)
	}
	return html.Div(ui.Class("dt-perf-pane"), tabs, content)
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
		return []*ui.Node{html.Div(ui.Class("dt-perf-faint"), ui.Text("Click a row to see what it is."))}
	}
	var took time.Duration
	first := l.blocks[0].begin
	for _, b := range l.blocks {
		took += b.took
		first = min(first, b.begin)
	}
	nodes := []*ui.Node{
		html.Div(ui.Class("dt-perf-title"), ui.Text(l.name)),
		html.Div(ui.Class("dt-perf-facts"),
			html.Span(ui.Class("dt-perf-faint"), ui.Text("Took")), html.Span(ui.Text(ms(took)+", in this frame")),
			html.Span(ui.Class("dt-perf-faint"), ui.Text("Starts at")), html.Span(ui.Text(ms(first))),
			html.Span(ui.Class("dt-perf-faint"), ui.Text("Holds")), html.Span(ui.Text(plural(len(l.children), "row")))),
	}
	if l.tone == gpuTone {
		nodes = append(nodes, html.Div(ui.Class("dt-perf-faint"), ui.Text(
			"The GPU's own times, read back a few frames later, placed after the frame's CPU work; "+
				"each pass from when the one before it ended, as the GPU overlaps them.")))
	}
	return nodes
}

// frameNumbers are what a frame took where and what it touched.
func frameNumbers(fr profiler.Frame) *ui.Node {
	facts := html.Div(ui.Class("dt-perf-facts"))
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
		{"Allocated", kilobytes(fr.Alloc)},
		{"Drawn again for", repaintsOf(fr)},
	} {
		facts.Append(html.Span(ui.Class("dt-perf-faint"), ui.Text(fact[0])), html.Span(ui.Text(fact[1])))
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

// kilobytes prints bytes in kilobytes, one decimal.
func kilobytes(n uint64) string {
	return strconv.FormatFloat(float64(n)/1024, 'f', 1, 64) + " kB"
}

// repaintsOf names why the window was drawn again in the frame, each
// reason with its count, by name; "nothing" for a frame not drawn again.
func repaintsOf(fr profiler.Frame) string {
	if len(fr.Repaints) == 0 {
		return "nothing"
	}
	names := make([]string, 0, len(fr.Repaints))
	for name := range fr.Repaints {
		names = append(names, name)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, name := range names {
		parts = append(parts, name+" "+strconv.Itoa(fr.Repaints[name]))
	}
	return strings.Join(parts, ", ")
}
