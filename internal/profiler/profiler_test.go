package profiler_test

import (
	"bytes"
	"reflect"
	"slices"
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

func top(t *testing.T, data []byte, shown int) []profiler.Function {
	t.Helper()
	functions, err := profiler.Top(data, shown)
	if err != nil {
		t.Fatal(err)
	}
	return functions
}

func TestTheTopFunctionsAreThoseThatSpentTheMostInThemselves(t *testing.T) {
	data := written(t,
		sample{30 * time.Millisecond, []string{"paint", "draw", "main"}},
		sample{20 * time.Millisecond, []string{"layout", "draw", "main"}},
		sample{50 * time.Millisecond, []string{"script", "main"}},
	)
	want := []profiler.Function{
		{Name: "script", Flat: 50 * time.Millisecond, Cum: 50 * time.Millisecond},
		{Name: "paint", Flat: 30 * time.Millisecond, Cum: 30 * time.Millisecond},
	}
	if got := top(t, data, 2); !reflect.DeepEqual(got, want) {
		t.Fatalf("the top two are %v, want %v", got, want)
	}

	all := top(t, data, 10)
	if len(all) != 5 {
		t.Fatalf("%d functions, want 5", len(all))
	}
	if draw := (profiler.Function{Name: "draw", Cum: 50 * time.Millisecond}); all[3] != draw {
		t.Errorf("draw reads %v, want %v: what it called counts in its cum", all[3], draw)
	}
	if all[4].Cum != 100*time.Millisecond {
		t.Errorf("main, under all, reads %v", all[4])
	}
}

func TestAFunctionCalledAgainInItsStackCountsOnce(t *testing.T) {
	data := written(t, sample{10 * time.Millisecond, []string{"walk", "walk", "walk", "main"}})
	want := profiler.Function{Name: "walk", Flat: 10 * time.Millisecond, Cum: 10 * time.Millisecond}
	if got := top(t, data, 1); len(got) != 1 || got[0] != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestWhatRanWithoutANameCountsAsNoSymbol(t *testing.T) {
	data := written(t, sample{10 * time.Millisecond, []string{"", "main"}})
	want := profiler.Function{Name: "(no symbol)", Flat: 10 * time.Millisecond, Cum: 10 * time.Millisecond}
	if got := top(t, data, 1); len(got) != 1 || got[0] != want {
		t.Fatalf("got %v, want %v", got, want)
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
	all := top(t, data, 10)
	want := profiler.Function{Name: "wgpu (C): e_wgpuQueueWriteBuffer", Flat: 30 * time.Millisecond,
		Cum: 30 * time.Millisecond}
	if all[0] != want {
		t.Fatalf("the C call reads %v, want %v", all[0], want)
	}
	for _, f := range all {
		if f.Name == "runtime.cgocall" || f.Name == "(no symbol)" {
			t.Errorf("%s is listed apart from the call it made", f.Name)
		}
	}
}

func TestTimeInAThreadOutsideGoIsNamedSo(t *testing.T) {
	data := written(t, sample{20 * time.Millisecond, []string{"", "runtime._ExternalCode"}})
	want := []profiler.Function{{Name: "C threads outside Go", Flat: 20 * time.Millisecond, Cum: 20 * time.Millisecond}}
	if got := top(t, data, 5); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestAFunctionIsShownByItsPackageAndName(t *testing.T) {
	for name, want := range map[string]string{
		"github.com/lantervale/ember/ui/paint.(*painter).stack": "paint.(*painter).stack",
		"runtime.cgocall": "runtime.cgocall",
		"(no symbol)":     "(no symbol)",
	} {
		if got := (profiler.Function{Name: name}).Short(); got != want {
			t.Errorf("%s reads %q, want %q", name, got, want)
		}
	}
}

func TestWhatIsNotAProfileIsRefused(t *testing.T) {
	if _, err := profiler.Top([]byte("not a profile"), 5); err == nil {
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

func TestARecordingKeepsItsFramesAndProfilesWhatRanMeanwhile(t *testing.T) {
	var r profiler.Recorder
	r.Add(profiler.Frame{Took: time.Millisecond})
	r.Start(profiler.Touched, "https://site.test/", time.Now())
	if !r.Recording() {
		t.Fatal("not recording after Start")
	}
	r.Add(profiler.Frame{Took: 20 * time.Millisecond, Script: 5 * time.Millisecond})
	busy(time.Now().Add(300 * time.Millisecond))
	r.Stop(50)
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
	var names []string
	for _, f := range r.Top() {
		names = append(names, f.Name)
	}
	if !slices.Contains(names, "github.com/lantervale/light/internal/profiler_test.busy") {
		t.Errorf("the busy function is not among %v", names)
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
	r.Stop(10)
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
