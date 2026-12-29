package app

import (
	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/internal/web"
)

// fontsKept is the name of light's own cache of fonts, among those of ember.
const fontsKept = "fonts"

// cacheKey names caches as the developer tools list them: those of a
// name, that every page shares or that each document has of its own.
type cacheKey struct {
	name   string
	shared bool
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
