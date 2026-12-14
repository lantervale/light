package devtools

import (
	"strconv"
	"time"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/profiler"
)

// detail is one choice of how much a recording keeps, what it adds and
// what it costs.
type detail struct {
	level      profiler.Level
	name, what string
	cost       string
}

//nolint:gochecknoglobals // the choices, in the order they show
var details = []detail{
	{profiler.Frames, "Frames", "each frame’s script, style, layout, paint and GPU time", "lightest"},
	{profiler.Touched, "Frames and what they touched",
		"and the subtrees laid out, stacking contexts painted, GPU passes by element", "a little more, for timing"},
	{profiler.Functions, "Everything, with JS functions",
		"and the functions under each script entry, sampled by V8", "heaviest: scripts a little slower"},
}

// showEmpty is the tab before a recording: a faded picture of what one
// shows, and over it Record, its shortcut, the choice of detail and the
// last recording to open again.
func (f *performance) showEmpty(r *profiler.Recorder) {
	fill(f.bar, f.recordButton(), f.reloadButton())
	big := f.p.Button("dt-perf-big", "", f.toggle)
	big.AddClass("dt-perf-big")
	big.Append(ui.Span(ui.Class("dt-perf-big-dot")))
	front := ui.Div(ui.ID("dt-perf-empty"), ui.Class("dt-perf-front"),
		big,
		ui.Div(ui.Class("dt-perf-big-label"), ui.Span(ui.Text("Record")), ui.Span(ui.Class("dt-kbd"), ui.Text("Space"))),
		ui.Div(ui.Class("dt-perf-intro"), ui.Text("Then use the page as you would: scroll, click, let it load. "+
			"Stop, and every frame is here, with what it spent on scripts, style, layout, paint and the GPU, and why.")),
		ui.Div(ui.Class("dt-perf-links"),
			f.p.Button("dt-perf-reload-link", "Reload and record", f.reloadAndRecord),
			ui.Span(ui.Text("·")),
			f.p.Button("dt-perf-open", "Open a .pprof", f.openProfile)),
		f.levelChoice(),
		f.lastRecording(r))
	fill(f.body, ui.Div(ui.Class("dt-perf-stage"), f.preview(), ui.Div(ui.Class("dt-perf-veil")), front))
	f.p.SetFoot("Space starts and stops a recording while the pointer is over the panel")
}

func (f *performance) openProfile() {
	if f.p.host.OpenProfile != nil {
		f.p.host.OpenProfile()
	}
}

// levelChoice lists the levels, the chosen one marked.
func (f *performance) levelChoice() *ui.Node {
	list := ui.Div(ui.ID("dt-perf-levels"), ui.Class("dt-perf-levels"))
	for i, l := range details {
		row := f.p.Button("dt-perf-level-"+strconv.Itoa(i), "", func() { f.level = l.level })
		row.AddClass("dt-perf-level")
		row.Append(
			ui.Span(ui.Class("dt-perf-radio")),
			ui.Div(ui.Class("dt-perf-level-text"),
				ui.Span(ui.Text(l.name)),
				ui.Span(ui.Class("dt-perf-faint"), ui.Text(l.what))),
			ui.Span(ui.Class("dt-perf-faint"), ui.Text(l.cost)))
		toggle(row, "dt-chosen", l.level == f.level)
		list.Append(row)
	}
	return ui.Div(ui.Class("dt-perf-detail"), ui.Div(ui.Class("dt-perf-detail-head"), ui.Text("Detail to record")), list)
}

// lastRecording offers the recording Clear put away, nothing when none.
func (f *performance) lastRecording(r *profiler.Recorder) *ui.Node {
	last := r.Last()
	if last == nil {
		return ui.Div(ui.ID("dt-perf-last"), ui.Class("away"))
	}
	n := len(last.Frames)
	took := time.Duration(0)
	if n > 0 {
		took = last.Frames[n-1].At
	}
	text := "Last recording: " + plural(n, "frame") + " over " + seconds(took) + ", " + last.Began.Format("15:04")
	return ui.Div(ui.ID("dt-perf-last"), ui.Class("dt-perf-links"),
		ui.Span(ui.Text(text)),
		f.p.Button("dt-perf-reopen", "Open it again", func() {
			r.Reopen()
			f.opened = overview
		}))
}

// preview is a faded picture of the overview's bars and lanes, behind the
// choice.
func (f *performance) preview() *ui.Node {
	return f.picture("dt-perf-preview", previewSVG())
}
