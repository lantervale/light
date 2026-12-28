package dom

import (
	"math"
	"time"
)

// pageTime is how long a page has run, in milliseconds, as its scripts
// read it: in whole steps of timeStep.
func pageTime(run time.Duration) float64 {
	return math.Floor(float64(run.Microseconds())/1000/timeStep) * timeStep
}

// readAt is how long a page has run once its scripts read at or later: a
// time and the steps under it seldom make the same number, so the first
// guess may read a step less.
func readAt(at float64) time.Duration {
	const step = time.Duration(timeStep * float64(time.Millisecond))
	run := time.Duration(at * float64(time.Millisecond)).Truncate(step)
	for pageTime(run) < at {
		run += step
	}
	return run
}
