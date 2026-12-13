package profiler_test

import (
	"bytes"
	"reflect"
	"testing"
	"time"

	"github.com/google/pprof/profile"

	"github.com/lantervale/light/internal/profiler"
)

func ms(v float64) time.Duration { return time.Duration(v * float64(time.Millisecond)) }

// recorded is a recording of two frames of a page with a backdrop blur,
// the second slow with a picture.
func recorded() *profiler.Recording {
	return &profiler.Recording{
		Level:   profiler.Touched,
		Address: "https://www.imdb.com/",
		Frames: []profiler.Frame{
			{
				At: 0, Took: ms(8), Paint: ms(0.5), GPU: ms(7),
				Runs: []profiler.Run{
					{ID: 1, Kind: "paint", Begin: ms(1), Took: ms(0.5)},
					{ID: 2, Parent: 1, Kind: "paint", Name: "div.hero", Begin: ms(1.1), Took: ms(0.3)},
				},
				Passes: []profiler.Pass{
					{Name: "effects backdrop-filter div.hero", Begin: ms(0), End: ms(5)},
					{Name: "pass backdrop-filter div.hero", Begin: ms(5), End: ms(5.5)},
					{Name: "2d window", Begin: ms(5.5), End: ms(7)},
					{Name: "frame", End: ms(7)},
				},
			},
			{
				At: ms(16), Took: ms(24), Paint: ms(0.4), GPU: ms(7), Pictures: 1, Decode: ms(3),
				Runs: []profiler.Run{
					{ID: 1, Kind: "decode", Name: "poster.jpg", Begin: ms(0.2), Took: ms(3)},
					{ID: 2, Kind: "paint", Begin: ms(4), Took: ms(0.4)},
				},
				Passes: []profiler.Pass{
					{Name: "effects backdrop-filter div.hero", Begin: ms(0), End: ms(5)},
					{Name: "frame", End: ms(5)},
				},
				Entries: []profiler.Entry{{Kind: "timer", Name: "imdb.js:4812", Begin: ms(3.5), Took: ms(1)}},
			},
		},
	}
}

func TestTheCostsOfARecordingAddUpWhatEachThingTookAcrossItsFrames(t *testing.T) {
	costs := recorded().Costs()
	first := costs[0]
	want := profiler.Cost{Where: "GPU", What: "backdrop-filter div.hero", Total: ms(10.5), Frames: 2}
	if first != want {
		t.Fatalf("the costliest is %+v, want %+v", first, want)
	}
	if got := first.PerFrame(); got != ms(5.25) {
		t.Errorf("a frame's share is %v", got)
	}
	found := map[string]profiler.Cost{}
	for _, c := range costs {
		found[c.Where+" "+c.What] = c
	}
	for _, key := range []string{"Picture poster.jpg", "Script timer imdb.js:4812", "Paint div.hero", "GPU Page picture"} {
		if _, ok := found[key]; !ok {
			t.Errorf("no row %q among %v", key, costs)
		}
	}
	if _, ok := found["GPU frame"]; ok {
		t.Error("the frame's whole is not a cost of its own")
	}
}

func TestThePartOfARecordingCostsWhatItsOwnFramesTook(t *testing.T) {
	rec := recorded()
	part := profiler.CostsOf(rec.Frames[1:])
	for _, c := range part {
		if c.Frames > 1 {
			t.Fatalf("a cost of one frame counts %d frames: %+v", c.Frames, c)
		}
	}
	if whole := rec.Costs(); len(whole) < len(part) {
		t.Fatalf("a part has more costs (%d) than the whole (%d)", len(part), len(whole))
	}
	if none := profiler.CostsOf(nil); len(none) != 0 {
		t.Fatalf("no frames cost %v", none)
	}
}

func TestARecordingSavedInAProfileIsReadBackWhole(t *testing.T) {
	var cpu bytes.Buffer
	if err := (&profile.Profile{
		SampleType: []*profile.ValueType{{Type: "cpu", Unit: "nanoseconds"}},
		PeriodType: &profile.ValueType{Type: "cpu", Unit: "nanoseconds"},
	}).Write(&cpu); err != nil {
		t.Fatal(err)
	}
	rec := recorded()
	saved, err := profiler.Save(cpu.Bytes(), rec)
	if err != nil {
		t.Fatal(err)
	}
	if _, unread := profile.ParseData(saved); unread != nil {
		t.Fatalf("pprof can no longer read the file: %v", unread)
	}
	back, profileBack, err := profiler.Open(saved)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, rec) {
		t.Fatalf("read back %+v\nwant %+v", back, rec)
	}
	if len(profileBack) == 0 {
		t.Error("the CPU profile is lost")
	}
}

func TestAProfileWithoutARecordingOpensAsNone(t *testing.T) {
	var cpu bytes.Buffer
	if err := (&profile.Profile{
		SampleType: []*profile.ValueType{{Type: "cpu", Unit: "nanoseconds"}},
		PeriodType: &profile.ValueType{Type: "cpu", Unit: "nanoseconds"},
	}).Write(&cpu); err != nil {
		t.Fatal(err)
	}
	if _, _, err := profiler.Open(cpu.Bytes()); err == nil {
		t.Fatal("a plain CPU profile opens as a recording")
	}
}

func TestOverlappingGPUPassesCountEachMomentOnce(t *testing.T) {
	rec := &profiler.Recording{Frames: []profiler.Frame{{
		Passes: []profiler.Pass{
			{Name: "effects blur div.a", Begin: ms(0), End: ms(4)},
			{Name: "effects blur div.a", Begin: ms(1), End: ms(5)},
			{Name: "2d window", Begin: ms(4.5), End: ms(6)},
			{Name: "frame", End: ms(6)},
		},
	}}}
	var total time.Duration
	found := map[string]time.Duration{}
	for _, c := range rec.Costs() {
		total += c.Total
		found[c.What] = c.Total
	}
	if total != ms(6) {
		t.Fatalf("the passes add up to %v over a frame of 6 ms: %v", total, found)
	}
	if found["blur div.a"] != ms(5) || found["Page picture"] != ms(1) {
		t.Fatalf("each pass counts its own moments: %v", found)
	}
}

func TestAPassIsGroupedByWhatItDrawsAndNamedByWhatItDoes(t *testing.T) {
	for name, want := range map[string][2]string{
		"pass backdrop-filter div.hero":                                 {"backdrop-filter div.hero", "draw"},
		"effects backdrop-filter div.hero":                              {"backdrop-filter div.hero", "effect"},
		"effects backdrop-filter div.hero · blur horizontal, step 4 px": {"backdrop-filter div.hero", "blur horizontal, step 4 px"},
		"pass 2d window": {"Page picture", "draw"},
	} {
		if what, does := profiler.PassWhat(name), profiler.PassDoes(name); what != want[0] || does != want[1] {
			t.Errorf("%q reads %q, %q; want %q", name, what, does, want)
		}
	}
}
