package devtools

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/profiler"
)

// showOverview is a recording's overview: its frames as bars, the input,
// network and garbage collection under them, what the frames shown spent
// time on and the details of what is chosen. The wheel and a drag zoom
// and pan the frames shown, and the costs follow them.
func (f *performance) showOverview(r *profiler.Recorder) {
	frames := r.Frames()
	whole := float64(len(frames))
	shown := f.overWin.in(whole)
	visible := framesIn(frames, shown)
	save := f.p.Button(SaveID, "Save .pprof", f.saveProfile)
	fill(f.bar,
		f.recordButton(),
		f.reloadButton(),
		html.Div(ui.Class("dt-rule")),
		f.p.Button(ClearID, "Clear", func() {
			r.Clear()
			f.opened, f.overWin, f.selected = overview, window{}, overview
		}),
		html.Div(ui.Class("dt-space")),
		html.Span(ui.ID("dt-perf-range"), ui.Class("dt-perf-faint"), ui.Text(rangeText(frames, shown))),
		f.resetButton(&f.overWin, whole),
		save)
	costs := profiler.CostsOf(visible)
	chart := f.chartRow(frames, shown)
	fill(f.body,
		chart,
		f.track("Input", inputTrack, frames, shown),
		f.track("Network", "network", frames, shown),
		f.track("GC", "gc", frames, shown),
		html.Div(ui.Class("dt-perf-split"), f.costTable(costs, len(visible)), f.overviewPane(r, costs, len(visible))))
	f.area = zoomArea{across: f.chart, whole: whole, win: &f.overWin}
	f.p.SetFoot(overviewStatus(visible))
}

// framesIn are the frames a window over them shows, whole or in part.
func framesIn(frames []profiler.Frame, shown window) []profiler.Frame {
	lo, hi := frameRange(len(frames), shown)
	return frames[lo:hi]
}

// frameRange is the first frame a window shows and the one after its
// last.
func frameRange(n int, shown window) (int, int) {
	lo := min(max(int(math.Floor(shown.from)), 0), n)
	hi := min(max(int(math.Ceil(shown.to)), lo), n)
	return lo, hi
}

// rangeText says how many frames a recording holds over how long, and
// which it shows when zoomed.
func rangeText(frames []profiler.Frame, shown window) string {
	all := recordedFor(frames)
	if !shown.zoomed(float64(len(frames))) {
		return all
	}
	lo, hi := frameRange(len(frames), shown)
	return "Frames " + strconv.Itoa(lo+1) + "–" + strconv.Itoa(hi) + " of " + strconv.Itoa(len(frames)) + " · " +
		seconds(frames[hi-1].At-frames[lo].At+frames[lo].Took)
}

func (f *performance) saveProfile() {
	if f.p.host.SaveProfile != nil {
		f.p.host.SaveProfile()
	}
}

// recordedFor says how many frames a recording holds over how long.
func recordedFor(frames []profiler.Frame) string {
	if len(frames) == 0 {
		return "Recording…"
	}
	return plural(len(frames), "frame") + " · " + seconds(frames[len(frames)-1].At)
}

// chartRow is the frames' chart with its scale, a band and a tip over
// the frame under the pointer; a click on a bar chooses its frame, a
// double click opens it.
func (f *performance) chartRow(frames []profiler.Frame, shown window) *ui.Node {
	top := chartScale(framesIn(frames, shown))
	budget := strconv.FormatFloat(100*float64(profiler.Budget)/float64(top), 'f', 2, 64) + "%"
	axis := html.Div(ui.Class("dt-perf-axis"),
		html.Span(ui.Text("Frames")),
		html.Span(ui.ID("dt-perf-budget-label"), ui.Class("dt-perf-slow", "dt-perf-budget-label"),
			css.Style("bottom: "+budget), ui.Text(ms(profiler.Budget))),
		html.Span(ui.Text("0")))
	chart := f.picture(ChartID, chartSVG(frames, shown, f.selected))
	chart.AddClass("dt-perf-chart")
	f.hover = html.Div(ui.ID("dt-perf-hover"), ui.Class("dt-perf-hover", "dt-hidden"))
	f.tip = html.Div(ui.ID("dt-perf-tip"), ui.Class("dt-perf-tip", "dt-hidden"))
	f.hovered = overview
	f.chart = html.Div(ui.ID("dt-perf-chartbox"), ui.Class("dt-perf-chartbox"), ui.TabIndex(0), chart, f.hover, f.tip,
		ui.OnClick(func() { f.clickChart(frames) }))
	return html.Div(ui.Class("dt-perf-chartrow"), axis, f.chart)
}

// clickChart chooses the frame under the pointer, or opens it on a
// double click; a drag's release is no click.
func (f *performance) clickChart(frames []profiler.Frame) {
	if f.swallowed() {
		return
	}
	i := f.frameAt(len(frames))
	if i < 0 {
		return
	}
	if f.clickedTwice("frame/" + strconv.Itoa(i)) {
		f.opened, f.lane, f.frameWin = i, "", window{}
	} else {
		f.selected = i
	}
	f.p.Refresh()
}

// frameAt is the frame under the pointer on the chart, of n, -1 when the
// pointer is not over it.
func (f *performance) frameAt(n int) int {
	box, ok := f.p.doc.BoxOf(f.chart)
	if !ok || n == 0 || f.p.host.Pointer == nil || box.W <= 0 {
		return -1
	}
	at, _ := f.p.host.Pointer()
	if !box.Contains(at) {
		return -1
	}
	shown := f.overWin.in(float64(n))
	i := int(shown.from + float64((at.X-box.X)/box.W)*(shown.to-shown.from))
	return min(max(i, 0), n-1)
}

// followHover moves the band and the tip to the frame under the pointer,
// or hides them, changing those two elements alone.
func (f *performance) followHover(frames []profiler.Frame) {
	if f.chart == nil || f.hover == nil {
		return
	}
	i := f.frameAt(len(frames))
	if f.drag.moved {
		i = overview
	}
	if i == f.hovered {
		return
	}
	f.hovered = i
	toggle(f.hover, "dt-hidden", i < 0)
	toggle(f.tip, "dt-hidden", i < 0)
	if i < 0 {
		return
	}
	shown := f.overWin.in(float64(len(frames)))
	css.SetStyle(f.hover, "left: "+placed(float64(i), shown)+"; width: "+
		strconv.FormatFloat(100/(shown.to-shown.from), 'f', 3, 64)+"%")
	fr := frames[i]
	f.tip.SetText(frameTip(i, fr))
	side := "left: " + placed(float64(i)+1, shown)
	if float64(i)-shown.from > (shown.to-shown.from)/2 {
		side = "right: " + placed(shown.to-float64(i)+shown.from, shown)
	}
	css.SetStyle(f.tip, side)
}

// frameTip tells of frame i under the pointer: its number, what it took,
// and on the CPU and the GPU.
func frameTip(i int, fr profiler.Frame) string {
	cpu := fr.Script + fr.Style + fr.Layout + fr.Paint + fr.Decode
	return "Frame " + strconv.Itoa(i+1) + " · " + ms(fr.Took) + " · CPU " + ms(cpu) + " · GPU " + ms(fr.GPU)
}

// track is a row under the chart: its name and its marks over the frames
// shown.
func (f *performance) track(name, which string, frames []profiler.Frame, shown window) *ui.Node {
	return html.Div(ui.Class("dt-perf-track"),
		html.Span(ui.Class("dt-perf-track-name"), ui.Text(name)),
		f.picture("dt-perf-track-"+which, trackSVG(frames, which, shown)))
}

func waitingText(frames int) string {
	if frames == 0 {
		return "The frames come in as the page draws."
	}
	return "Nothing of the page's took time yet."
}

// costRow is a row of the costs, with args.
func costRow(class, where, what, perFrame, total, frames string, args ...ui.Arg) *ui.Node {
	all := []ui.Arg{
		ui.Class(class),
		html.Span(ui.Class("dt-perf-where"), ui.Text(where)),
		html.Span(ui.Class("dt-perf-what"), ui.Text(what)),
		html.Span(ui.Class("dt-perf-num"), ui.Text(perFrame)),
		html.Span(ui.Class("dt-perf-num", "dt-perf-faint"), ui.Text(total)),
		html.Span(ui.Class("dt-perf-num", "dt-perf-faint"), ui.Text(frames)),
	}
	all = append(all, args...)
	return html.Div(all...)
}

// overviewPane is the details of the chosen cost, or the Go functions the
// recording's CPU profile spent most in.
func (f *performance) overviewPane(r *profiler.Recorder, costs []profiler.Cost, frames int) *ui.Node {
	tabs := html.Div(ui.Class("dt-perf-tabs"),
		f.paneTab("dt-perf-pane-details", "Details", !f.goTab, func() { f.goTab = false }),
		f.paneTab("dt-perf-pane-go", "Go call tree", f.goTab, func() { f.goTab = true }))
	content := html.Div(ui.ID("dt-perf-details"), ui.Class("dt-perf-pane-body"))
	switch {
	case f.goTab:
		content.AddClass("dt-perf-flush")
		content.Append(f.functionRows(r)...)
	case f.selected >= 0 && f.selected < len(r.Frames()):
		content.Append(f.chosenFrame(r.Frames())...)
	case len(costs) > 0:
		content.Append(costDetails(costs, f.chosenCost(costs), frames)...)
	}
	return html.Div(ui.Class("dt-perf-pane"), tabs, content)
}

func (f *performance) paneTab(id, label string, chosen bool, do func()) *ui.Node {
	tab := f.p.Button(id, label, do)
	tab.AddClass("dt-perf-tab")
	toggle(tab, "dt-chosen", chosen)
	return tab
}

// chosenFrame tells of the frame chosen on the chart: what it took and
// touched, and a button that opens it.
func (f *performance) chosenFrame(frames []profiler.Frame) []*ui.Node {
	i := f.selected
	fr := frames[i]
	title := html.Span(ui.Text(fmt.Sprintf("Frame %d at %s, %s", i+1, seconds(fr.At), ms(fr.Took))))
	toggle(title, "dt-perf-slow", fr.Slow())
	open := f.p.Button(OpenFrameID, "Open frame ›", func() { f.opened, f.lane, f.frameWin = i, "", window{} })
	return []*ui.Node{html.Div(ui.Class("dt-perf-title"), title), frameNumbers(fr), open}
}

// costDetails tells of costs[at]: what it is, what it took a frame and in
// all, in how many frames, and its share of the time spent where it is.
func costDetails(costs []profiler.Cost, at, frames int) []*ui.Node {
	c := costs[at]
	var where time.Duration
	for _, other := range costs {
		if other.Where == c.Where {
			where += other.Total
		}
	}
	share := 0
	if where > 0 {
		share = int(100 * c.Total / where)
	}
	return []*ui.Node{
		html.Div(ui.Class("dt-perf-mono"), ui.Text(c.What)),
		html.Div(ui.Class("dt-perf-facts"),
			html.Span(ui.Class("dt-perf-faint"), ui.Text("Where")), html.Span(ui.Text(c.Where)),
			html.Span(ui.Class("dt-perf-faint"), ui.Text("Per frame")), html.Span(ui.Text(ms(c.PerFrame())+" a frame")),
			html.Span(ui.Class("dt-perf-faint"), ui.Text("Total")), html.Span(ui.Text(seconds(c.Total))),
			html.Span(ui.Class("dt-perf-faint"), ui.Text("Frames")),
			html.Span(ui.Text(strconv.Itoa(c.Frames)+" of "+strconv.Itoa(frames))),
			html.Span(ui.Class("dt-perf-faint"), ui.Text("Share of "+c.Where)), html.Span(ui.Text(strconv.Itoa(share)+"%"))),
		html.Div(ui.Class("dt-perf-faint"), ui.Text(whereSays[c.Where])),
	}
}

//nolint:gochecknoglobals // a table of what each place's time is
var whereSays = map[string]string{
	gpuPlace:    "Time the GPU spent drawing it, beside the CPU: a frame is as slow as the longer of the two.",
	"Paint":     "Time the CPU spent painting it into the frame's list for the GPU.",
	"Layout":    "Time the CPU spent laying its boxes out.",
	"Style":     "Time the CPU spent working out the styles of the elements that changed.",
	"Picture":   "Time the frame spent decoding a picture itself; fetched pictures decode beside the frames.",
	scriptPlace: "Time the page's scripts held the frame.",
	"GC":        "Time garbage collection paused light.",
}

// overviewStatus is the status bar under the overview: the slow frames,
// and what a frame took on the CPU and on the GPU on average.
func overviewStatus(frames []profiler.Frame) string {
	if len(frames) == 0 {
		return "Recording: use the page, then stop"
	}
	slow := 0
	var cpu, gpu time.Duration
	for _, fr := range frames {
		if fr.Slow() {
			slow++
		}
		cpu += fr.Script + fr.Style + fr.Layout + fr.Paint + fr.Decode
		gpu += fr.GPU
	}
	n := time.Duration(len(frames))
	return plural(slow, "frame") + " over " + ms(profiler.Budget) +
		" · CPU " + ms(cpu/n) + " a frame · GPU " + ms(gpu/n) + " a frame"
}
