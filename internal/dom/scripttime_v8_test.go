//go:build v8

package dom_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/pkg/script"
)

// cpuTick is the coarsest CPU clock's step, Windows' 15.6 ms: script
// time is CPU time, so a spin can count up to one tick less.
const cpuTick = 16 * time.Millisecond

func TestAScriptsRunCountsInTheScriptTime(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<script>
const until = Date.now() + 61
while (Date.now() < until) {}
</script>`, dom.Host{})
	if spent := s.rt.ScriptTime(); spent < 60*time.Millisecond-cpuTick {
		t.Errorf("a script of 60 ms counts %v", spent)
	}
}

func TestAnEvaluationCountsInTheScriptTime(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<p>still</p>`, dom.Host{})
	before := s.rt.ScriptTime()
	s.eval(`const until = Date.now() + 21; while (Date.now() < until) {}`)
	if spent := s.rt.ScriptTime() - before; spent < 20*time.Millisecond-cpuTick {
		t.Errorf("an evaluation of 20 ms counts %v", spent)
	}
}

func TestAProfiledRuntimeNotesEachEntryIntoItsEngine(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<p id="p">still</p>`, dom.Host{})
	s.rt.ProfileEntries(true)
	s.eval(`setTimeout(() => { const until = Date.now() + 25; while (Date.now() < until) {} }, 0)`)
	s.rt.Frame()
	s.rt.Frame()
	entries := s.rt.Entries()
	if len(entries) == 0 {
		t.Fatal("no entry noted")
	}
	var longest dom.Entry
	for _, e := range entries {
		if e.Took > longest.Took {
			longest = e
		}
	}
	if longest.Took < 6*time.Millisecond || longest.Kind == "" {
		t.Fatalf("the timer's entry reads %+v", longest)
	}
	if len(s.rt.Entries()) != 0 {
		t.Error("Entries does not hand them over once")
	}
	s.rt.ProfileEntries(false)
	s.eval(`1`)
	if len(s.rt.Entries()) != 0 {
		t.Error("entries are noted once it stops")
	}
}

func TestAnEntrySampledTellsThePagesFunctions(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<script>
function spinForAWhile(ms) { const until = Date.now() + ms; while (Date.now() < until) {} }
</script>`, dom.Host{})
	s.rt.ProfileEntries(true)
	s.rt.ProfileFunctions(true)

	// V8 samples on a thread of its own, which a busy machine may give no
	// turn while the function runs: it runs twice as long each time.
	for lasts := 30 * time.Millisecond; lasts < 2*time.Second; lasts *= 2 {
		s.eval(fmt.Sprintf("setTimeout(spinForAWhile, 0, %d)", lasts.Milliseconds()))
		s.rt.Frame()
		s.rt.Frame()
		for _, e := range s.rt.Entries() {
			if hasFunction(e.Functions, "spinForAWhile") {
				return
			}
		}
	}

	t.Fatal("no entry tells of spinForAWhile")
}

func hasFunction(s script.Sampled, name string) bool {
	if s.Name == name {
		return true
	}
	for _, c := range s.Children {
		if hasFunction(c, name) {
			return true
		}
	}
	return false
}

func TestFunctionsAreSampledAgainInARecordingAfterOneThatStopped(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<script>
function first() { const until = Date.now() + 30; while (Date.now() < until) {} }
function second() { const until = Date.now() + 30; while (Date.now() < until) {} }
</script>`, dom.Host{})
	sampledIn := func(name string) bool {
		s.eval(`setTimeout(` + name + `, 0)`)
		s.rt.Frame()
		s.rt.Frame()
		for _, e := range s.rt.Entries() {
			if hasFunction(e.Functions, name) {
				return true
			}
		}
		return false
	}
	s.rt.ProfileEntries(true)
	s.rt.ProfileFunctions(true)
	if !sampledIn("first") {
		t.Fatal("no entry of the first recording tells of first")
	}
	s.rt.ProfileFunctions(false)
	if sampledIn("first") {
		t.Fatal("an entry tells of first with its functions no longer profiled")
	}
	s.rt.ProfileFunctions(true)
	if !sampledIn("second") {
		t.Fatal("no entry of the second recording tells of second")
	}
}
