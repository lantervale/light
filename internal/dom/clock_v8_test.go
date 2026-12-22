//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/lantervale/light/pkg/instant"
)

func TestAPagesClockMovesInStepsAsFineAsScriptsAreTold(t *testing.T) {
	s := run(t, `<p>still</p>`)
	step := s.eval(`(() => {
		let finest = Infinity;
		let last = performance.now();
		for (let steps = 0; steps < 100;) {
			const at = performance.now();
			if (at === last) continue;
			finest = Math.min(finest, at - last);
			last = at;
			steps++;
		}
		return finest;
	})()`)

	finest, err := strconv.ParseFloat(step, 64)
	if err != nil {
		t.Fatal(err)
	}
	if finest > 0.25 {
		t.Errorf("performance.now() moves by %v ms at the least", finest)
	}
}

func TestAConsoleLineIsSaidBetweenTheInstantsAroundIt(t *testing.T) {
	s := run(t, `<p>still</p>`)

	for range 20 {
		s.console = nil
		before := instant.Now()
		s.eval(`console.log("here")`)
		after := instant.Now()

		if len(s.console) != 1 {
			t.Fatalf("the page said %d lines", len(s.console))
		}
		if at := s.console[0].At; !at.After(before) || !at.Before(after) {
			t.Fatalf("the line is said %v after the instant before it, %v before the one after",
				at.Sub(before), after.Sub(at))
		}
	}
}

func TestATimersFrameIsAskedForAtItsTime(t *testing.T) {
	const delay = 200 * time.Millisecond
	s := run(t, `<p>still</p>`)
	before := time.Now()
	s.eval(`setTimeout(() => { window.fired = true }, 200)`)
	after := time.Now()
	s.rt.Frame()

	now, at := s.rt.Next()
	if now {
		t.Fatal("a timer due later asks for its frame now")
	}
	earliest, latest := before.Add(delay-cpuTick), after.Add(delay+cpuTick)
	if at.Before(earliest) || at.After(latest) {
		t.Errorf("the frame is asked for %v after the timer was set, want %v", at.Sub(before), delay)
	}

	time.Sleep(time.Until(at) + cpuTick)
	if now, _ = s.rt.Next(); !now {
		t.Error("at the timer's time, no frame is asked for")
	}
	s.rt.Frame()
	if got := s.eval(`window.fired`); got != "true" {
		t.Errorf("the timer fired: %s", got)
	}
}
