//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/pkg/script"
)

// compiled has ctx compile n functions, about what a big page has, and
// run each once so V8 keeps their code.
func compiled(t *testing.T, ctx script.Context, n int) {
	t.Helper()
	var source strings.Builder
	for i := range n {
		source.WriteString("function f" + strconv.Itoa(i) + "(x) { return x + " + strconv.Itoa(i) + "; }\n")
	}
	source.WriteString("let sum = 0; for (let i = 0; i < " + strconv.Itoa(n) + "; i++) sum = globalThis['f' + i](sum);")
	if _, err := ctx.Run(source.String(), "big.js"); err != nil {
		t.Fatal(err)
	}
}

// The profiler costs a sampled entry little more however much code the
// page has compiled: V8 keeps its log of the code while light samples, in
// place of writing it out again at each entry. Starting and stopping the
// sampler has a cost of its own, about two timer ticks on Windows, so a
// page of much code is compared with one of little.
func TestASampledEntryCostsLittleMoreOnAPageWithMuchCode(t *testing.T) {
	little := sampledEntry(t, 1)
	much := sampledEntry(t, 20_000)
	t.Logf("a sampled entry takes %v on a page of 1 function, %v on one of 20,000", little, much)

	// Logging all the code again at each entry took 18 ms more an entry on
	// an M4 at rest, and 166 under load; keeping the log takes about 0.2.
	if much-little > 10*time.Millisecond {
		t.Fatalf("a sampled entry takes %v more on a page of 20,000 functions, over 10ms", much-little)
	}
}

// sampledEntry is what a sampled entry takes, on average, on a page of n
// compiled functions.
func sampledEntry(t *testing.T, n int) time.Duration {
	t.Helper()
	ctx := open(t, script.Options{})
	compiled(t, ctx, n)
	sampler, ok := ctx.(script.Sampler)
	if !ok {
		t.Fatal("a V8 context samples nothing")
	}

	const entries = 50
	entry := func() {
		if _, err := ctx.Run(`sum = f0(sum)`, "entry.js"); err != nil {
			t.Error(err)
		}
	}
	sampler.Sample(entry) // the first sets the profiler up

	begun := time.Now()
	for range entries {
		sampler.Sample(entry)
	}

	return time.Since(begun) / entries
}
