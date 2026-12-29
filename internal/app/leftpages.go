package app

import (
	"slices"

	"github.com/lantervale/light/internal/web"
)

// leftPagesLimit is how much memory the pages that a window's tabs left may hold together, in
// bytes, as the settings have it, with the answers of forms kept for them (sentforms.go). Going
// back to one of them shows it at once; one let go of is fetched again, or made again of its
// answer.
func (s *Screen) leftPagesLimit() int64 { return int64(s.config.LeftPages) << 20 }

// leftPage is a page that a tab holds and no tab shows.
type leftPage struct {
	page   *web.Page
	weight int64
}

// boundLeft lets go of the pages left the longest ago, while those that are left hold more
// than leftPagesLimit. One that fetching would not give back stays: it is the reader who
// makes such a page, by a form sent or filled in, and no page by itself.
func (s *Screen) boundLeft() {
	s.followLeft()

	pages := s.letGoOfLeft(s.leftPagesLimit())
	s.letGoOfAnswers(pages)
}

// letGoOfLeft lets go of pages left, the oldest first, while they and the answers of forms hold more
// than most, and gives what the pages hold then.
func (s *Screen) letGoOfLeft(most int64) int64 {
	pages, answers := int64(0), s.answersWeight()
	for _, left := range s.leftPages {
		pages += left.weight
	}

	for _, oldest := range slices.Clone(s.leftPages) {
		if pages+answers <= most {
			break
		}
		if s.oneOfItsKind(oldest.page) {
			continue
		}
		pages -= oldest.weight
		s.letGo(oldest.page)
		s.left.drops++
	}

	return pages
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

// oneOfItsKind reports whether page, or what a frame of it shows, would not come back as it is.
func (s *Screen) oneOfItsKind(page *web.Page) bool {
	if page.OneOfItsKind() {
		return true
	}
	for _, session := range s.sessions {
		for _, f := range session.frames[page].frameList() {
			if f.page != nil && f.page.OneOfItsKind() {
				return true
			}
		}
	}

	return false
}

// letGo has every tab forget page, and what the page's frames show.
func (s *Screen) letGo(page *web.Page) {
	s.leftPages = slices.DeleteFunc(s.leftPages, func(left leftPage) bool { return left.page == page })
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
