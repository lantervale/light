package profiler_test

import (
	"bytes"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/pprof/profile"

	"github.com/lantervale/light/internal/profiler"
)

// sample is a stack of function names, the innermost first, and the
// time it was seen for.
type sample struct {
	spent time.Duration
	names []string
}

// written is a CPU profile of samples.
func written(t *testing.T, samples ...sample) []byte {
	t.Helper()
	p := &profile.Profile{
		SampleType: []*profile.ValueType{{Type: "samples", Unit: "count"}, {Type: "cpu", Unit: "nanoseconds"}},
		PeriodType: &profile.ValueType{Type: "cpu", Unit: "nanoseconds"},
		Period:     int64(10 * time.Millisecond),
	}
	functions := map[string]*profile.Function{}
	for _, taken := range samples {
		var locations []*profile.Location
		for _, name := range taken.names {
			f := functions[name]
			if f == nil {
				f = &profile.Function{ID: uint64(len(functions) + 1), Name: name}
				functions[name] = f
				p.Function = append(p.Function, f)
			}
			l := &profile.Location{ID: uint64(len(p.Location) + 1), Line: []profile.Line{{Function: f}}}
			p.Location = append(p.Location, l)
			locations = append(locations, l)
		}
		p.Sample = append(p.Sample, &profile.Sample{Location: locations, Value: []int64{1, int64(taken.spent)}})
	}
	var out bytes.Buffer
	if err := p.Write(&out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func tree(t *testing.T, data []byte) profiler.Call {
	t.Helper()
	root, err := profiler.CallTree(data)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// outline is a call tree as lines, each call indented under its caller,
// with its self and total time.
func outline(c profiler.Call) []string {
	var lines []string
	var walk func(calls []profiler.Call, depth int)
	walk = func(calls []profiler.Call, depth int) {
		for _, call := range calls {
			line := strings.Repeat("  ", depth) + call.Name + " " + call.Self.String() + "/" + call.Total.String()
			lines = append(lines, line)
			walk(call.Calls, depth+1)
		}
	}
	walk(c.Calls, 0)
	return lines
}

func TestTheCallTreeNestsEachFunctionUnderItsCallerTheCostliestFirst(t *testing.T) {
	data := written(t,
		sample{30 * time.Millisecond, []string{"paint", "draw", "main"}},
		sample{20 * time.Millisecond, []string{"layout", "draw", "main"}},
		sample{50 * time.Millisecond, []string{"script", "main"}},
		sample{10 * time.Millisecond, []string{"main"}},
	)
	root := tree(t, data)
	want := []string{
		"main 10ms/110ms",
		"  draw 0s/50ms",
		"    paint 30ms/30ms",
		"    layout 20ms/20ms",
		"  script 50ms/50ms",
	}
	if got := outline(root); !reflect.DeepEqual(got, want) {
		t.Fatalf("the tree is\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if root.Total != 110*time.Millisecond {
		t.Errorf("the root holds %v", root.Total)
	}
}

func TestARecursiveCallNestsInItself(t *testing.T) {
	data := written(t, sample{10 * time.Millisecond, []string{"walk", "walk", "main"}})
	want := []string{"main 0s/10ms", "  walk 0s/10ms", "    walk 10ms/10ms"}
	if got := outline(tree(t, data)); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestWhatRanWithoutANameCountsAsNoSymbol(t *testing.T) {
	data := written(t, sample{10 * time.Millisecond, []string{"", "main"}})
	want := []string{"main 0s/10ms", "  (no symbol) 10ms/10ms"}
	if got := outline(tree(t, data)); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestACallIntoCIsNamedByTheGoFunctionThatMadeIt(t *testing.T) {
	data := written(t, sample{30 * time.Millisecond, []string{
		"",
		"runtime.asmcgocall",
		"runtime.cgocall",
		"github.com/lantervale/ember/internal/wgpu._Cfunc_e_wgpuQueueWriteBuffer",
		"github.com/lantervale/ember/internal/wgpu.(*Device).WriteBuffer",
		"main",
	}})
	want := []string{
		"main 0s/30ms",
		"  github.com/lantervale/ember/internal/wgpu.(*Device).WriteBuffer 0s/30ms",
		"    wgpu (C): e_wgpuQueueWriteBuffer 30ms/30ms",
	}
	if got := outline(tree(t, data)); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestTimeInAThreadOutsideGoIsNamedSo(t *testing.T) {
	data := written(t, sample{20 * time.Millisecond, []string{"", "runtime._ExternalCode"}})
	want := []string{"C threads outside Go 20ms/20ms"}
	if got := outline(tree(t, data)); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestAFunctionIsShownByItsPackageAndName(t *testing.T) {
	for name, want := range map[string]string{
		"github.com/lantervale/ember/ui/paint.(*painter).stack": "paint.(*painter).stack",
		"runtime.cgocall": "runtime.cgocall",
		"(no symbol)":     "(no symbol)",
	} {
		if got := (profiler.Call{Name: name}).Short(); got != want {
			t.Errorf("%s reads %q, want %q", name, got, want)
		}
	}
}

func TestWhatIsNotAProfileIsRefused(t *testing.T) {
	if _, err := profiler.CallTree([]byte("not a profile")); err == nil {
		t.Fatal("no error")
	}
}

func TestAFrameOverTheBudgetIsSlow(t *testing.T) {
	if (profiler.Frame{Took: 16 * time.Millisecond}).Slow() {
		t.Error("a frame of 16 ms is slow")
	}
	if !(profiler.Frame{Took: 17 * time.Millisecond}).Slow() {
		t.Error("a frame of 17 ms is not slow")
	}
}

//go:noinline
func busy(until time.Time) {
	for time.Now().Before(until) {
		continue
	}
}

// reached reports whether a call named name is in c or under it.
func reached(c profiler.Call, name string) bool {
	if c.Name == name {
		return true
	}
	return slices.ContainsFunc(c.Calls, func(under profiler.Call) bool { return reached(under, name) })
}

func TestARecordingKeepsItsFramesAndProfilesWhatRanMeanwhile(t *testing.T) {
	var r profiler.Recorder
	r.Add(profiler.Frame{Took: time.Millisecond})
	r.Start(profiler.Touched, "https://site.test/", time.Now())
	if !r.Recording() {
		t.Fatal("not recording after Start")
	}
	r.Add(profiler.Frame{Took: 20 * time.Millisecond, Script: 5 * time.Millisecond})
	busy(time.Now().Add(300 * time.Millisecond))
	r.Stop()
	if err := r.Err(); err != nil {
		t.Fatal(err)
	}
	if r.Recording() {
		t.Fatal("recording after Stop")
	}
	want := []profiler.Frame{{Took: 20 * time.Millisecond, Script: 5 * time.Millisecond}}
	if got := r.Frames(); !reflect.DeepEqual(got, want) {
		t.Fatalf("the frames are %v, want the recording's alone", got)
	}
	if len(r.Profile()) == 0 {
		t.Fatal("no profile")
	}
	if !reached(r.Tree(), "github.com/lantervale/light/internal/profiler_test.busy") {
		t.Errorf("the busy function is not in the call tree:\n%s", strings.Join(outline(r.Tree()), "\n"))
	}
	r.Add(profiler.Frame{Took: time.Second})
	if len(r.Frames()) != 1 {
		t.Error("a frame was added after the recording stopped")
	}
}

func TestARecordingIsClearedReopenedSavedAndLoadedBack(t *testing.T) {
	var r profiler.Recorder
	r.Start(profiler.Frames, "https://site.test/", time.Now())
	r.Add(profiler.Frame{Took: 20 * time.Millisecond})
	busy(time.Now().Add(50 * time.Millisecond))
	r.Stop()
	saved, err := r.Saved()
	if err != nil {
		t.Fatal(err)
	}

	r.Clear()
	if r.Shown() != nil || r.Last() == nil {
		t.Fatal("Clear does not put the recording away as the last")
	}
	r.Reopen()
	if r.Shown() == nil || len(r.Frames()) != 1 {
		t.Fatal("Reopen does not show the last recording again")
	}

	var other profiler.Recorder
	if unread := other.Load(saved); unread != nil {
		t.Fatal(unread)
	}
	if got := other.Shown(); got == nil || got.Address != "https://site.test/" || len(got.Frames) != 1 {
		t.Fatalf("the file opens as %+v", got)
	}
	if other.Profile() == nil {
		t.Error("its CPU profile is not opened with it")
	}
}
