//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script //nolint:testpackage // the watchdog's firing is driven by hand: its timer's race made deterministic

import (
	"sync"
	"testing"
	"time"
)

// A watchdog that fired as its run was ending, and reached the run's
// clock only once the run was over, neither tells of lateness nor stops
// the run after: it was the ended run's (#186).
func TestAWatchdogThatFiresAsItsRunEndsLeavesTheNextRunAlone(t *testing.T) {
	for _, late := range []bool{false, true} {
		var told sync.Mutex
		notices := 0
		opts := Options{Budget: time.Hour}
		if late {
			opts.Late = func(time.Duration) time.Duration {
				told.Lock()
				notices++
				told.Unlock()
				return time.Hour
			}
		}
		made, err := New(opts)
		if err != nil {
			t.Fatal(err)
		}
		c, ok := made.(*context)
		if !ok {
			t.Fatalf("New made a %T", made)
		}
		if _, err = c.Run(`1`, "test"); err != nil {
			t.Fatal(err)
		}
		stale := c.armed
		c.expire(stale)
		got, err := c.Run(`1 + 1`, "test")
		if err != nil || got != float64(2) {
			t.Errorf("late %v: the run after a stale watchdog gave %v, %v", late, got, err)
		}
		told.Lock()
		if notices != 0 {
			t.Errorf("late %v: a stale watchdog told of lateness %d times", late, notices)
		}
		told.Unlock()
		c.Close()
	}
}
