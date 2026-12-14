//go:build v8

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/internal/profiler"
)

// sharesNamed reports whether a share among shares, or under them, has a
// name that begins with prefix.
func sharesNamed(shares []profiler.Share, prefix string) bool {
	for _, s := range shares {
		if strings.HasPrefix(s.Name, prefix) || sharesNamed(s.Children, prefix) {
			return true
		}
	}
	return false
}

func TestARecordingOfEverythingTellsThePagesFunctionsUnderItsEntries(t *testing.T) {
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<title>Busy</title><p>busy</p><script src="/busy.js"></script>`),
		"/busy.js": typed("text/javascript", `function spinAWhile() {
				const until = Date.now() + 8;
				while (Date.now() < until) {}
			}
			setInterval(spinAWhile, 0);`),
	})
	s := show(t)
	s.visit(srv.URL + "/")
	s.toggleTools()
	s.tools.SetHeight(560)
	s.frame()
	s.click("dt-tab-performance")
	s.click("dt-perf-level-2")
	s.click(devtools.RecordID)
	found := false
	var entry profiler.Entry
	s.until("an entry tells of spinAWhile", func() bool {
		for _, f := range s.profiler.Frames() {
			for _, e := range f.Entries {
				if sharesNamed(e.Functions, "spinAWhile · busy.js:1") {
					found, entry = true, e
				}
			}
		}
		return found
	})
	for _, fn := range entry.Functions {
		if len(fn.Ran) == 0 {
			t.Fatalf("%s is not placed when it ran: %+v", fn.Name, fn)
		}
		for _, ran := range fn.Ran {
			if ran.Begin < 0 || ran.Took <= 0 || ran.Begin+ran.Took > entry.Took+time.Millisecond {
				t.Fatalf("%s ran %+v, outside its entry of %v", fn.Name, ran, entry.Took)
			}
		}
	}
	s.click(devtools.RecordID)
	if got := s.profiler.Shown().Level; got != profiler.Functions {
		t.Fatalf("the recording keeps level %d", got)
	}
}
