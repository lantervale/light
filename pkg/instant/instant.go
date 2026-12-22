// Package instant is the clock that times what light records: ember's,
// which tells the parts of a frame apart on every system, each instant
// it gives after every one it gave before, so that what happened in
// order sorts in order. Its instants and those of ember's clock compare
// with one another, not with time.Now's: on Windows the two may stand a
// tick apart.
package instant

import (
	"sync"
	"time"

	"github.com/lantervale/ember/clock"
)

//nolint:gochecknoglobals // the last instant of the process
var given struct {
	mu   sync.Mutex
	last time.Time
}

// Now is the time now, or a nanosecond after the last instant given when
// the clock has not moved since.
func Now() time.Time {
	now := clock.Now()
	given.mu.Lock()
	defer given.mu.Unlock()
	if !now.After(given.last) {
		now = given.last.Add(time.Nanosecond)
	}
	given.last = now
	return now
}

// Since is the time from t to Now.
func Since(t time.Time) time.Duration { return Now().Sub(t) }
