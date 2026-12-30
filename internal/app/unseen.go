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
	// since is when the first frame came that did not show the tab, zero while it is shown. The last
	// frame that did would not do: a window at rest draws none for as long as its page is read.
	since time.Time
	// putAway is set once what it drew is let go of.
	putAway bool
}

// putAwayUnseen has each tab that was not shown for as long as the settings say let go of what it
// drew. A window at rest asks for the frame in which the next one is due. The time is the wall's, as
// light's own clock hardly moves while the window sleeps.
func (s *Screen) putAwayUnseen() {
	keeps := time.Duration(s.config.UnseenTab) * time.Second
	shown := s.browser.Tab()

	let := false
	for tab, session := range s.sessions {
		u := &session.unseen
		if tab == shown {
			*u = unseen{}
			continue
		}
		if u.putAway {
			continue
		}
		now := s.opts.Now()
		if u.since.IsZero() {
			u.since = now
		}

		due := u.since.Add(keeps)
		if now.Before(due) {
			s.win.RequestFrameAt(due)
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
