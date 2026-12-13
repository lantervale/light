package devtools

import (
	"math"
	"time"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

// Wheel is a frame's wheel and trackpad movement: By in lines, Y up
// negative, Precise when a trackpad or a smooth wheel moved it, and Pinch
// how much two fingers spread (more than 0) or closed.
type Wheel struct {
	By      geom.Vec2
	Precise bool
	Pinch   float32
}

// The zoom's measures: how much a line of the wheel zooms, how far a line
// sideways pans of what shows, how far the pointer moves before a press is
// a drag, and how soon a second click on the same thing is a double click.
const (
	zoomPerLine = 1.15
	panPerLine  = 0.05
	dragStart   = 3
	doubleClick = 400 * time.Millisecond
)

// zoomArea is where the wheel zooms and a drag pans a window: x across
// the box of across, y across the box of down, and the whole the window
// is of.
type zoomArea struct {
	across, down *ui.Node
	whole        float64
	win          *window
}

// dragging is a press that pans a window: where it began and the window
// then, and whether it moved enough to be a drag.
type dragging struct {
	on    bool
	from  float32
	start window
	moved bool
}

// follow zooms the window of the area the pointer is over by the wheel
// and a pinch, around the pointer, and pans it by a drag and by the
// wheel sideways; it reports whether the window changed.
func (f *performance) follow(area zoomArea) bool {
	if f.p.host.Pointer == nil || area.across == nil || area.whole <= 0 {
		return false
	}
	at, down := f.p.host.Pointer()
	x, ok := f.p.doc.BoxOf(area.across)
	y, okY := f.p.doc.BoxOf(cmpNode(area.down, area.across))
	if !ok || !okY || x.W <= 0 {
		f.drag, f.held = dragging{}, down
		return false
	}
	inside := at.X >= x.X && at.X <= x.X+x.W && at.Y >= y.Y && at.Y <= y.Y+y.H
	before := *area.win
	switch {
	case down && !f.held && inside:
		f.drag = dragging{on: true, from: at.X, start: *area.win}
	case down && f.drag.on:
		by := at.X - f.drag.from
		if math.Abs(float64(by)) >= dragStart {
			f.drag.moved = true
		}
		if f.drag.moved {
			shown := f.drag.start.in(area.whole)
			*area.win = f.drag.start.pan(area.whole, -float64(by/x.W)*(shown.to-shown.from))
		}
	case !down:
		f.dragged = f.drag.moved
		f.drag = dragging{}
	}
	f.held = down
	if inside && f.p.host.Wheel != nil {
		wheel := f.p.host.Wheel()
		fraction := float64((at.X - x.X) / x.W)
		if wheel.By.Y != 0 {
			*area.win = area.win.zoom(area.whole, fraction, math.Pow(zoomPerLine, float64(wheel.By.Y)))
		}
		if wheel.Pinch != 0 {
			*area.win = area.win.zoom(area.whole, fraction, max(0.1, 1-float64(wheel.Pinch)))
		}
		if wheel.By.X != 0 {
			shown := area.win.in(area.whole)
			*area.win = area.win.pan(area.whole, float64(wheel.By.X)*panPerLine*(shown.to-shown.from))
		}
	}
	return *area.win != before
}

// cmpNode is n, or otherwise when n is nil.
func cmpNode(n, otherwise *ui.Node) *ui.Node {
	if n == nil {
		return otherwise
	}
	return n
}

// clickedTwice reports whether a click on what key names comes soon
// enough after the last one on it to be a double click, and notes it.
func (f *performance) clickedTwice(key string) bool {
	now := time.Now()
	twice := f.lastClick == key && now.Sub(f.lastClickAt) <= doubleClick
	f.lastClick, f.lastClickAt = key, now
	if twice {
		f.lastClick = ""
	}
	return twice
}

// swallowed reports whether a click ends a drag, and is no click then.
func (f *performance) swallowed() bool {
	dragged := f.dragged
	f.dragged = false
	return dragged
}
