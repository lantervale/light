package app

import (
	"log"
	"os"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/light/internal/dom"
)

// wake asks the frame to come: light's windows draw on demand
// (platform.FramesOnDemand), so whatever ends off the frame, a page
// loaded, a model's answer, a download's progress, a WebDriver command,
// asks for the frame that shows it. Safe from any goroutine.
func (p *Profile) wake() {
	win := p.waker.Load()
	if tracingWakes() {
		log.Printf("light: wake through %v", win != nil)
	}
	if win != nil {
		win.RequestFrame()
	}
}

// tracingWakes reports whether EMBER_TRACE_WAKES asks the wakes to be
// printed, as ember prints what asked for each frame.
func tracingWakes() bool { return os.Getenv("EMBER_TRACE_WAKES") != "" }

// follow keeps a window of the profile's to wake the frame through: the
// first screen's, then another's once it closed.
func (p *Profile) follow(win *platform.Window) { p.waker.Store(win) }

// wake asks the frame to come for what ended off it on this screen.
func (s *Screen) wake() { s.win.RequestFrame() }

// askFor asks for the frame a page's scripts need next: at once for
// work left, at its time for a timer due later, none when nothing waits.
func (s *Screen) askFor(rt *dom.Runtime) {
	now, at := rt.Next()
	switch {
	case now:
		s.wake()
	case !at.IsZero():
		s.win.RequestFrameAt(at)
	}
}

// landing brings land to the screen's frame and asks for that frame.
func (s *Screen) landing(land func()) {
	s.landed <- land
	s.wake()
}
