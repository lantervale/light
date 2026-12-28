package dom

import (
	"runtime"

	"github.com/lantervale/ember/geom"

	"github.com/lantervale/light/pkg/identity"
)

// Navigator is what navigator says of light and of its machine: the
// same as light's requests say. What is left unsaid is this machine's.
type Navigator struct {
	// Agent is navigator.userAgent, and Platform navigator.platform.
	Agent, Platform string
	// Languages is navigator.languages, as Accept-Language lists them.
	Languages []string
	// Cores is navigator.hardwareConcurrency.
	Cores int
	// Driven is navigator.webdriver: whether something else than a
	// person at the window drives light.
	Driven bool
}

// Window is the window around a page's view: its size and its place on
// the screen, in points.
type Window struct {
	Width, Height, X, Y float32
}

func (r *Runtime) navigator(arguments) (any, error) {
	n := r.host.Navigator
	if n.Agent == "" {
		n.Agent = identity.Default("")
	}
	if n.Platform == "" {
		n.Platform = identity.Platform(runtime.GOOS, runtime.GOARCH)
	}
	if len(n.Languages) == 0 {
		n.Languages = identity.Languages(nil)
	}
	if n.Cores <= 0 {
		n.Cores = runtime.NumCPU()
	}
	return map[string]any{"agent": n.Agent, "platform": n.Platform, "languages": n.Languages, "cores": n.Cores,
		"driven": n.Driven}, nil
}

// around is the window around the page as scripts read it: its width,
// its height and where it is. A page shown in no window is its own view.
func (r *Runtime) around(arguments) (any, error) {
	if r.host.Window == nil {
		width, height := float32(0), float32(0)
		if r.host.Viewport != nil {
			width, height = r.host.Viewport()
		}
		return []float32{width, height, 0, 0, width, height}, nil
	}
	w := r.host.Window()
	screen := r.screen()
	if screen == (geom.Vec2{}) {
		screen = geom.Vec2{X: w.Width, Y: w.Height}
	}

	return []float32{w.Width, w.Height, w.X, w.Y, screen.X, screen.Y}, nil
}

// screen is the size of the screen the page's window is on, in points, none
// where it is not known.
func (r *Runtime) screen() geom.Vec2 {
	if r.host.Screen == nil {
		return geom.Vec2{}
	}
	return r.host.Screen()
}
