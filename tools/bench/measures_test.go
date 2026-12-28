package main

import (
	"math"
	"testing"
	"time"

	"github.com/lantervale/light/internal/profiler"
)

func TestARecordingIsMeasuredFrameByFrame(t *testing.T) {
	rec := &profiler.Recording{Frames: []profiler.Frame{
		{At: 0, Took: 10 * time.Millisecond, Style: 2 * time.Millisecond, Layout: time.Millisecond, Restyled: 3,
			Alloc: 3072, Repaints: map[string]int{"repaints: live": 2}},
		{At: 10 * time.Millisecond, Took: 20 * time.Millisecond, Paint: 4 * time.Millisecond, GPU: 2 * time.Millisecond,
			Repaints: map[string]int{"repaints: live": 1, "replays + live": 1}},
		{At: 30 * time.Millisecond, Took: 30 * time.Millisecond, GC: 3 * time.Millisecond, Restyled: 1},
	}}

	m, err := measureRecording(rec, nil)

	if err != nil {
		t.Fatal(err)
	}
	want := measures{
		MeasureFrames: 3, MeasureFrameMedian: 20, MeasureFrameP95: 30, MeasureStyle: 2.0 / 3, MeasureLayout: 1.0 / 3,
		MeasurePaint: 4.0 / 3, MeasureGPU: 2.0 / 3, MeasureGC: 1, MeasureRestyled: 4, MeasureAlloc: 1,
		MeasureRepaints: 4, "repaint.live": 3, "repaint.replays+live": 1,
	}
	for name, value := range want {
		if math.Abs(m[name]-value) > 1e-9 {
			t.Errorf("%s = %g, want %g", name, m[name], value)
		}
	}
	if _, cpu := m[MeasureCPU]; cpu {
		t.Error("no profile gives no CPU")
	}
	if span := recordingSpan(rec.Frames); span != 40*time.Millisecond {
		t.Errorf("span %v, want from the first frame's start to the last's end", span)
	}
}

func TestOneLargeFrameMovesTheMeanAllocationAndNotTheMedian(t *testing.T) {
	const kb = 1024
	rec := &profiler.Recording{Frames: []profiler.Frame{
		{Alloc: 80 * kb},
		{Alloc: 90 * kb},
		{Alloc: 5000 * kb, GC: time.Millisecond},
		{Alloc: 90 * kb},
		{Alloc: 100 * kb},
	}}

	m, err := measureRecording(rec, nil)

	if err != nil {
		t.Fatal(err)
	}
	if mean := m[MeasureAlloc]; mean != 1072 {
		t.Errorf("mean %g KB a frame, want 1072", mean)
	}
	if middle := m[MeasureAllocMedian]; middle != 90 {
		t.Errorf("median %g KB a frame, want 90", middle)
	}
}

func TestAnEmptyRecordingHasNoFrames(t *testing.T) {
	m, err := measureRecording(&profiler.Recording{}, nil)

	if err != nil || m[MeasureFrames] != 0 || len(m) != 1 {
		t.Errorf("measures %v (%v)", m, err)
	}
}

func TestPercentilesMediansAndSpreads(t *testing.T) {
	values := []float64{3, 1, 4, 1, 5, 9, 2, 6}

	if p := percentile(values, 50); p != 3 {
		t.Errorf("p50 %g", p)
	}
	if p := percentile(values, 95); p != 9 {
		t.Errorf("p95 %g", p)
	}
	if m := median(values); m != 3.5 {
		t.Errorf("median %g", m)
	}
	if m := median([]float64{7}); m != 7 {
		t.Errorf("one value's median %g", m)
	}
	if s := spread([]float64{100, 110, 90}); math.Abs(s-0.1) > 1e-9 {
		t.Errorf("spread %g, want a tenth", s)
	}
	if s := spread([]float64{5}); s != 0 {
		t.Errorf("one run spreads %g", s)
	}
	if s := spread([]float64{0, 0}); s != 0 {
		t.Errorf("a median of zero spreads %g", s)
	}
}
