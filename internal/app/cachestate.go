package app

import (
	"fmt"
	"strings"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/ui"
)

// cacheState is a cache of the engine as the Tuning page shows it: the
// caches of its name summed, shared or one a Document, with how many
// there are (pages, or faces for a glyph atlas).
type cacheState struct {
	caches.Stats
	// shared is whether it is one cache every Document shares; else
	// many counts the caches of the name, one a Document or a face.
	shared bool
	many   int
	// mixed is whether those caches keep limits of their own, as the
	// pages loaded before and after their limit changed do.
	mixed bool
}

// documents are the Documents light holds: each window's own, the pages
// its tabs keep, and the documents their frames show.
func (p *Profile) documents() []*ui.Document {
	var docs []*ui.Document
	for _, s := range p.screens {
		docs = append(docs, s.doc)
		for _, session := range s.sessions {
			for _, page := range session.pages {
				if page.Doc != nil {
					docs = append(docs, page.Doc)
				}
			}
			for _, set := range session.frames {
				for _, f := range set.all {
					if f.page != nil && f.page.Doc != nil {
						docs = append(docs, f.page.Doc)
					}
				}
			}
		}
	}
	return docs
}

// cacheStates are the engine's caches by name, the shared ones first,
// each name summed over its caches, in the order first met: a glyph
// atlas is shared for light's own faces and a Document's for a page's.
func (p *Profile) cacheStates() []cacheState {
	type key struct {
		name   string
		shared bool
	}
	var states []cacheState
	at := map[key]int{}
	add := func(st caches.Stats, shared bool) {
		i, seen := at[key{st.Name, shared}]
		if !seen {
			at[key{st.Name, shared}] = len(states)
			first := caches.Stats{Name: st.Name, Limit: st.Limit, LimitBytes: st.LimitBytes}
			states = append(states, cacheState{Stats: first, shared: shared})
			i = len(states) - 1
		}
		state := &states[i]
		state.many++
		if st.Limit != state.Limit {
			state.mixed = true
		}
		state.Entries += st.Entries
		state.Bytes += st.Bytes
		state.Hits += st.Hits
		state.Misses += st.Misses
		state.Drops += st.Drops
	}
	for _, st := range caches.Shared.Stats() {
		add(st, true)
	}
	for _, doc := range p.documents() {
		for _, st := range doc.Caches().Stats() {
			add(st, false)
		}
	}
	return states
}

// emptyCache empties the shared cache named name, or the Documents' so
// named.
func (p *Profile) emptyCache(name string, shared bool) {
	if shared {
		caches.Shared.Empty(name)
		return
	}
	for _, doc := range p.documents() {
		doc.Caches().Empty(name)
	}
}

// emptyCaches empties every cache of the engine.
func (p *Profile) emptyCaches() {
	caches.Shared.EmptyAll()
	for _, doc := range p.documents() {
		doc.Caches().EmptyAll()
	}
}

// said is what the Tuning page says of a cache: what it holds against
// its limit, where it is one a page or a face how many there are, and
// its hits, misses and drops since it was last emptied.
func (c cacheState) said() string {
	held := fmt.Sprintf("%d entries", c.Entries)
	if c.Bytes > 0 {
		held = cacheBytes(c.Bytes) + ", " + held
	}
	limit := ""
	switch {
	case c.Limit > 0 && c.LimitBytes:
		limit = cacheBytes(c.Limit)
	case c.Limit > 0:
		limit = fmt.Sprintf("%d entries", c.Limit)
	}
	where := ""
	switch {
	case c.shared && limit != "":
		held += " of " + limit
	case c.shared:
	case c.Name == glyphAtlas:
		where = fmt.Sprintf("In %d faces: ", c.many)
	default:
		where = fmt.Sprintf("In %d pages: ", c.many)
		if limit != "" && !c.mixed {
			held += " (" + limit + " a page)"
		}
	}
	holds := "Holds "
	if where != "" {
		holds = where + "holds "
	}
	return fmt.Sprintf("%s%s. %d hits, %d misses, %d drops.", holds, held, c.Hits, c.Misses, c.Drops)
}

// glyphAtlas is the name of the caches one a face, not a page.
const glyphAtlas = "glyph atlas"

// cacheBytes is n bytes in kB or MB of 1024, as a cache's limit is set.
func cacheBytes(n int) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d bytes", n)
	case n < 1<<20:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/(1<<10)), ".0") + " kB"
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/(1<<20)), ".0") + " MB"
}

// cacheKey names a line of the Tuning page: a cache's name, shared or
// one a Document.
type cacheKey struct {
	name   string
	shared bool
}

// cacheLook is how often, in seconds, the Tuning page says again what
// the caches hold while it shows.
const cacheLook = 0.5

// watchCaches says again what the caches hold on the Tuning page while
// it shows, every cacheLook.
func (s *Screen) watchCaches() {
	if s.cacheLines == nil || s.clock-s.cacheLooked < cacheLook {
		return
	}
	s.showCaches()
}

// showCaches says what each cache on the Tuning page holds now.
func (s *Screen) showCaches() {
	s.cacheLooked = s.clock
	for _, state := range s.cacheStates() {
		if line := s.cacheLines[cacheKey{state.Name, state.shared}]; line != nil {
			line.SetText(state.said())
		}
	}
}

// emptyAllShown empties every cache, and says so on the Tuning page.
func (s *Screen) emptyAllShown() {
	s.emptyCaches()
	s.showCaches()
}
