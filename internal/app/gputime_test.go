package app //nolint:testpackage // reads what a frame's passes add up to

import (
	"testing"
	"time"

	"github.com/lantervale/ember/world"
)

func TestAFramesGPUTimeIsThatOfItsPassesHoweverFew(t *testing.T) {
	const ms = time.Millisecond
	page := world.GPUSpan{Name: "2d", End: 8 * ms}
	picture := world.GPUSpan{Name: "picture", End: 3 * ms}
	overlapping := world.GPUSpan{Name: "2d", Begin: 2 * ms, End: 9 * ms}
	whole := world.GPUSpan{Name: "frame", End: 9 * ms}
	late := world.GPUSpan{Name: "2d", Begin: 4 * ms, End: 6 * ms}

	for _, c := range []struct {
		name   string
		passes []world.GPUSpan
		want   time.Duration
	}{
		{"none", nil, 0},
		{"one", []world.GPUSpan{page}, 8 * ms},
		{"two that overlap, and the whole", []world.GPUSpan{picture, overlapping, whole}, 9 * ms},
		{"one that begins late", []world.GPUSpan{late}, 2 * ms},
	} {
		if got := gpuTime(c.passes); got != c.want {
			t.Errorf("%s: the GPU took %v, want %v", c.name, got, c.want)
		}
	}
}
