//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/lantervale/light/pkg/script"
)

// named finds the function called name in s and under it.
func named(s script.Sampled, name string) (script.Sampled, bool) {
	if s.Name == name {
		return s, true
	}
	for _, c := range s.Children {
		if found, ok := named(c, name); ok {
			return found, true
		}
	}
	return script.Sampled{}, false
}

// hits counts the samples V8 took in s and in what it called.
func hits(s script.Sampled) int {
	total := s.Hits
	for _, called := range s.Children {
		total += hits(called)
	}

	return total
}

// spins is a page's script whose function spin runs for so many
// milliseconds.
const spins = `function spin(ms) { const until = Date.now() + ms; while (Date.now() < until) {} }`

// spinning is what V8 sampled of spin, called from call.js. V8 takes its
// samples on a thread it starts for each run, which a busy machine may
// give no turn before a short run ends. So spin runs twice as long each
// time, until one run has enough samples to judge by. When V8 does not
// know the code of spin they all go to its caller; a few do on a busy
// machine though it knows it.
func spinning(t *testing.T, ctx script.Context, sampler script.Sampler) script.Sampled {
	t.Helper()

	const enough = 8
	for lasts := 40 * time.Millisecond; lasts < longest; lasts *= 2 {
		call := fmt.Sprintf("spin(%d)", lasts.Milliseconds())
		sampled := sampler.Sample(func() {
			if _, err := ctx.Run(call, "call.js"); err != nil {
				t.Error(err)
			}
		})

		inScripts := hitsOfScripts(sampled)
		if inScripts < enough {
			continue
		}

		spin, _ := named(sampled, "spin")
		if spin.Hits == 0 {
			t.Fatalf("none of the %d samples of the scripts is in spin: %+v", inScripts, sampled)
		}
		return spin
	}

	t.Fatalf("V8 took under %d samples of the scripts in each run", enough)
	return script.Sampled{}
}

// longest is what a sampled run stays under: a guard against a profiler
// that samples nothing, long enough for a busy machine.
const longest = 10 * time.Second

// hitsOfScripts counts the samples under root in functions of scripts.
// V8 puts beside them the time it was idle, collected garbage or ran
// code of its own.
func hitsOfScripts(root script.Sampled) int {
	total := 0
	for _, called := range root.Children {
		if called.Source != "" {
			total += hits(called)
		}
	}

	return total
}

func TestASampledCallTellsTheFunctionsItRanAndWhere(t *testing.T) {
	ctx := open(t, script.Options{Budget: longest})
	if _, err := ctx.Run(spins, "page.js"); err != nil {
		t.Fatal(err)
	}
	sampler, ok := ctx.(script.Sampler)
	if !ok {
		t.Fatal("a V8 context samples nothing")
	}
	spin := spinning(t, ctx, sampler)
	if spin.Source != "page.js" || spin.Line != 1 || spin.Hits == 0 {
		t.Fatalf("spin reads %+v", spin)
	}
}

// A function V8 optimized in an entry is still named in the next: the
// profiler logs the code as V8 makes it, where one started again at each
// entry would miss the optimized code and give its samples to the caller.
func TestAFunctionSampledInOneEntryIsNamedInTheNext(t *testing.T) {
	ctx := open(t, script.Options{Budget: longest})
	if _, err := ctx.Run(spins, "page.js"); err != nil {
		t.Fatal(err)
	}
	sampler, ok := ctx.(script.Sampler)
	if !ok {
		t.Fatal("a V8 context samples nothing")
	}
	for entry := range 3 {
		t.Logf("entry %d", entry)
		spinning(t, ctx, sampler)
	}
}

func TestOnceSamplingStopsTheEngineKeepsNoProfilerAndSamplesAgainWhenAsked(t *testing.T) {
	ctx := open(t, script.Options{})
	sampler, ok := ctx.(script.Sampler)
	if !ok {
		t.Fatal("a V8 context samples nothing")
	}
	call := func(name string) func() {
		return func() {
			source := `function ` + name + `() { const until = Date.now() + 40; while (Date.now() < until) {} }; ` + name + `()`
			if _, err := ctx.Run(source, "call.js"); err != nil {
				t.Error(err)
			}
		}
	}
	sampler.Sample(call("before"))
	if !script.Profiling(ctx) {
		t.Fatal("no profiler kept between samples")
	}
	sampler.StopSampling()
	if script.Profiling(ctx) {
		t.Fatal("the profiler is kept once sampling stops")
	}
	if sampled := sampler.Sample(call("after")); !has(sampled, "after") {
		t.Fatalf("a sample after sampling stopped tells nothing of what ran: %+v", sampled)
	}
}

func has(s script.Sampled, name string) bool {
	_, found := named(s, name)
	return found
}

func TestASampledCallTellsWhenItsFunctionsRan(t *testing.T) {
	ctx := open(t, script.Options{Budget: longest})
	functions := spins + `
		function first(ms) { spin(ms) }
		function then(ms) { spin(ms) }`
	if _, err := ctx.Run(functions, "page.js"); err != nil {
		t.Fatal(err)
	}
	sampler, ok := ctx.(script.Sampler)
	if !ok {
		t.Fatal("a V8 context samples nothing")
	}

	for lasts := 25 * time.Millisecond; lasts < longest/2; lasts *= 2 {
		call := fmt.Sprintf("first(%[1]d); then(%[1]d)", lasts.Milliseconds())
		began := time.Now()
		sampled := sampler.Sample(func() {
			if _, err := ctx.Run(call, "call.js"); err != nil {
				t.Error(err)
			}
		})
		took := time.Since(began)

		first, _ := named(sampled, "first")
		then, _ := named(sampled, "then")
		firstAt, thenAt := at(first), at(then)
		if len(firstAt) == 0 || len(thenAt) == 0 {
			continue
		}

		if last, earliest := slices.Max(firstAt), slices.Min(thenAt); last >= earliest {
			t.Fatalf("first was sampled at %v, after then at %v", last, earliest)
		}
		if latest := slices.Max(thenAt); latest > took {
			t.Fatalf("then was sampled at %v, after the call's %v", latest, took)
		}
		return
	}

	t.Fatal("no run has times for both first and then")
}

// at is when s and what it called were sampled.
func at(s script.Sampled) []time.Duration {
	times := slices.Clone(s.At)
	for _, c := range s.Children {
		times = append(times, at(c)...)
	}
	return times
}

// TestAFunctionHotBeforeTheSamplingIsStillTold runs a loop long enough
// for V8 to replace its code as it runs, before anything is sampled: V8
// tells its profiler nothing of such code, whose time then went to the
// function that called it.
func TestAFunctionHotBeforeTheSamplingIsStillTold(t *testing.T) {
	ctx := open(t, script.Options{})
	calls := function(t, ctx, `(spin) => { spin(); }`, "calls.js")
	spin := function(t, ctx, `(function spin() {
		const until = Date.now() + 8;
		while (Date.now() < until) {}
	})`, "spin.js")
	call := func() {
		if _, err := calls.Call(spin); err != nil {
			t.Error(err)
		}
	}
	for range 150 {
		call()
	}

	sampler, can := ctx.(script.Sampler)
	if !can {
		t.Fatal("a V8 context samples nothing")
	}
	const enough = 20
	sampled, told := 0, 0
	for began := time.Now(); sampled < enough && time.Since(began) < longest; {
		tree := sampler.Sample(call)
		if hitsOfScripts(tree) == 0 {
			continue
		}
		sampled++
		if _, found := named(tree, "spin"); found {
			told++
		}
	}
	if sampled == 0 {
		t.Fatal("V8 took no sample of any call")
	}
	if told < sampled*3/4 {
		t.Errorf("%d of the %d calls sampled tell of the function they ran", told, sampled)
	}
}

// function is the function source gives.
func function(t *testing.T, ctx script.Context, source, origin string) script.Function {
	t.Helper()
	value, err := ctx.Run(source, origin)
	if err != nil {
		t.Fatal(err)
	}
	fn, is := value.(script.Function)
	if !is {
		t.Fatalf("%s is no function", origin)
	}

	return fn
}
