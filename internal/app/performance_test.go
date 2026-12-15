package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/internal/profiler"
)

func TestThePerformanceTabRecordsTheFramesAndSavesThemInTheProfile(t *testing.T) {
	now := time.Date(2026, time.December, 13, 15, 30, 5, 0, time.UTC)
	s := showWith(t, Options{Downloads: t.TempDir(), Now: func() time.Time { return now }})
	s.toggleTools()
	s.frame()
	s.click("dt-tab-performance")
	s.click(devtools.RecordID)
	s.until("frames are recorded", func() bool { return len(s.profiler.Frames()) >= 20 })
	s.click(devtools.RecordID)

	frames := s.profiler.Frames()
	// Each frame runs from the one before it, so the frames follow on one
	// another. A frame can read 0: Go's clock on Windows only moves with
	// the system's timer tick, half a millisecond or more, and the test's
	// frames come faster than that; the recording as a whole takes time.
	for i, f := range frames {
		if f.Took < 0 || (i > 0 && f.At != frames[i-1].At+f.Took) {
			t.Fatalf("frame %d of %d took %v at %v, after a frame at %v", i, len(frames), f.Took, f.At, frames[max(i-1, 0)].At)
		}
	}
	if last := frames[len(frames)-1]; last.At <= frames[0].At {
		t.Fatalf("the recording's %d frames span no time, from %v to %v", len(frames), frames[0].At, last.At)
	}
	if got := s.profiler.Shown().Level; got != profiler.Touched {
		t.Fatalf("the recording keeps level %d, the default is Touched", got)
	}
	if s.stats != nil && !s.stats.GPUTimed() {
		t.Error("the GPU is not timed while the Performance tab shows")
	}

	s.click(devtools.SaveID)
	file := filepath.Join(s.opts.Downloads, "home-20261213-153005.pprof")
	s.until("the recording is saved", func() bool {
		_, err := os.Stat(file)
		return err == nil
	})
	s.settled()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := profiler.Open(data)
	if err != nil {
		t.Fatalf("the file saved does not open as a recording: %v", err)
	}
	if len(rec.Frames) != len(frames) {
		t.Fatalf("the file holds %d frames of %d", len(rec.Frames), len(frames))
	}

	s.click("dt-tab-network")
	s.frame()
	if s.stats != nil && s.stats.GPUTimed() {
		t.Error("the GPU is still timed once another tab shows")
	}
}

func TestARecordingIsOpenedFromAFileInThePerformanceTab(t *testing.T) {
	rec := &profiler.Recording{Level: profiler.Frames, Address: "https://site.test/",
		Frames: []profiler.Frame{{At: 16 * time.Millisecond, Took: 30 * time.Millisecond}}}
	data, err := profiler.Save(nil, rec)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "site.pprof")
	if unwritten := os.WriteFile(path, data, 0o600); unwritten != nil {
		t.Fatal(unwritten)
	}
	s := showWith(t, Options{Downloads: t.TempDir()})
	s.toggleTools()
	s.frame()
	s.click("dt-tab-performance")
	s.openProfile([]string{path})
	s.frame()
	if got := s.profiler.Shown(); got == nil || got.Address != "https://site.test/" {
		t.Fatalf("the tab shows %+v", got)
	}
	if !s.visible(devtools.ChartID) {
		t.Fatal("the opened recording is not shown")
	}
}

func TestAFrameOutsideARecordingMeasuresNothing(t *testing.T) {
	s := showWith(t, Options{Downloads: t.TempDir()})
	s.frame()

	allocs := testing.AllocsPerRun(20, s.recordFrame)

	if s.lastFrame.measured {
		t.Error("a frame outside a recording took a measured mark")
	}
	if allocs > 0 {
		t.Errorf("a frame outside a recording allocates %.1f times for the Performance tab", allocs)
	}
}
