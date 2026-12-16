package devtools

import (
	"math"
	"strconv"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

// grip is a divider the player drags to size what is beside it: a
// table's column, a pane.
type grip struct {
	// width is the width it sizes, set what a drag makes of it, keep
	// tells the screen once the drag ends, and reset gives it its own
	// width back at a double click.
	width func() int
	set   func(width int)
	keep  func()
	reset func()
	// left is whether it is on the left edge of what it sizes, which a
	// drag to the left widens.
	left bool
}

// followGrip has a divider follow the pointer from a press on it to the
// release, the width given back at a double click, and reports whether
// the pointer is busy with one. ui tells an element of no press and of
// no pointer that left it, so the pointer is read as for the handle.
func (p *Panel) followGrip(at geom.Vec2, down bool) bool {
	switch {
	case p.sizing != nil && !down:
		sized := p.sizing
		p.sizing = nil
		p.root.RemoveClass("sizing-columns")
		switch {
		case p.sizingMoved:
			p.gripTapped = nil
			sized.keep()
		case p.sizingTwice:
			p.gripTapped = nil
			sized.reset()
		default:
			p.gripTapped, p.gripTappedAt = sized, p.now()
		}
		return true
	case p.sizing != nil:
		if at.X != p.sizingFrom || p.sizingMoved {
			p.sizingMoved = true
			moved := int(math.Round(float64(at.X - p.sizingFrom)))
			if p.sizing.left {
				moved = -moved
			}
			p.sizing.set(p.sizingWidth + moved)
		}
		return true
	case down && !p.held:
		pressed := p.grips[p.doc.ElementAt(at)]
		p.pressedGrip = pressed != nil
		if pressed == nil {
			return false
		}
		p.sizingTwice = p.gripTapped == pressed && p.now()-p.gripTappedAt < twice
		p.sizing = pressed
		p.sizingFrom = at.X
		p.sizingWidth = pressed.width()
		p.sizingMoved = false
		p.root.AddClass("sizing-columns")
		return true
	}
	return false
}

// keptWidth is the width the screen keeps by key, 0 for none.
func (p *Panel) keptWidth(key string) int {
	if p.host.Width == nil {
		return 0
	}
	return p.host.Width(key)
}

// keepWidth has the screen keep width by key, 0 forgetting it.
func (p *Panel) keepWidth(key string, width int) {
	if p.host.SetWidth != nil {
		p.host.SetWidth(key, width)
	}
}

// edge is how a pane is sized by the divider on one of its edges: its
// own width, the least and the most it is dragged to, and whether the
// divider is on its left edge.
type edge struct {
	own, least, most int
	left             bool
}

// edgeGrip is the divider, named id, that sizes pane: the screen keeps
// the width by key, a double click gives the pane its own back.
func (p *Panel) edgeGrip(id, key string, pane *ui.Node, e edge) *ui.Node {
	node := ui.Span(
		ui.ID(id),
		ui.Class("dt-grip"),
	)
	if e.left {
		node.AddClass("dt-grip-left")
	}
	width := e.own
	if kept := p.keptWidth(key); kept > 0 {
		width = min(max(kept, e.least), e.most)
	}
	apply := func() {
		pane.SetStyle("width: " + strconv.Itoa(width) + "px")
	}
	p.grips[node] = &grip{
		left:  e.left,
		width: func() int { return width },
		set: func(dragged int) {
			width = min(max(dragged, e.least), e.most)
			apply()
		},
		keep: func() { p.keepWidth(key, width) },
		reset: func() {
			width = e.own
			apply()
			p.keepWidth(key, 0)
		},
	}
	apply()
	return node
}
