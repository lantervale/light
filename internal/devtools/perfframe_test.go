package devtools //nolint:testpackage // kilobytes and repaintsOf are the frame facts' own words

import (
	"testing"

	"github.com/lantervale/light/internal/profiler"
)

func TestAFramesFactsNameItsAllocationAndWhyItWasDrawnAgain(t *testing.T) {
	fr := profiler.Frame{Alloc: 1536, Repaints: map[string]int{"repaints: live": 2, "repaints: input": 1}}

	if got := kilobytes(fr.Alloc); got != "1.5 kB" {
		t.Errorf("allocated %q", got)
	}
	if got := repaintsOf(fr); got != "repaints: input 1, repaints: live 2" {
		t.Errorf("drawn again for %q", got)
	}
	if got := repaintsOf(profiler.Frame{}); got != "nothing" {
		t.Errorf("a frame not drawn again: %q", got)
	}
}
