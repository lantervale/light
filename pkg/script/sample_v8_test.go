//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script_test

import (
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

// spinning is what V8 sampled of spin, called from call.js: the function,
// its hits those of all the runs it took. V8 takes its samples on a
// thread of its own, which gets few turns on a busy machine, or none
// while a script runs. So spin is run until the scripts have enough
// samples to judge by, and must have most of them: they go to its
// caller when V8 does not know its code.
func spinning(t *testing.T, ctx script.Context, sampler script.Sampler) script.Sampled {
	t.Helper()

	const enough = 8
	var spin script.Sampled
	inScripts, inSpin := 0, 0

	for end := time.Now().Add(waitAtMost); inScripts < enough; {
		if time.Now().After(end) {
			t.Fatalf("V8 took %d samples of the scripts in %v", inScripts, waitAtMost)
		}

		sampled := sampler.Sample(func() {
			if _, err := ctx.Run(`spin()`, "call.js"); err != nil {
				t.Error(err)
			}
		})

		inScripts += hitsOfScripts(sampled)
		if found, ok := named(sampled, "spin"); ok {
			spin = found
			inSpin += found.Hits
		}
	}

	if inSpin <= inScripts/2 {
		t.Fatalf("%d of the %d samples of the scripts are in spin", inSpin, inScripts)
	}

	spin.Hits = inSpin
	return spin
}

// waitAtMost is how long a test waits for V8's samples: a guard against
// a hang, long enough for a busy machine.
const waitAtMost = 30 * time.Second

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
	ctx := open(t, script.Options{})
	if _, err := ctx.Run(`function spin() { const until = Date.now() + 40; while (Date.now() < until) {} }`,
		"page.js"); err != nil {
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
	ctx := open(t, script.Options{})
	if _, err := ctx.Run(`function spin() { const until = Date.now() + 40; while (Date.now() < until) {} }`,
		"page.js"); err != nil {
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
	ctx := open(t, script.Options{})
	if _, err := ctx.Run(`function spin(ms) { const until = Date.now() + ms; while (Date.now() < until) {} }
function first() { spin(25) }
function then() { spin(25) }`, "page.js"); err != nil {
		t.Fatal(err)
	}
	sampler, ok := ctx.(script.Sampler)
	if !ok {
		t.Fatal("a V8 context samples nothing")
	}
	began := time.Now()
	sampled := sampler.Sample(func() {
		if _, err := ctx.Run(`first(); then()`, "call.js"); err != nil {
			t.Error(err)
		}
	})
	took := time.Since(began)
	first, _ := named(sampled, "first")
	then, _ := named(sampled, "then")
	firstAt, thenAt := at(first), at(then)
	if len(firstAt) == 0 || len(thenAt) == 0 {
		t.Fatalf("no times for first (%v) or then (%v): %+v", firstAt, thenAt, sampled)
	}
	if last, earliest := slices.Max(firstAt), slices.Min(thenAt); last >= earliest {
		t.Fatalf("first was sampled at %v, after then at %v", last, earliest)
	}
	if latest := slices.Max(thenAt); latest > took {
		t.Fatalf("then was sampled at %v, after the call's %v", latest, took)
	}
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
	const sampled = 20
	told := 0
	for range sampled {
		tree := sampler.Sample(call)
		if _, found := named(tree, "spin"); found {
			told++
		}
	}
	if told < sampled*3/4 {
		t.Errorf("%d of %d calls tell of the function they ran", told, sampled)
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
