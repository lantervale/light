package app

import (
	"github.com/lantervale/ember/caches"

	"github.com/lantervale/light/internal/web"
)

// leftCache is the pages that the tabs of a window left, among the caches that light lists. The
// limit is one for the window, whichever of its tabs a page is of. It is asked on the frame.
type leftCache struct {
	s                   *Screen
	hits, misses, drops uint64
}

// leftKept is what leftCache goes by among the caches.
const leftKept = "pages left"

// Stats is what the pages left hold, with the answers of forms that the same limit bounds. A hit is
// a step back or forward to a page that was there, a miss one to a page fetched again, and a drop a
// page let go of to make room.
func (c *leftCache) Stats() caches.Stats {
	held := c.s.answersWeight()
	for _, left := range c.s.leftPages {
		held += left.weight
	}

	return caches.Stats{
		Name:       leftKept,
		Entries:    len(c.s.leftPages),
		Bytes:      int(held),
		Limit:      int(c.s.leftPagesLimit()),
		LimitBytes: true,
		Hits:       c.hits,
		Misses:     c.misses,
		Drops:      c.drops,
	}
}

// Empty lets go of the pages left, but for those that fetching would not give back: what the reader
// filled in, and the answers of the forms they sent, are no copy of anything. The memory of those let
// go of is handed back to the system, as that of a closed tab.
func (c *leftCache) Empty() {
	c.s.followLeft()
	held := len(c.s.leftPages)
	c.s.letGoOfLeft(0)
	if len(c.s.leftPages) < held {
		c.s.handing.soon()
	}

	c.hits, c.misses, c.drops = 0, 0, 0
}

// steppedTo notes a step of a tab's history to address, from the page it shows, for which it has page.
func (c *leftCache) steppedTo(address string, shown, page *web.Page) {
	switch {
	case !fetchable(address) || page != nil && page == shown:
	case page == nil || page.Err != nil:
		c.misses++
	default:
		c.hits++
	}
}
