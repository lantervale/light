package app

import (
	"slices"

	"github.com/lantervale/light/internal/web"
)

// leftPagesLimit is how much memory the pages that a window's tabs left may hold together, in
// bytes. Going back to one of them shows it at once; one let go of is fetched again.
const leftPagesLimit = 256 << 20

// leftPage is a page that a tab holds and no tab shows.
type leftPage struct {
	page   *web.Page
	weight int64
}

// boundLeft lets go of the pages left the longest ago, while those that are left hold more
// than leftPagesLimit.
func (s *Screen) boundLeft() {
	s.followLeft()

	held := int64(0)
	for _, left := range s.leftPages {
		held += left.weight
	}
	for held > leftPagesLimit {
		oldest := s.leftPages[0]
		s.leftPages = s.leftPages[1:]
		held -= oldest.weight
		s.letGo(oldest.page)
	}
}

// followLeft brings leftPages, the oldest first, to what the tabs hold and show now.
func (s *Screen) followLeft() {
	left := s.heldUnshown()
	s.leftPages = slices.DeleteFunc(s.leftPages, func(known leftPage) bool {
		_, still := left[known.page]
		delete(left, known.page)
		return !still
	})

	for page, weight := range left {
		s.leftPages = append(s.leftPages, leftPage{page: page, weight: weight()})
	}
}

// heldUnshown are the pages of the web that tabs hold and none shows, each with what
// weighs it.
func (s *Screen) heldUnshown() map[*web.Page]func() int64 {
	held := map[*web.Page]func() int64{}
	for _, session := range s.sessions {
		for address, page := range session.pages {
			if fetchable(address) {
				held[page] = func() int64 { return session.weigh(page) }
			}
		}
	}
	for tab, session := range s.sessions {
		delete(held, session.pages[shownBy(tab.Current())])
	}

	return held
}

// weigh is about how much memory page holds, with the documents of its frames.
func (s *session) weigh(page *web.Page) int64 {
	weight := page.Weight()
	for _, f := range s.frames[page].frameList() {
		if f.page != nil {
			weight += f.page.Weight()
		}
	}

	return weight
}

// letGo has every tab forget page, and what the page's frames show.
func (s *Screen) letGo(page *web.Page) {
	for _, session := range s.sessions {
		for address, held := range session.pages {
			if held == page {
				delete(session.pages, address)
			}
		}
		if set := session.frames[page]; set != nil {
			set.release()
			delete(session.frames, page)
		}
		if session.put == page {
			session.put = nil
		}
	}
}
