package app

import (
	"time"

	"github.com/lantervale/ember/ui"
)

// drawnCaches are the caches of a Document that hold what it drew: a page draws its letters and its
// pictures again as it shows.
//
//nolint:gochecknoglobals // a list, never changed
var drawnCaches = []string{"glyph atlases", "pictures"}

// unseen is since when a tab is not shown.
type unseen struct {
	// since is the clock as it was last shown, or first met without being shown.
	since float32
	met   bool
	// putAway is set once what it drew is let go of.
	putAway bool
}

// putAwayUnseen has each tab that was not shown for as long as the settings say let go of what it
// drew. A window at rest asks for the frame in which the next one is due.
func (s *Screen) putAwayUnseen() {
	shown := s.browser.Tab()
	keeps := float32(s.config.UnseenTab)

	let := false
	for tab, session := range s.sessions {
		u := &session.unseen
		if tab == shown || !u.met {
			*u = unseen{since: s.clock, met: true}
		}
		if tab == shown || u.putAway {
			continue
		}

		if left := u.since + keeps - s.clock; left > 0 {
			s.win.RequestFrameAt(time.Now().Add(time.Duration(left * float32(time.Second))))
			continue
		}
		session.putAway()
		u.putAway, let = true, true
	}
	if let {
		s.handing.soon()
	}
}

// putAway lets go of what the pages of the tab drew, and those in their frames.
func (s *session) putAway() {
	for _, page := range s.pages {
		putAway(page.Doc)
	}
	for _, set := range s.frames {
		for _, f := range set.frameList() {
			if f.page != nil {
				putAway(f.page.Doc)
			}
		}
	}
}

func putAway(doc *ui.Document) {
	if doc == nil {
		return
	}
	for _, name := range drawnCaches {
		doc.Caches().Empty(name)
	}
}
