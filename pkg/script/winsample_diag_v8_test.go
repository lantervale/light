//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script_test

import (
	"runtime"
	"testing"
	"time"

	v8 "github.com/lantervale/v8go-tommie"
)

// Diagnostic for #227, never merged: where a sampled entry's time goes.
func TestDiagnoseASampledEntrysCost(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	for _, opts := range []v8.CPUProfilerOptions{
		{EagerLogging: true, RecordSamples: true},
		{EagerLogging: true},
		{},
	} {
		iso := v8.NewIsolate()
		ctx := v8.NewContext(iso)
		profiler := v8.NewCPUProfilerWithOptions(iso, opts)

		var start, run, stop time.Duration
		const entries = 20
		for range entries {
			t0 := time.Now()
			profiler.StartProfiling("diag")
			t1 := time.Now()
			_, err := ctx.RunScript("1 + 1", "diag.js")
			if err != nil {
				t.Fatal(err)
			}
			t2 := time.Now()
			profile := profiler.StopProfiling("diag")
			t3 := time.Now()
			profile.Delete()

			start += t1.Sub(t0)
			run += t2.Sub(t1)
			stop += t3.Sub(t2)
		}
		t.Logf("%+v: start %v, run %v, stop %v", opts, start/entries, run/entries, stop/entries)

		profiler.Dispose()
		ctx.Close()
		iso.Dispose()
	}
	t.Fatal("diagnostic: read the lines above")
}
