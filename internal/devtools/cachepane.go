package devtools

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// cachePane is what is beside the table once a line is chosen: the cache's figures, and what each
// page holds of it.
type cachePane struct {
	node, name, keeps *ui.Node
	warning, warned   *ui.Node
	split, pages      *ui.Node
	facts             map[string]*ui.Node
	lines             []*cachePage
	lane              *cacheLane
}

// cachePage is the line of a page.
type cachePage struct {
	name, held, reused, share *ui.Node
}

// The figures of the pane, by their names.
const (
	heldFact    = "Held"
	limitFact   = "Limit"
	entriesFact = "Entries"
	reusedFact  = "Reused"
	madeFact    = "Made"
	droppedFact = "Dropped"
)

func newCachePane(p *Panel, closes, records func()) *cachePane {
	c := &cachePane{
		name:   html.Span(ui.ID("dt-caches-name")),
		keeps:  html.Span(ui.ID("dt-caches-keeps")),
		warned: html.Span(),
		pages:  html.Div(ui.ID("dt-caches-pages")),
		facts:  map[string]*ui.Node{},
		lane:   newCacheLane(records),
	}
	c.warning = html.Div(ui.ID("dt-caches-warning"), p.Icon(pictureWarn), c.warned)
	c.split = html.Div(
		ui.Class("dt-caches-part"),
		html.H4(ui.Text("By page")),
		c.pages,
	)
	cross := html.Button(
		ui.ID("dt-caches-close"),
		ui.Class("dt-glyph"),
		ui.Attr("title", "Close"),
		ui.Attr("aria-label", "Close"),
		p.Icon("close"),
		ui.OnClick(closes),
	)
	head := html.Div(
		ui.Class("dt-caches-head"),
		c.name,
		c.keeps,
		html.Div(ui.Class("dt-space")),
		cross,
	)
	body := html.Div(
		ui.Class("dt-caches-body"),
		c.warning,
		html.Div(ui.Class("dt-caches-part"), c.figures()),
		c.split,
		c.lane.node,
	)

	c.node = html.Div(ui.ID("dt-caches-detail"), head, body)
	c.node.Append(p.edgeGrip("dt-grip-caches-detail", "caches.detail", c.node,
		edge{own: 350, least: 240, most: 640, left: true}))

	return c
}

// figures is the grid of the six figures, two a row.
func (c *cachePane) figures() *ui.Node {
	grid := html.Div(ui.ID("dt-caches-facts"))
	for _, name := range []string{heldFact, limitFact, entriesFact, reusedFact, madeFact, droppedFact} {
		value := html.Span()
		c.facts[name] = value
		grid.Append(html.Span(ui.Class("dt-name"), ui.Text(name)), value)
	}

	return grid
}

// say has the pane tell of cache, or leaves it for nil.
func (c *cachePane) say(cache *Cache) {
	toggle(c.node, "shown", cache != nil)
	if cache == nil {
		return
	}

	is := knownAs(*cache)
	sum := cache.sum()
	setText(c.name, is.name)
	setText(c.keeps, is.keeps)
	toggle(c.warning, "away", !overflows(sum))
	setText(c.warned, "Fills up: "+times(sum.Drops)+" dropped to make room")

	setText(c.facts[heldFact], heldOf(sum))
	setText(c.facts[limitFact], limitOf(sum))
	setText(c.facts[entriesFact], grouped(sum.Entries))
	setText(c.facts[reusedFact], times(sum.Hits))
	setText(c.facts[madeFact], times(sum.Misses))
	setText(c.facts[droppedFact], times(sum.Drops))

	toggle(c.split, "away", cache.Shared)
	if !cache.Shared {
		c.sayPages(cache.byPage())
	}
}

func (c *cachePane) sayPages(parts []CachePart) {
	for len(c.lines) < len(parts) {
		c.lines = append(c.lines, newCachePage())
	}
	var cells []*ui.Node
	for i, part := range parts {
		line := c.lines[i]
		line.say(part)
		cells = append(cells, line.name, line.held, line.reused, line.share.Parent())
	}
	refill(c.pages, cells)
}

func newCachePage() *cachePage {
	line := &cachePage{
		name:   html.Span(ui.Class("dt-caches-page")),
		held:   html.Span(ui.Class("dt-caches-figure")),
		reused: html.Span(ui.Class("dt-caches-figure")),
		share:  html.Span(),
	}
	html.Span(ui.Class("dt-share"), line.share)

	return line
}

func (l *cachePage) say(part CachePart) {
	share := reused(part.Stats)
	setText(l.name, part.Page)
	l.name.SetAttr("title", part.Page)
	setText(l.held, heldOf(part.Stats))
	setText(l.reused, "–")
	if share >= 0 {
		setText(l.reused, percent(share))
	}
	css.SetStyle(l.share, "width: "+percent(max(share, 0)))
}

// byPage are the parts of c a page each, those of its frames in it, what holds the most first,
// but for the pages that never used it.
func (c Cache) byPage() []CachePart {
	var pages []CachePart
	at := map[int]int{}
	for _, part := range c.Parts {
		if part.Entries == 0 && part.Hits+part.Misses == 0 {
			continue
		}
		i, met := at[part.Of]
		if !met {
			at[part.Of] = len(pages)
			pages = append(pages, part)
			continue
		}
		pages[i].Stats = added(pages[i].Stats, part.Stats)
	}

	slices.SortFunc(pages, func(a, b CachePart) int {
		return cmp.Or(
			cmp.Compare(b.Bytes, a.Bytes),
			cmp.Compare(a.Page, b.Page),
			cmp.Compare(a.Of, b.Of),
		)
	})

	return pages
}

// added is a with what b holds and did.
func added(a, b caches.Stats) caches.Stats {
	a.Entries += b.Entries
	a.Bytes += b.Bytes
	a.Hits += b.Hits
	a.Misses += b.Misses
	a.Drops += b.Drops

	return a
}

// times is a count of what a cache did, its thousands apart.
func times(n uint64) string {
	digits := strconv.FormatUint(n, 10)
	for at := len(digits) - 3; at > 0; at -= 3 {
		digits = digits[:at] + "," + digits[at:]
	}

	return digits
}
