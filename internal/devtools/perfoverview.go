package devtools

import (
	"strconv"
	"time"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/profiler"
)

// showOverview is a recording's overview: its frames as bars, the input,
// network and garbage collection under them, what it spent time on and
// the details of what is chosen.
func (f *performance) showOverview(r *profiler.Recorder) {
	frames := r.Frames()
	save := f.p.Button(SaveID, "Save .pprof", f.saveProfile)
	fill(f.bar,
		f.recordButton(),
		f.reloadButton(),
		ui.Div(ui.Class("dt-rule")),
		f.p.Button(ClearID, "Clear", func() {
			r.Clear()
			f.opened = overview
		}),
		ui.Div(ui.Class("dt-space")),
		ui.Span(ui.Class("dt-perf-faint"), ui.Text(recordedFor(frames))),
		save)
	costs := r.Shown().Costs()
	fill(f.body,
		f.chartRow(frames),
		f.track("Input", inputTrack, frames),
		f.track("Network", "network", frames),
		f.track("GC", "gc", frames),
		ui.Div(ui.Class("dt-perf-split"), f.costTable(costs, len(frames)), f.overviewPane(r, costs, len(frames))))
	f.p.SetFoot(overviewStatus(frames))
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

// chartRow is the frames' chart with its scale; a click on a bar opens
// its frame.
func (f *performance) chartRow(frames []profiler.Frame) *ui.Node {
	axis := ui.Div(ui.Class("dt-perf-axis"),
		ui.Span(ui.Text("Frames")),
		ui.Span(ui.Class("dt-perf-slow"), ui.Text(ms(profiler.Budget))),
		ui.Span(ui.Text("0")))
	chart := f.picture(ChartID, chartSVG(frames))
	chart.AddClass("dt-perf-chart")
	var holder *ui.Node
	holder = ui.Div(ui.Class("dt-perf-chartbox"), ui.TabIndex(0), chart,
		ui.OnClick(func() { f.openAt(holder, len(frames)) }))
	return ui.Div(ui.Class("dt-perf-chartrow"), axis, holder)
}

// openAt opens the frame whose bar is under the pointer on the chart
// holds, of n.
func (f *performance) openAt(chart *ui.Node, n int) {
	box, ok := f.p.doc.BoxOf(chart)
	if !ok || n == 0 || f.p.host.Pointer == nil || box.W <= 0 {
		return
	}
	at, _ := f.p.host.Pointer()
	i := int((at.X - box.X) / box.W * float32(n))
	f.opened = min(max(i, 0), n-1)
	f.lane = ""
	f.p.Refresh()
}

// track is a row under the chart: its name and its marks.
func (f *performance) track(name, which string, frames []profiler.Frame) *ui.Node {
	return ui.Div(ui.Class("dt-perf-track"),
		ui.Span(ui.Class("dt-perf-track-name"), ui.Text(name)),
		f.picture("dt-perf-track-"+which, trackSVG(frames, which)))
}

// costTable lists what the recording spent time on, the costliest first,
// the chosen row marked: a click chooses one.
func (f *performance) costTable(costs []profiler.Cost, frames int) *ui.Node {
	table := ui.Div(ui.ID("dt-perf-costs"), ui.Class("dt-perf-costs"),
		costRow("dt-perf-head", "Where", "What", "Per frame ▾", "Total", "Frames"))
	for i, c := range costs {
		choose := ui.OnClick(func() {
			f.cost = i
			f.p.Refresh()
		})
		row := costRow("dt-perf-cost", c.Where, c.What, ms(c.PerFrame()), seconds(c.Total), strconv.Itoa(c.Frames),
			ui.TabIndex(0), choose)
		toggle(row, "dt-chosen", i == f.cost)
		table.Append(row)
	}
	if len(costs) == 0 {
		table.Append(ui.Div(ui.Class("dt-none"), ui.Text(waitingText(frames))))
	}
	return table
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
		ui.Span(ui.Class("dt-perf-where"), ui.Text(where)),
		ui.Span(ui.Class("dt-perf-what"), ui.Text(what)),
		ui.Span(ui.Class("dt-perf-num"), ui.Text(perFrame)),
		ui.Span(ui.Class("dt-perf-num", "dt-perf-faint"), ui.Text(total)),
		ui.Span(ui.Class("dt-perf-num", "dt-perf-faint"), ui.Text(frames)),
	}
	all = append(all, args...)
	return ui.Div(all...)
}

// overviewPane is the details of the chosen cost, or the Go functions the
// recording's CPU profile spent most in.
func (f *performance) overviewPane(r *profiler.Recorder, costs []profiler.Cost, frames int) *ui.Node {
	tabs := ui.Div(ui.Class("dt-perf-tabs"),
		f.paneTab("dt-perf-pane-details", "Details", !f.goTab, func() { f.goTab = false }),
		f.paneTab("dt-perf-pane-go", "Go call tree", f.goTab, func() { f.goTab = true }))
	content := ui.Div(ui.ID("dt-perf-details"), ui.Class("dt-perf-pane-body"))
	switch {
	case f.goTab:
		content.Append(functionRows(r)...)
	case f.cost < len(costs):
		content.Append(costDetails(costs, f.cost, frames)...)
	}
	return ui.Div(ui.Class("dt-perf-pane"), tabs, content)
}

func (f *performance) paneTab(id, label string, chosen bool, do func()) *ui.Node {
	tab := f.p.Button(id, label, do)
	tab.AddClass("dt-perf-tab")
	toggle(tab, "dt-chosen", chosen)
	return tab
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
		ui.Div(ui.Class("dt-perf-mono"), ui.Text(c.What)),
		ui.Div(ui.Class("dt-perf-facts"),
			ui.Span(ui.Class("dt-perf-faint"), ui.Text("Where")), ui.Span(ui.Text(c.Where)),
			ui.Span(ui.Class("dt-perf-faint"), ui.Text("Per frame")), ui.Span(ui.Text(ms(c.PerFrame())+" a frame")),
			ui.Span(ui.Class("dt-perf-faint"), ui.Text("Total")), ui.Span(ui.Text(seconds(c.Total))),
			ui.Span(ui.Class("dt-perf-faint"), ui.Text("Frames")),
			ui.Span(ui.Text(strconv.Itoa(c.Frames)+" of "+strconv.Itoa(frames))),
			ui.Span(ui.Class("dt-perf-faint"), ui.Text("Share of "+c.Where)), ui.Span(ui.Text(strconv.Itoa(share)+"%"))),
		ui.Div(ui.Class("dt-perf-faint"), ui.Text(whereSays[c.Where])),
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

// functionRows are the costliest Go functions of the recording's CPU
// profile, under a head, or why there are none.
func functionRows(r *profiler.Recorder) []*ui.Node {
	if r.Recording() {
		return []*ui.Node{ui.Div(ui.Class("dt-none"), ui.Text("The call tree comes when the recording stops."))}
	}
	if err := r.Err(); err != nil {
		return []*ui.Node{ui.Div(ui.Class("dt-none"), ui.Text("No CPU profile: "+err.Error()))}
	}
	rows := []*ui.Node{functionRow("dt-perf-fn-head", "Self", "Total", "Function", "")}
	for _, fn := range r.Top() {
		rows = append(rows, functionRow("dt-perf-fn", ms(fn.Flat), ms(fn.Cum), fn.Short(), fn.Name))
	}
	return rows
}

func functionRow(class, self, total, name, full string) *ui.Node {
	row := ui.Div(ui.Class(class),
		ui.Span(ui.Class("dt-perf-num"), ui.Text(self)),
		ui.Span(ui.Class("dt-perf-num"), ui.Text(total)),
		ui.Span(ui.Class("dt-perf-fn-name"), ui.Text(name)))
	if full != "" {
		row.SetAttr("title", full)
	}
	return row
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
