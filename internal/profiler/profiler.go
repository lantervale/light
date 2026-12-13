// Package profiler records what the frames of a tab cost while the
// Performance tab of the developer tools records: each frame's time in
// scripts, style, layout, paint and on the GPU, and a CPU profile of
// light's Go over the same time, read back as its tree of calls.
package profiler

import (
	"bytes"
	"cmp"
	"fmt"
	"runtime/pprof"
	"slices"
	"strings"
	"time"

	"github.com/google/pprof/profile"
)

// cpuSamples is the type of a CPU profile's samples of time.
const cpuSamples = "cpu"

// Budget is a frame's share of a second at 60 frames a second: a frame
// that takes longer is slow.
const Budget = time.Second / 60

// Call is a Go function of a CPU profile where its caller called it:
// Self is the time spent in it, Total in it and what it called, Calls
// what it called, the costliest first.
type Call struct {
	Name        string
	Self, Total time.Duration
	Calls       []Call
}

// Short is c's name without the path of its package: the package's own
// name and the function's.
func (c Call) Short() string {
	return c.Name[strings.LastIndex(c.Name, "/")+1:]
}

// Recorder records frames and a CPU profile between Start and Stop, and
// keeps the recording after: to show, to save, to clear and to open
// again.
type Recorder struct {
	recording bool
	rec, last *Recording
	profile   bytes.Buffer
	profiled  bool
	tree      Call
	err       error
}

// Start clears the last recording and starts another of the page at
// address, keeping as much as level says. The frames are recorded even
// when the CPU profile cannot be, as when the process profiles itself
// already (EMBER_CPUPROFILE): Err then says why.
func (r *Recorder) Start(level Level, address string, now time.Time) {
	r.Clear()
	r.rec = &Recording{Level: level, Address: address, Began: now}
	r.profile.Reset()
	r.tree = Call{}
	r.err = pprof.StartCPUProfile(&r.profile)
	r.profiled = r.err == nil
	r.recording = true
}

// Add records f when recording.
func (r *Recorder) Add(f Frame) {
	if r.recording {
		r.rec.Frames = append(r.rec.Frames, f)
	}
}

// Stop ends the recording and reads its profile's tree of calls.
func (r *Recorder) Stop() {
	if !r.recording {
		return
	}
	r.recording = false
	if !r.profiled {
		return
	}
	pprof.StopCPUProfile()
	r.tree, r.err = CallTree(r.profile.Bytes())
}

// Recording reports whether r records.
func (r *Recorder) Recording() bool { return r.recording }

// Shown is the recording r holds, being made or done or opened, nil when
// it holds none.
func (r *Recorder) Shown() *Recording { return r.rec }

// Last is the recording Clear put away, to open again, nil for none.
func (r *Recorder) Last() *Recording { return r.last }

// Frames are the frames of the recording r holds, the first first.
func (r *Recorder) Frames() []Frame {
	if r.rec == nil {
		return nil
	}
	return r.rec.Frames
}

// Clear puts the recording r holds away, as the last one.
func (r *Recorder) Clear() {
	if r.recording {
		return
	}
	if r.rec != nil {
		r.last = r.rec
	}
	r.rec = nil
}

// Reopen shows the last recording again.
func (r *Recorder) Reopen() {
	if r.recording || r.last == nil {
		return
	}
	r.rec = r.last
}

// Profile is the CPU profile of the recording r holds, in pprof's format,
// nil while recording or when there was none.
func (r *Recorder) Profile() []byte {
	if r.recording || !r.profiled {
		return nil
	}
	return r.profile.Bytes()
}

// Saved is the recording r holds as a file to save: its CPU profile with
// the frames in it (Save). Nil while recording or without one.
func (r *Recorder) Saved() ([]byte, error) {
	if r.recording || r.rec == nil {
		return nil, nil
	}
	return Save(r.Profile(), r.rec)
}

// Load shows the recording a file Save wrote holds, its profile's tree
// of calls with it.
func (r *Recorder) Load(data []byte) error {
	if r.recording {
		return nil
	}
	rec, cpu, err := Open(data)
	if err != nil {
		return err
	}
	r.Clear()
	r.rec = rec
	r.profile.Reset()
	r.profile.Write(cpu)
	r.profiled = true
	r.tree, r.err = CallTree(cpu)
	return nil
}

// Tree is the recording's profile's tree of calls: a root holding all
// of its time, over the outermost functions.
func (r *Recorder) Tree() Call { return r.tree }

// Err is why the recording has no profile, or it could not be read.
func (r *Recorder) Err() error { return r.err }

// CallTree reads a CPU profile in pprof's format into its tree of calls:
// a root holding all its time, over the outermost functions of its
// samples, each over those it called.
func CallTree(data []byte) (Call, error) {
	p, err := profile.ParseData(data)
	if err != nil {
		return Call{}, fmt.Errorf("profiler: %w", err)
	}
	at := slices.IndexFunc(p.SampleType, func(v *profile.ValueType) bool { return v.Type == cpuSamples })
	if at < 0 {
		return Call{}, fmt.Errorf("profiler: the profile has no cpu samples")
	}
	root := &calling{}
	for _, s := range p.Sample {
		spent := time.Duration(s.Value[at])
		root.add(inC(frames(s)), spent)
	}
	return root.call(""), nil
}

// calling is a call of the tree as it is read: its time and its calls by
// name.
type calling struct {
	self, total time.Duration
	calls       map[string]*calling
}

// add counts spent in the stack under c, the innermost function first.
func (c *calling) add(stack []string, spent time.Duration) {
	c.total += spent
	if len(stack) == 0 {
		c.self += spent
		return
	}
	outer := stack[len(stack)-1]
	if c.calls == nil {
		c.calls = map[string]*calling{}
	}
	next := c.calls[outer]
	if next == nil {
		next = &calling{}
		c.calls[outer] = next
	}
	next.add(stack[:len(stack)-1], spent)
}

// call is c as a Call named name, its calls the costliest first.
func (c *calling) call(name string) Call {
	out := Call{Name: name, Self: c.self, Total: c.total}
	for callee, under := range c.calls {
		out.Calls = append(out.Calls, under.call(callee))
	}
	slices.SortFunc(out.Calls, func(a, b Call) int {
		if a.Total != b.Total {
			return cmp.Compare(b.Total, a.Total)
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return out
}

// unnamed is the name of what a sample spent where no function is
// named: in code without symbols, such as a library's.
const unnamed = "(no symbol)"

// frames is the names of the functions of a sample, the innermost
// first: unnamed for a place without one.
func frames(s *profile.Sample) []string {
	var names []string
	for _, l := range s.Location {
		names = append(names, locationNames(l)...)
	}
	return names
}

// externalCode is where the runtime puts what a thread it did not start
// ran, such as the GPU driver's or the script engine's, and outsideGo
// the name it is listed under: a profile cannot tell which thread.
const (
	externalCode = "runtime._ExternalCode"
	outsideGo    = "C threads outside Go"
)

// cgoCall is what names the Go function cgo makes for a C function:
// the package, then this, then the C function's name.
const cgoCall = "._Cfunc_"

// inC folds what a call into C ran, the frames without a name and
// cgo's own in the runtime, into one: "<package> (C): <function>", the
// package's own name and the C function's. A stack that calls no C is
// kept as it is.
func inC(names []string) []string {
	if slices.Contains(names, externalCode) {
		return []string{outsideGo}
	}
	at := slices.IndexFunc(names, func(name string) bool { return strings.Contains(name, cgoCall) })
	if at < 0 {
		return names
	}
	for _, inner := range names[:at] {
		if inner != unnamed && !strings.HasPrefix(inner, "runtime.") {
			return names
		}
	}
	pkg, function, _ := strings.Cut(names[at], cgoCall)
	call := pkg[strings.LastIndex(pkg, "/")+1:] + " (C): " + function
	return append([]string{call}, names[at+1:]...)
}

// locationNames are the functions at l, the innermost first, those
// inlined in it included; unnamed alone when it names none.
func locationNames(l *profile.Location) []string {
	var names []string
	for _, line := range l.Line {
		if line.Function != nil && line.Function.Name != "" {
			names = append(names, line.Function.Name)
		}
	}
	if len(names) == 0 {
		return []string{unnamed}
	}
	return names
}
