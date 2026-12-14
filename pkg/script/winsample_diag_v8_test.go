//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script_test

import (
	"runtime"
	"strconv"
	"strings"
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
	for _, n := range []int{1, 20_000} {
		t.Logf("light's Sample on a page of %d: %v", n, sampledEntry(t, n))
		t.Logf("raw on a page of %d: %v", n, rawSampledEntry(t, n))
	}
	t.Fatal("diagnostic: read the lines above")
}

// rawSampledEntry is a sampled entry through v8go alone, on a page of n
// compiled functions, on a locked thread.
func rawSampledEntry(t *testing.T, n int) time.Duration {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	iso := v8.NewIsolate()
	defer iso.Dispose()
	ctx := v8.NewContext(iso)
	defer ctx.Close()

	var source strings.Builder
	for i := range n {
		source.WriteString("function f" + strconv.Itoa(i) + "(x) { return x + " + strconv.Itoa(i) + "; }\n")
	}
	source.WriteString("let sum = 0; for (let i = 0; i < " + strconv.Itoa(n) + "; i++) sum = globalThis['f' + i](sum);")
	if _, err := ctx.RunScript(source.String(), "big.js"); err != nil {
		t.Fatal(err)
	}

	profiler := v8.NewCPUProfilerWithOptions(iso, v8.CPUProfilerOptions{EagerLogging: true, RecordSamples: true})
	defer profiler.Dispose()

	const entries = 20
	begun := time.Now()
	for range entries {
		profiler.StartProfiling("diag")
		if _, err := ctx.RunScript("sum = f0(sum)", "entry.js"); err != nil {
			t.Fatal(err)
		}
		profiler.StopProfiling("diag").Delete()
	}

	return time.Since(begun) / entries
}
