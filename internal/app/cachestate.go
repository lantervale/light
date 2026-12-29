package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/internal/web"
)

const (
	// These are the names ember gives the caches the Tuning page treats
	// apart: those a value bounds, and the glyphs drawn, kept one cache
	// a face for light's fonts and one a document for a page's.
	sheetsKept     = "parsed sheets"
	textKept       = "measured text"
	glyphsKept     = "glyph atlas"
	pageGlyphsKept = "glyph atlases"
	// fontsKept is the name of light's own cache of fonts.
	fontsKept = "fonts"
	// cacheLook is how often the Tuning page says again what the caches
	// hold while it shows.
	cacheLook = 500 * time.Millisecond
)

// cacheKey names what the Tuning page says in one line: the caches of a
// name, those every page shares or those each document has of its own.
type cacheKey struct {
	name   string
	shared bool
}

// cacheState is what the caches of a key hold and did, summed.
type cacheState struct {
	caches.Stats
	cacheKey
	// many is how many caches are summed, and mixed whether they have
	// not all the same limit, as the pages loaded before and after it
	// changed.
	many  int
	mixed bool
}

// add sums st into the state.
func (c *cacheState) add(st caches.Stats) {
	if c.many == 0 {
		c.Limit = st.Limit
		c.LimitBytes = st.LimitBytes
	}
	if st.Limit != c.Limit {
		c.mixed = true
	}

	c.many++
	c.Entries += st.Entries
	c.Bytes += st.Bytes
	c.Hits += st.Hits
	c.Misses += st.Misses
	c.Drops += st.Drops
}

// keptDocument is a Document light holds, and what to call the page it is of.
type keptDocument struct {
	of  string
	doc *ui.Document
	// page is that page, nil for light's own window: two may have one name.
	page *web.Page
}

// windowsOwn is what the Document of a window itself is called among the pages.
const windowsOwn = "light"

// documents are the Documents light holds: each window's own, the pages
// its tabs keep, and those their frames show.
func (p *Profile) documents() []keptDocument {
	var docs []keptDocument
	for _, s := range p.screens {
		docs = append(docs, keptDocument{of: windowsOwn, doc: s.doc})
		for _, session := range s.sessions {
			docs = append(docs, session.documents()...)
		}
	}
	return docs
}

// documents are those of the pages the tab keeps and of their frames,
// which go by the name of the page they are in.
func (s *session) documents() []keptDocument {
	var docs []keptDocument
	for address, page := range s.pages {
		if page.Doc != nil {
			docs = append(docs, keptDocument{of: calledAs(page, address), doc: page.Doc, page: page})
		}
	}
	for page, set := range s.frames {
		for _, f := range set.frameList() {
			if f.page != nil && f.page.Doc != nil {
				docs = append(docs, keptDocument{
					of:   calledAs(page, page.Address),
					doc:  f.page.Doc,
					page: page,
				})
			}
		}
	}
	return docs
}

// calledAs is the title of page, else its address.
func calledAs(page *web.Page, address string) string {
	if page.Title != "" {
		return page.Title
	}

	return address
}

// cacheStates are the states of the caches of ember and of light, the
// shared ones first, in the order they are met.
func (p *Profile) cacheStates() []*cacheState {
	var states []*cacheState
	at := map[cacheKey]*cacheState{}
	add := func(st caches.Stats, shared bool) {
		key := cacheKey{name: st.Name, shared: shared}
		if at[key] == nil {
			at[key] = &cacheState{cacheKey: key}
			states = append(states, at[key])
		}
		at[key].add(st)
	}

	for _, st := range caches.Shared.Stats() {
		add(st, true)
	}
	fonts := p.fonts.Stats()
	fonts.Name = fontsKept
	add(fonts, true)
	for _, kept := range p.documents() {
		for _, st := range kept.doc.Caches().Stats() {
			add(st, false)
		}
	}
	return states
}

// cachesHeld are the caches as the developer tools list them: what each page keeps, by its name,
// and what all share.
func (p *Profile) cachesHeld() devtools.Caches {
	held := devtools.Caches{}
	at := map[cacheKey]int{}
	add := func(st caches.Stats, shared bool, page string, of int) {
		key := cacheKey{name: st.Name, shared: shared}
		if _, listed := at[key]; !listed {
			at[key] = len(held.List)
			held.List = append(held.List, devtools.Cache{Name: st.Name, Shared: shared})
		}
		cache := &held.List[at[key]]
		cache.Parts = append(cache.Parts, devtools.CachePart{Page: page, Of: of, Stats: st})
	}

	for _, st := range caches.Shared.Stats() {
		add(st, true, "", 0)
	}
	fonts := p.fonts.Stats()
	fonts.Name = fontsKept
	add(fonts, true, "", 0)

	for _, s := range p.screens {
		held.Pages += len(s.browser.Tabs)
	}
	pages := map[*web.Page]int{}
	for _, kept := range p.documents() {
		of, met := pages[kept.page]
		if !met {
			of = len(pages)
			pages[kept.page] = of
		}
		for _, st := range kept.doc.Caches().Stats() {
			add(st, false, kept.of, of)
		}
	}

	return held
}

// emptyCache empties the caches of key.
func (p *Profile) emptyCache(key cacheKey) {
	switch {
	case !key.shared:
		for _, kept := range p.documents() {
			kept.doc.Caches().Empty(key.name)
		}
	case key.name == fontsKept:
		p.fonts.Empty()
	default:
		caches.Shared.Empty(key.name)
	}
}

// emptyCaches empties every cache.
func (p *Profile) emptyCaches() {
	caches.Shared.EmptyAll()
	p.fonts.Empty()
	for _, kept := range p.documents() {
		kept.doc.Caches().EmptyAll()
	}
}

// said is what the Tuning page says of the caches: what they hold
// against their limit, and their hits, misses and drops since they were
// last emptied.
func (c *cacheState) said() string {
	return fmt.Sprintf("%s. %s, %s, %s.",
		c.holds(),
		counted(c.Hits, "hit", "hits"),
		counted(c.Misses, "miss", "misses"),
		counted(c.Drops, "drop", "drops"),
	)
}

func (c *cacheState) holds() string {
	held := counted(c.Entries, "entry", "entries")
	if c.Bytes > 0 {
		held = cacheBytes(c.Bytes) + ", " + held
	}

	limit := c.limit()
	switch {
	case c.shared && c.name == glyphsKept:
		return "In " + counted(c.many, "face", "faces") + ": holds " + held
	case c.shared && limit != "":
		return "Holds " + held + ", of at most " + limit
	case c.shared:
		return "Holds " + held
	case limit != "":
		held += ", of at most " + limit + " each"
	}
	return "In " + counted(c.many, "document", "documents") + ": holds " + held
}

// limit is the most each cache holds, "" where none has a bound or they
// have not all the same.
func (c *cacheState) limit() string {
	switch {
	case c.mixed || c.Limit == 0:
		return ""
	case c.LimitBytes:
		return cacheBytes(c.Limit)
	default:
		return counted(c.Limit, "entry", "entries")
	}
}

// cacheBytes is n bytes in kB or MB of 1024, as a cache's limit is set.
func cacheBytes(n int) string {
	const (
		kilo = 1 << 10
		mega = 1 << 20
	)
	in := func(unit float64) string {
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/unit), ".0")
	}
	switch {
	case n < kilo:
		return counted(n, "byte", "bytes")
	case n < mega:
		return in(kilo) + " kB"
	default:
		return in(mega) + " MB"
	}
}

// watchCaches says again what the caches hold while the Tuning page
// shows, every cacheLook, and asks for the frame that will.
func (s *Screen) watchCaches() {
	if s.cacheLines == nil {
		return
	}
	now := time.Now()
	if !now.Before(s.cachesNext) {
		s.showCaches()
		s.cachesNext = now.Add(cacheLook)
	}
	s.win.RequestFrameAt(s.cachesNext)
}

// showCaches says what each cache on the Tuning page holds now.
func (s *Screen) showCaches() {
	for _, state := range s.cacheStates() {
		if line := s.cacheLines[state.cacheKey]; line != nil {
			line.SetText(state.said())
		}
	}
}
