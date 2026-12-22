package app

import (
	"math"
	"os"
	"runtime/metrics"
	"strings"
	"time"

	"github.com/lantervale/ember/clock"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/internal/profiler"
	"github.com/lantervale/light/internal/web"
)

// frameMark is what the Performance tab's recording read as the frame
// before began: when, and while a recording is under way (measured), how
// long the shown page's scripts had run, how long garbage collection
// had paused the program, how many bytes it had allocated, and how often
// the window had been drawn again for each of ember's reasons. The first
// frame of a recording only takes the mark the next is measured from.
type frameMark struct {
	at       time.Time
	measured bool
	scripted time.Duration
	gc       time.Duration
	alloc    uint64
	drawn    map[string]int
}

// recordFrame turns the measures a recording needs on or off as the
// Performance tab records or not, and gives the recording what the last
// frame cost the shown page. Each part is read as the frame's tick
// begins, so a part comes a frame after the time around it; the GPU's,
// as it times passes, a few frames after.
func (s *Screen) recordFrame() {
	now := clock.Now()
	recording := s.profiler.Recording()
	s.measureRecording(recording)
	before := s.lastFrame
	if !recording {
		s.lastFrame = frameMark{at: now}
		return
	}
	entries := s.takeEntries()
	s.lastFrame = s.measuredMark(now)
	if !before.measured {
		return
	}
	s.profiler.Add(s.frameSince(before, now, entries))
}

// measuredMark reads what a recorded frame is measured from at now: the
// runtime's and the World's counters, read only while a recording is
// under way, since a frame outside one must cost nothing for it.
func (s *Screen) measuredMark(now time.Time) frameMark {
	return frameMark{
		at:       now,
		measured: true,
		scripted: s.scriptTime(),
		gc:       gcPaused(),
		alloc:    allocated(),
		drawn:    s.drawnFor(),
	}
}

// frameSince is the frame from before to now: its costs, and as much of
// what it did as the recording's level keeps.
func (s *Screen) frameSince(before frameMark, now time.Time, entries []dom.Entry) profiler.Frame {
	rec := s.profiler.Shown()
	costs := s.pageCosts()
	f := profiler.Frame{
		At:       now.Sub(rec.Began),
		Took:     now.Sub(before.at),
		Script:   max(s.lastFrame.scripted-before.scripted, 0),
		Style:    costs.Style,
		Layout:   costs.Layout,
		Paint:    costs.Paint,
		GPU:      s.gpu,
		GC:       max(s.lastFrame.gc-before.gc, 0),
		Restyled: costs.Restyled,
		LaidOut:  costs.LaidOut,
		Pictures: costs.Pictures,
		Decode:   costs.Decode,
		Alloc:    s.lastFrame.alloc - min(s.lastFrame.alloc, before.alloc),
		Repaints: repaintsBetween(before.drawn, s.lastFrame.drawn),
		Inputs:   inputsOf(s.win.Input()),
		Requests: s.requestsBetween(before.at, now),
	}
	if rec.Level < profiler.Touched {
		return f
	}
	f.Runs = runsFrom(costs.Runs, before.at)
	f.Passes = passesFrom(s.gpuPasses)
	f.Entries = entriesFrom(entries, before.at)
	return f
}

// measureRecording turns on what a recording reads, or off once it
// stops: the GPU's timers, which also run while the Performance tab
// shows; the page's runs of work by element when the level keeps them;
// the notes of its scripts' entries, and their JS functions when the
// level keeps them. A page shown during the recording is measured from
// its first frame.
func (s *Screen) measureRecording(on bool) {
	level := profiler.Frames
	if rec := s.profiler.Shown(); on && rec != nil {
		level = rec.Level
	}
	if s.stats != nil {
		s.stats.TimeGPU(on || s.performanceShown())
	}
	if page := s.shownPage(); page != nil && page.Doc != nil {
		page.Doc.Profile(on && level >= profiler.Touched)
	}
	for _, live := range s.scriptedNow() {
		live.rt.ProfileEntries(on)
		live.rt.ProfileFunctions(on && level >= profiler.Functions)
	}
}

// performanceShown reports whether the developer tools show the
// Performance tab: the GPU's timers take a moment to report, so they
// run while it shows, before Record.
func (s *Screen) performanceShown() bool {
	state := s.tools.State()
	return state != nil && state.Open && state.Shown() == devtools.PerformanceTab
}

// scriptTime is how long the scripts of the shown page and its frames
// have run.
func (s *Screen) scriptTime() time.Duration {
	var spent time.Duration
	for _, live := range s.scriptedNow() {
		spent += live.rt.ScriptTime()
	}
	return spent
}

// takeEntries hands over the entries the shown page's scripts noted.
func (s *Screen) takeEntries() []dom.Entry {
	var entries []dom.Entry
	for _, live := range s.scriptedNow() {
		entries = append(entries, live.rt.Entries()...)
	}
	return entries
}

// scriptedNow are the running scripts of the shown page and its frames.
func (s *Screen) scriptedNow() []*running {
	session := s.session()
	var all []*running
	for _, live := range s.scripted(session.frames[s.shownPage()]) {
		if live.rt != nil {
			all = append(all, live)
		}
	}
	return all
}

// shownPage is the page the shown tab shows, nil for none.
func (s *Screen) shownPage() *web.Page {
	return s.session().pages[s.browser.Tab().Current()]
}

// pageCosts is what the shown page's document cost in the last frame it
// drew, none when no page is shown.
func (s *Screen) pageCosts() ui.Costs {
	page := s.shownPage()
	if page == nil || page.Doc == nil {
		return ui.Costs{}
	}
	return page.Doc.Costs()
}

// requestsBetween are the requests of the shown tab that ended after
// from, to to.
func (s *Screen) requestsBetween(from, to time.Time) []profiler.Request {
	var ended []profiler.Request
	for _, row := range s.session().log.Rows() {
		end := row.Started.Add(row.Took)
		if !row.Done || !end.After(from) || end.After(to) {
			continue
		}
		ended = append(ended, profiler.Request{Address: row.Address, Kind: row.Kind(), Took: row.Took})
	}
	return ended
}

// runsFrom are a frame's runs of work, each from the frame's start.
func runsFrom(runs []ui.Run, start time.Time) []profiler.Run {
	out := make([]profiler.Run, 0, len(runs))
	for _, r := range runs {
		out = append(out, profiler.Run{
			ID:     r.ID,
			Parent: r.Parent,
			Kind:   r.Kind,
			Name:   r.Name,
			Begin:  r.Began.Sub(start),
			Took:   r.Took,
		})
	}
	return out
}

// passesFrom are a frame's GPU passes as the recording keeps them.
func passesFrom(spans []world.GPUSpan) []profiler.Pass {
	out := make([]profiler.Pass, 0, len(spans))
	for _, span := range spans {
		out = append(out, profiler.Pass{Name: span.Name, Begin: span.Begin, End: span.End})
	}
	return out
}

// entriesFrom are a frame's script entries, each from the frame's start,
// named after the page's function that took most of it when its
// functions were sampled.
func entriesFrom(entries []dom.Entry, start time.Time) []profiler.Entry {
	out := make([]profiler.Entry, 0, len(entries))
	for _, e := range entries {
		shares, name := sharesOf(e.Functions, e.Took)
		out = append(out, profiler.Entry{
			Kind:      e.Kind,
			Name:      name,
			Begin:     e.Began.Sub(start),
			Took:      e.Took,
			Functions: shares,
		})
	}
	return out
}

// inputsOf is what in read this frame: the wheel, a click, typing.
func inputsOf(in *input.State) []string {
	var read []string
	if in.Wheel() != (geom.Vec2{}) {
		read = append(read, "wheel")
	}
	if in.Pressed(input.MouseLeft) {
		read = append(read, "click")
	}
	if len(in.Text()) > 0 {
		read = append(read, "type")
	}
	return read
}

// gcPauses is the runtime's measure of the program's pauses for garbage
// collection.
const gcPauses = "/sched/pauses/total/gc:seconds"

// heapAllocs is the runtime's count of bytes allocated on the heap.
const heapAllocs = "/gc/heap/allocs:bytes"

// drawnPrefix begins ember's counters of why a window was drawn again.
const drawnPrefix = "ui "

// gcPaused is how long garbage collection has paused the program so far,
// from the runtime's histogram of its pauses, each counted at the middle
// of its bucket.
func gcPaused() time.Duration {
	sample := []metrics.Sample{{Name: gcPauses}}
	metrics.Read(sample)
	if sample[0].Value.Kind() != metrics.KindFloat64Histogram {
		return 0
	}
	h := sample[0].Value.Float64Histogram()
	var seconds float64
	for i, n := range h.Counts {
		low, high := h.Buckets[i], h.Buckets[i+1]
		seconds += float64(n) * bucketMiddle(low, high)
	}
	return time.Duration(seconds * float64(time.Second))
}

// allocated is how many bytes the program has allocated on its heap since
// it started, as the runtime counts them.
func allocated() uint64 {
	sample := []metrics.Sample{{Name: heapAllocs}}
	metrics.Read(sample)
	if sample[0].Value.Kind() != metrics.KindUint64 {
		return 0
	}
	return sample[0].Value.Uint64()
}

// drawnFor is how often the World has drawn a window again for each of
// ember's reasons since it started: its "ui repaints: …" and "ui
// replays…" counters, by name without the "ui " in front.
func (s *Screen) drawnFor() map[string]int {
	if s.stats == nil {
		return nil
	}
	var drawn map[string]int
	for _, c := range s.stats.Counted() {
		if !strings.HasPrefix(c.Name, drawnPrefix) {
			continue
		}
		if drawn == nil {
			drawn = map[string]int{}
		}
		drawn[strings.TrimPrefix(c.Name, drawnPrefix)] = c.N
	}
	return drawn
}

// repaintsBetween is how often each reason drew the window again between
// two marks: the reasons whose count grew, nil for none.
func repaintsBetween(before, now map[string]int) map[string]int {
	var repaints map[string]int
	for name, n := range now {
		grew := n - before[name]
		if grew <= 0 {
			continue
		}
		if repaints == nil {
			repaints = map[string]int{}
		}
		repaints[name] = grew
	}
	return repaints
}

// bucketMiddle is the middle of a histogram's bucket, its finite end for
// one that runs to infinity.
func bucketMiddle(low, high float64) float64 {
	switch {
	case math.IsInf(low, -1):
		return high
	case math.IsInf(high, 1):
		return low
	}
	return (low + high) / 2
}

// gpuTime is what the GPU spent on a frame of those passes: from the
// beginning of the first to the end of the last, as they overlap. ember
// gives a frame's whole only when it has several passes.
func gpuTime(passes []world.GPUSpan) time.Duration {
	if len(passes) == 0 {
		return 0
	}

	begin, end := passes[0].Begin, passes[0].End
	for _, pass := range passes[1:] {
		begin = min(begin, pass.Begin)
		end = max(end, pass.End)
	}

	return end - begin
}

// saveProfile saves the Performance tab's recording, its CPU profile with
// the frames in it, to the downloads folder, as a download named after
// the site and the time.
func (s *Screen) saveProfile() {
	data, err := s.profiler.Saved()
	switch {
	case err != nil:
		s.tell("The recording could not be saved: " + err.Error())
		return
	case data == nil:
		s.tell("No recording to save: record one first")
		return
	}
	address := s.profiler.Shown().Address
	s.saves.Write(address, profileName(hostOf(address), s.opts.Now()), "application/octet-stream", data)
}

// profileName is the name of a recording of host saved at at.
func profileName(host string, at time.Time) string {
	if host = strings.ReplaceAll(host, ":", "-"); host == "" {
		host = "light"
	}
	return host + "-" + at.Format("20060102-150405") + ".pprof"
}

// askProfile asks the system which recording to show in the Performance
// tab, through its Open dialog: it opens once the person answers.
func (s *Screen) askProfile() {
	if s.profileAsked != nil {
		return
	}
	dialog := platform.NewOpenDialog()
	s.profileAsked = dialog
	s.win.Ask(dialog)
}

// openProfile shows the recording at the first of paths in the
// Performance tab, or says why it does not open; nothing when the person
// chose none.
func (s *Screen) openProfile(paths []string) {
	if len(paths) == 0 {
		return
	}
	data, err := os.ReadFile(paths[0])
	if err == nil {
		err = s.profiler.Load(data)
	}
	if err != nil {
		s.tell("The recording does not open: " + err.Error())
		return
	}
	s.tools.Refresh()
}
