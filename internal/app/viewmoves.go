package app

import (
	"slices"

	"github.com/lantervale/ember/twod"

	"github.com/lantervale/light/internal/dom"
)

// viewWatch asks for the frame a page hears of its view's moves in, and
// of what they bring under a still pointer. ui lays the page out and
// scrolls it as it draws, after the frame's scripts ran, so the watch
// draws nothing over the screen's Document and looks then: on demand, no
// other frame may come to tell the page.
type viewWatch struct {
	twod.Item
	screen *Screen
}

// watchView is the watch of the screen's pages, for its window.
func (s *Screen) watchView() *viewWatch {
	watch := &viewWatch{Item: twod.Base(), screen: s}

	return twod.Build(watch, "view-watch", twod.Overlay(), twod.Z(1))
}

// Draw looks at the pages the Document under it has just drawn. It draws
// what it drew the frame before, nothing, and says so: a frame that kept
// the rest is still kept.
func (w *viewWatch) Draw(c *twod.Canvas) {
	if win := c.Window(); win != nil {
		win.DrewKept()
	}
	if w.screen.lookUnder() || w.screen.viewMoved() {
		w.screen.wake()
	}
}

// viewMoved reports whether a document whose scripts were given this
// frame is to hear at the next that its view moved. One given none, as
// while a question is on the screen, would hear nothing at the next
// either: asking for it would ask for every frame.
func (s *Screen) viewMoved() bool {
	return slices.ContainsFunc(s.framedScripts, (*dom.Runtime).ViewMoved)
}
