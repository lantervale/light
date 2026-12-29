package app

import (
	"runtime/debug"
	"time"
)

// handBackAfter is how long after the last of some closed tabs their memory is handed back: once for
// several closed in a row, and once their pages have left the frame.
const handBackAfter = time.Second

// handBack gives the memory of closed tabs back to the system. A window at rest allocates so little
// that Go would collect it only at its own round of two minutes, and keep the room for itself then.
type handBack struct {
	wait *time.Timer
	// give takes the place of debug.FreeOSMemory in a test.
	give func()
}

// soon has the memory handed back beside the frames, a while after the last time it is asked.
func (h *handBack) soon() {
	if h.wait != nil {
		h.wait.Reset(handBackAfter)
		return
	}

	give := h.give
	if give == nil {
		give = debug.FreeOSMemory
	}
	h.wait = time.AfterFunc(handBackAfter, give)
}

// stop has nothing handed back any more, as light ends.
func (h *handBack) stop() {
	if h.wait != nil {
		h.wait.Stop()
	}
}
