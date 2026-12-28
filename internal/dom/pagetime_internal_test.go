package dom

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestAPageReadsATimersTimeInTheFrameAskedForIt(t *testing.T) {
	const step = time.Duration(timeStep * float64(time.Millisecond))
	for set := time.Duration(0); set < 500*time.Millisecond; set += 37 * time.Microsecond {
		for _, delay := range []float64{0, 1, 16, 300, 5000} {
			due := pageTime(set) + delay

			run := readAt(due)

			if pageTime(run) < due {
				t.Fatalf("a timer of %v ms set at %v is due at %v: the frame at %v reads %v", delay, set, due, run, pageTime(run))
			}
			assert.LessOrEqual(t, run, time.Duration(due*float64(time.Millisecond))+2*step)
		}
	}
}

func TestATimeThatNeverComesIsFarAway(t *testing.T) {
	const year = 365 * 24 * time.Hour
	for _, at := range []float64{math.Inf(1), math.MaxFloat64, 1e18} {
		assert.Greater(t, readAt(at), year, "%v ms", at)
	}
	assert.LessOrEqual(t, readAt(math.Inf(-1)), time.Duration(0))
}
