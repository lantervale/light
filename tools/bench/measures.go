package main

import (
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/pprof/profile"

	"github.com/lantervale/light/internal/profiler"
)

// The measures of a scenario, as the report names them.
const (
	MeasureFrameMedian = "frame.median.ms"
	MeasureFrameP95    = "frame.p95.ms"
	MeasureStyle       = "style.ms"
	MeasureLayout      = "layout.ms"
	MeasurePaint       = "paint.ms"
	MeasureGPU         = "gpu.ms"
	MeasureGC          = "gc.ms"
	MeasureCPU         = "cpu.ms_per_s"
	MeasureRestyled    = "restyled"
	MeasureFrames      = "frames"
	MeasureShown       = "shown.ms"
	MeasureAlloc       = "alloc.kb"
	MeasureAllocMedian = "alloc.median.kb"
	MeasureRepaints    = "repaints"
	MeasureTail        = "tail.ms"
	// repaintPrefix begins the measures of a reason the window was drawn
	// again for, each the count over the scenario: "repaint.live" and
	// the others.
	repaintPrefix = "repaint."
)

// measureNames are the measures in the order the report shows them.
func measureNames() []string {
	return []string{
		MeasureFrameMedian, MeasureFrameP95, MeasureStyle, MeasureLayout, MeasurePaint, MeasureGPU, MeasureGC,
		MeasureCPU, MeasureAlloc, MeasureAllocMedian, MeasureRestyled, MeasureRepaints, MeasureFrames, MeasureShown,
		MeasureTail,
	}
}

// measures are the values of one scenario's run, by measure name.
type measures map[string]float64

// measureRecording reads the measures of a recording: the frames'
// times, what each stage took a frame on average, and light's CPU over
// the recording's span, from its profile.
func measureRecording(rec *profiler.Recording, cpu []byte) (measures, error) {
	m := measures{}
	frames := rec.Frames
	m[MeasureFrames] = float64(len(frames))
	if len(frames) == 0 {
		return m, nil
	}

	took := make([]float64, len(frames))
	allocated := make([]float64, len(frames))
	var style, layout, paint, gpu, gc time.Duration
	restyled, repaints := 0, 0
	for i, f := range frames {
		took[i] = ms(f.Took)
		style += f.Style
		layout += f.Layout
		paint += f.Paint
		gpu += f.GPU
		gc += f.GC
		restyled += f.Restyled
		allocated[i] = float64(f.Alloc) / 1024
		for reason, n := range f.Repaints {
			m[repaintPrefix+shortReason(reason)] += float64(n)
			repaints += n
		}
	}
	n := float64(len(frames))
	m[MeasureFrameMedian] = percentile(took, 50)
	m[MeasureFrameP95] = percentile(took, 95)
	m[MeasureStyle] = ms(style) / n
	m[MeasureLayout] = ms(layout) / n
	m[MeasurePaint] = ms(paint) / n
	m[MeasureGPU] = ms(gpu) / n
	m[MeasureGC] = ms(gc) / n
	m[MeasureRestyled] = float64(restyled)
	m[MeasureRepaints] = float64(repaints)
	m[MeasureAlloc] = sum(allocated) / n
	m[MeasureAllocMedian] = median(allocated)

	span := recordingSpan(frames)
	cpuTime, err := cpuOf(cpu)
	if err != nil {
		return nil, err
	}
	if span > 0 && len(cpu) > 0 {
		m[MeasureCPU] = ms(cpuTime) / span.Seconds()
	}

	return m, nil
}

// shortReason is ember's reason of a redraw as a measure names it:
// "repaints: live" is "live", "replays + live" is "replays+live".
func shortReason(reason string) string {
	reason = strings.TrimPrefix(reason, "repaints: ")
	reason = strings.ReplaceAll(reason, " + ", "+")
	reason = strings.ReplaceAll(reason, " ", "-")

	return reason
}

// recordingSpan is how long the frames of a recording cover: from the
// first's start to the last's end.
func recordingSpan(frames []profiler.Frame) time.Duration {
	if len(frames) == 0 {
		return 0
	}
	first := frames[0]
	last := frames[len(frames)-1]

	return last.At - first.At + first.Took
}

// cpuOf is the CPU time a profile holds: the sum of its cpu/nanoseconds
// samples; 0 for no profile.
func cpuOf(data []byte) (time.Duration, error) {
	if len(data) == 0 {
		return 0, nil
	}
	p, err := profile.ParseData(data)
	if err != nil {
		return 0, err
	}

	index := -1
	for i, st := range p.SampleType {
		if st.Type == "cpu" && st.Unit == "nanoseconds" {
			index = i
		}
	}
	if index < 0 {
		return 0, nil
	}
	var total int64
	for _, s := range p.Sample {
		total += s.Value[index]
	}

	return time.Duration(total), nil
}

// ms is d in milliseconds.
func ms(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}

// sum is the total of values.
func sum(values []float64) float64 {
	total := 0.0
	for _, v := range values {
		total += v
	}

	return total
}

// percentile is the p-th percentile of values, by the nearest rank.
func percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	rank := int(math.Ceil(p/100*float64(len(sorted)))) - 1
	rank = max(0, min(rank, len(sorted)-1))

	return sorted[rank]
}

// median is the middle of values.
func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	mid := len(sorted) / 2
	if len(sorted)%2 == 0 {
		return (sorted[mid-1] + sorted[mid]) / 2
	}

	return sorted[mid]
}

// spread is how far the runs of a measure stray from their median, as a
// share of it: the median absolute deviation over the median, 0 for one
// run or a median of 0.
func spread(values []float64) float64 {
	if len(values) < 2 {
		return 0
	}
	mid := median(values)
	if mid == 0 {
		return 0
	}
	deviations := make([]float64, len(values))
	for i, v := range values {
		deviations[i] = math.Abs(v - mid)
	}

	return median(deviations) / math.Abs(mid)
}
