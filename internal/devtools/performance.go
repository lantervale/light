package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/lantervale/ember/clock"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/profiler"
)

// The ids of the Performance tab's elements that its screen and tests
// name.
const (
	RecordID       = "dt-perf-record"
	ReloadRecordID = "dt-perf-reload"
	ClearID        = "dt-perf-clear"
	SaveID         = "dt-perf-save"
	ChartID        = "dt-perf-chart"
	AllFramesID    = "dt-perf-all"
	PreviousSlowID = "dt-perf-previous"
	NextSlowID     = "dt-perf-next"
	ResetZoomID    = "dt-perf-reset"
	OpenFrameID    = "dt-perf-open-frame"
)

// PerformanceTab is the Performance tab's ID: while it shows, the screen
// times the GPU already, so a recording has its times from its first
// frame.
const PerformanceTab = "performance"

const (
	// redrawEvery is how many frames the count of frames waits to change
	// while recording: each change is a cost of the recording that falls
	// in the frames it measures.
	redrawEvery = 30
	// overview is opened when the overview shows, not a frame.
	overview = -1
)

// performance is the Performance tab: before a recording, the choice of
// what to record; after, the overview of its frames and what they cost,
// and one frame opened into its lanes.
type performance struct {
	p     *Panel
	level profiler.Level
	// opened is the frame shown, overview for none; cost the key of the
	// costs chosen; lanes the frame's lanes opened, by id, and lane the
	// one chosen; frameTab whether the frame's pane shows its numbers,
	// goTab whether the overview's shows the Go call tree.
	opened int
	cost   string
	// order is the column the costs are sorted by.
	order    costOrder
	lanes    map[string]bool
	lane     string
	frameTab bool
	goTab    bool
	// unfolded are the rows of the Go call tree opened or folded by the
	// player, by their path.
	unfolded map[string]bool
	// pictures counts the pictures made, each served under a name of its
	// own, as a Document keeps a picture by its name.
	pictures int
	wait     int
	bar      *ui.Node
	body     *ui.Node
	// counter is the count of frames while recording.
	counter *ui.Node
	// frameWin is the part of the frame opened its view shows, in
	// milliseconds, overWin the part of the recording the overview shows,
	// in frames; an empty window shows the whole. area is where the
	// wheel and a drag zoom and pan the one shown.
	frameWin, overWin window
	area              zoomArea
	// trackWidth is how wide a lane's track was last laid out, in points.
	trackWidth float64
	// selected is the frame chosen on the overview's chart, overview for
	// none; chart is the chart's box, hover and tip the band and the tip
	// over the frame under the pointer, hovered that frame.
	selected   int
	sizes      perfSizes
	chart      *ui.Node
	hover, tip *ui.Node
	hovered    int
	// drag is a press that pans, held whether the main button was down
	// the frame before, dragged whether the last press was a drag, whose
	// click is then swallowed; lastClick and lastClickAt are the last
	// click, to tell a double click.
	drag        dragging
	held        bool
	dragged     bool
	lastClick   string
	lastClickAt time.Duration
}

//nolint:gochecknoinits // the registration of the Performance tab
func init() {
	Register(Tab{ID: PerformanceTab, Label: "Performance", Order: 250, Build: newPerformance,
		Icon: `<path d="M2.5 13.5h11M4 11V8M6.5 11V4.5M9 11V6.5M11.5 11V3"/>`})
}

// hatchName is the picture of the hatching that marks what is placed by
// its share, and hatchSVG it: a stripe across each 8 pixels.
const (
	hatchName = "dt-perf-hatch.svg"
	hatchSVG  = `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">` +
		`<rect width="8" height="8" fill="#fdf6e0"/><path d="M-2 2 2-2M0 8 8 0M6 10 10 6" stroke="#fbf0cc" ` +
		`stroke-width="3"/></svg>`
)

func newPerformance(p *Panel) Tool {
	p.host.Serve(hatchName, []byte(hatchSVG))
	f := &performance{p: p, level: profiler.Touched, opened: overview, lanes: map[string]bool{}, trackWidth: trackPoints,
		unfolded: map[string]bool{}, order: defaultOrder, selected: overview}
	f.sizes = newPerfSizes(p)
	f.bar = html.Div(ui.Class("dt-bar"))
	f.body = html.Div(ui.Class("dt-perf-view"))
	body := html.Div(ui.Class("dt-body", "dt-perf"), f.shortcut(), f.body)
	return Tool{Bar: f.bar, Body: body, Show: f.show, Update: f.update}
}

// shortcut is Space, which starts and stops a recording while the panel
// is open on this tab and the pointer is over it: elsewhere Space is the
// page's, to scroll. It is a menu never shown, as the console's keys.
func (f *performance) shortcut() *ui.Node {
	item := html.Div(ui.Attr("role", "menuitem"), ui.Attr("aria-keyshortcuts", "Space"), ui.Text("Record or stop"),
		ui.OnClick(func() {
			if f.spaceApplies() {
				f.toggle()
				f.p.Refresh()
			}
		}))
	return html.Div(ui.Class("away"), ui.Attr("role", "menu"), ui.Attr("aria-label", "Performance"), item)
}

// spaceApplies reports whether Space is the tab's: the panel open on it,
// the pointer over the panel.
func (f *performance) spaceApplies() bool {
	p := f.p
	if !p.state.Open || p.state.Shown() != PerformanceTab || p.host.Pointer == nil {
		return false
	}
	box, shown := p.doc.BoxOf(p.root)
	at, _ := p.host.Pointer()
	return shown && box.Contains(at)
}

// recorder is the panel's recorder, nil when its screen gave none.
func (f *performance) recorder() *profiler.Recorder { return f.p.host.Profiler }

func (f *performance) show() {
	r := f.recorder()
	if box, ok := f.p.doc.BoxOf(f.area.across); ok && f.area.win == &f.frameWin && box.W > 0 {
		f.trackWidth = float64(box.W)
	}
	f.area, f.chart, f.hover, f.tip = zoomArea{}, nil, nil, nil
	switch {
	case r == nil:
		fill(f.bar)
		fill(f.body, html.Div(ui.Class("dt-none"), ui.Text("This screen records nothing.")))
	case r.Recording():
		f.showRecording(r)
	case r.Shown() == nil:
		f.showEmpty(r)
	case f.opened != overview:
		f.showFrame(r)
	default:
		f.showOverview(r)
	}
	f.sizes.size(f.body)
}

// showRecording is the tab while it records: Stop, and how many frames
// so far. The frames are drawn once it stops, as drawing them now would
// cost the frames it measures.
func (f *performance) showRecording(r *profiler.Recorder) {
	f.counter = html.Span(ui.Class("dt-perf-faint"), ui.Text(recordedFor(r.Frames())))
	fill(f.bar, f.recordButton(), f.reloadButton(), html.Div(ui.Class("dt-space")), f.counter)
	fill(f.body, html.Div(ui.Class("dt-perf-recording"),
		html.Span(ui.Class("dt-perf-dot")),
		html.Span(ui.Text("Recording. Use the page as you would, then stop: every frame shows here."))))
	f.p.SetFoot("Space starts and stops a recording while the pointer is over the panel")
}

// update zooms and pans the chart shown by the wheel and a drag, and
// while recording counts the frames recorded so far every redrawEvery
// frames, changing that one text.
func (f *performance) update(shown bool) {
	r := f.recorder()
	if shown && r != nil && !r.Recording() {
		if f.follow(f.area) {
			f.p.Refresh()
		}
		if f.opened == overview && r.Shown() != nil {
			f.followHover(r.Frames())
		}
	}
	if !shown || r == nil || !r.Recording() || f.counter == nil {
		return
	}
	if f.wait--; f.wait > 0 {
		return
	}
	f.wait = redrawEvery
	f.counter.SetText(recordedFor(r.Frames()))
}

// toggle starts a recording, or stops the one under way.
func (f *performance) toggle() {
	r := f.recorder()
	if r == nil {
		return
	}
	if r.Recording() {
		r.Stop()
		f.opened, f.cost, f.overWin, f.selected = overview, "", window{}, overview
		return
	}
	f.start()
}

func (f *performance) start() {
	address := ""
	if f.p.host.Address != nil {
		address = f.p.host.Address()
	}
	f.recorder().Start(f.level, address, clock.Now())
	f.opened, f.cost, f.wait, f.overWin, f.selected = overview, "", 0, window{}, overview
}

// reloadAndRecord loads the page again and records it from the start.
func (f *performance) reloadAndRecord() {
	if f.recorder() == nil {
		return
	}
	if r := f.recorder(); r.Recording() {
		r.Stop()
	}
	f.start()
	if f.p.host.Reload != nil {
		f.p.host.Reload()
	}
}

// recordButton is Record, or Stop while recording: a round red dot and
// the word.
func (f *performance) recordButton() *ui.Node {
	label := "Record"
	if f.recorder().Recording() {
		label = "Stop"
	}
	button := f.p.Button(RecordID, "", f.toggle)
	button.AddClass("dt-perf-record")
	button.Append(html.Span(ui.Class("dt-perf-dot")), html.Span(ui.Text(label)))
	toggle(button, "dt-recording", f.recorder().Recording())
	return button
}

func (f *performance) reloadButton() *ui.Node {
	return f.p.Button(ReloadRecordID, "Reload and record", f.reloadAndRecord)
}

// picture serves an SVG picture under a name of its own and gives it,
// with args.
func (f *performance) picture(id, svg string, args ...ui.Arg) *ui.Node {
	f.pictures++
	name := "dt-perf-" + strconv.Itoa(f.pictures) + ".svg"
	f.p.host.Serve(name, []byte(svg))
	all := []ui.Arg{
		ui.ID(id),
		ui.Class("dt-perf-picture"),
		ui.Attr("src", name),
		ui.Attr("alt", ""),
	}
	all = append(all, args...)
	return html.Img(all...)
}

// ms is d in milliseconds, to a tenth.
func ms(d time.Duration) string {
	return strconv.FormatFloat(float64(d)/float64(time.Millisecond), 'f', 1, 64) + " ms"
}

// seconds is d in seconds, to a tenth.
func seconds(d time.Duration) string {
	return strconv.FormatFloat(d.Seconds(), 'f', 1, 64) + " s"
}

// plural is n and word, with an s when n is not one.
func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}
