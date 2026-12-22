package app

import "github.com/lantervale/ember/twod"

// viewWatch asks for the frame a page hears of its view's moves in. ui
// lays the page out and scrolls it as it draws, after the frame's scripts
// ran, so the watch draws nothing over the screen's Document and looks
// then: on demand, no other frame may come to tell the page.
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
	if w.screen.viewMoved() {
		w.screen.wake()
	}
}

// viewMoved reports whether a page shown, or a frame of it, is to hear
// that its view moved.
func (s *Screen) viewMoved() bool {
	page := s.shownPage()
	if page == nil {
		return false
	}
	session := s.session()
	if live := session.scripts; live != nil && live.page == page && live.rt.ViewMoved() {
		return true
	}
	set := session.frames[page]
	if set == nil {
		return false
	}
	for _, f := range set.all {
		if f.run != nil && !f.gone && f.run.rt.ViewMoved() {
			return true
		}
	}

	return false
}
