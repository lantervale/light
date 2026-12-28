//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestATimersDelayIsAWholeNumberOf32Bits(t *testing.T) {
	for delay, soon := range map[string]bool{
		"Infinity": true, "-Infinity": true, "NaN": true, `"soon"`: true, "-5": true, "undefined": true, "0.9": true,
		"2 ** 32": true, "2 ** 31": true, "2 ** 31 - 1": false, "60000": false, `"60000"`: false,
	} {
		t.Run(delay, func(t *testing.T) {
			s := run(t, `<script>var fired = false; setTimeout(() => { fired = true; }, `+delay+`);</script>`)

			for range 3 {
				time.Sleep(time.Millisecond)
				s.rt.Frame()
			}
			_, _ = s.rt.Next()

			assert.Equal(t, strconv.FormatBool(soon), s.eval(`fired`))
		})
	}
}
