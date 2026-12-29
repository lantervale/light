package app

import (
	"strings"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/config"
)

const (
	// tuningName is the page of the values a person may tune.
	tuningName = "tuning"
	// tuningTitle is what it is called.
	tuningTitle = "Tuning"
)

// tunable is a value of the Tuning page: a trade-off a person may move,
// with what it does, and what a higher and a lower value of it do.
type tunable struct {
	id, label, unit     string
	does, higher, lower string
	low, high           int
	of                  func(*config.Config) *int
	// bounds is the caches it is the limit of, whose state its row shows.
	bounds cacheKey
}

// tunables are the values the Tuning page shows, one row each: a value
// is added there once Merlin ruled its default.
func tunables() []tunable {
	return []tunable{{
		id:    "tune-sheet-cache",
		label: "Stylesheet cache",
		unit:  "MB",
		does: "The stylesheets light keeps parsed for every page, by the memory they take: a sheet read " +
			"lately, on this site or another, is not parsed again.",
		higher: "Higher: more sheets skip parsing when a page is loaded again or shares its sheets, for more " +
			"memory.",
		lower:  "Lower: less memory; 0 keeps none, and every sheet is parsed each time a page loads it.",
		low:    config.MinSheetCache,
		high:   config.MaxSheetCache,
		of:     func(c *config.Config) *int { return &c.SheetCache },
		bounds: cacheKey{name: sheetsKept, shared: true},
	}, {
		id:    "tune-font-cache",
		label: "Font cache",
		unit:  "MB",
		does: "The fonts light keeps for the next pages of the site that brought them, as long as the site says they " +
			"are fresh, so they are not asked for again.",
		higher: "Higher: more sites show their next pages without asking for their fonts, for more memory.",
		lower:  "Lower: less memory; 0 keeps none, and every page asks for its fonts.",
		low:    config.MinFontCache,
		high:   config.MaxFontCache,
		of:     func(c *config.Config) *int { return &c.FontCache },
		bounds: cacheKey{name: fontsKept, shared: true},
	}, {
		id:    "tune-measured-text",
		label: "Measured text",
		unit:  "MB",
		does: "The text each page keeps measured in its fonts, so a word seen before is not shaped again when the " +
			"page lays out again. It applies to the pages loaded from now on.",
		higher: "Higher: a long article's every word stays measured across its layouts (16 MB holds the longest " +
			"pages whole), for more memory a page.",
		lower: "Lower: less memory a page; the oldest half leaves sooner and is shaped again at the next layout. " +
			"0 keeps none, and every word is shaped at every layout.",
		low:    config.MinMeasuredText,
		high:   config.MaxMeasuredText,
		of:     func(c *config.Config) *int { return &c.MeasuredText },
		bounds: cacheKey{name: textKept},
	}, {
		id:    "tune-page-elements",
		label: "Length of a page",
		unit:  "elements",
		does: "How much of a very long page is read and shown. Past it, a bar says that the end is missing, and " +
			"the scripts there do not run. It applies to the pages loaded from now on.",
		higher: "Higher: longer pages are whole, for about 6.5 MB of memory each thousand elements, and slower typing " +
			"in them.",
		lower: "Lower: a page that never ends takes less memory; more long pages lose their end.",
		low:   config.MinPageElements,
		high:  config.MaxPageElements,
		of:    func(c *config.Config) *int { return &c.PageElements },
	}, {
		id:    "tune-page-text",
		label: "Text of a page",
		unit:  "MB",
		does: "How much of a very long page's text is read, its markup with it. Past it, a bar says that the end is " +
			"missing, and the scripts there do not run. It applies to the pages loaded from now on.",
		higher: "Higher: longer pages are whole, for about 0.4 s and 70 to 100 MB of memory each MB, and the window " +
			"does not move in that time. Typing then answers more slowly in a page of very many elements, and not in " +
			"a long article. A shorter page costs nothing more.",
		lower: "Lower: a very long page shows sooner and takes less memory; more long pages lose their end.",
		low:   config.MinPageText,
		high:  config.MaxPageText,
		of:    func(c *config.Config) *int { return &c.PageText },
	}, {
		id:    "tune-left-pages",
		label: "Pages you left",
		unit:  "MB",
		does: "The pages the tabs of a window left, kept so that Back and Forward show them at once. Past it, the one " +
			"left the longest ago is let go of, and fetched again when you come back to it. One with a field you filled " +
			"in stays.",
		higher: "Higher: more pages are there at once, for more memory.",
		lower:  "Lower: less memory; 0 keeps none, and Back always fetches the page again.",
		low:    config.MinLeftPages,
		high:   config.MaxLeftPages,
		of:     func(c *config.Config) *int { return &c.LeftPages },
	}}
}

// tuningBody is the Tuning page: the presets and the values they set;
// each other value a field that applies as it changes, with what it
// does, what higher and lower do and the state of the caches it bounds;
// then the other caches.
func tuningBody(s *Screen) []*ui.Node {
	s.fields = nil
	s.cacheLines = map[cacheKey]*ui.Node{}
	states := map[cacheKey]*cacheState{}
	listed := s.cacheStates()
	for _, state := range listed {
		states[state.cacheKey] = state
	}

	body := []*ui.Node{
		html.H1(ui.Text(tuningTitle)),
		html.P(ui.Class("hint"), ui.Text("Values that trade memory, quality or care for speed. Each applies as it "+
			"changes, and is kept with the settings.")),
	}
	body = append(body, s.presetRow())
	for _, value := range choosables() {
		body = append(body, s.choiceRow(value))
	}
	for _, t := range tunables() {
		row := s.tuningRow(t)
		if state := states[t.bounds]; state != nil {
			row.Append(s.cacheLine(t.id, state))
		}
		body = append(body, row)
	}

	body = append(body, s.cachesHead()...)
	for _, state := range listed {
		if s.cacheLines[state.cacheKey] == nil {
			body = append(body, s.cacheRow(state))
		}
	}
	return body
}

// tuningRow is the row of t: its field, with what it does, then what
// higher and lower do, under it.
func (s *Screen) tuningRow(t tunable) *ui.Node {
	hint := t.does + " In " + t.unit + ","
	row := s.numberSetting(t.id, t.label, hint, t.low, t.high, t.of)
	row.SetAttr("id", t.id+"-row")
	row.Append(
		html.Span(ui.Class("hint"), ui.Text(t.higher)),
		html.Span(ui.Class("hint"), ui.Text(t.lower)),
	)
	return row
}

// cachesHead is the head of the caches no value bounds, with the button
// that empties every cache of the page.
func (s *Screen) cachesHead() []*ui.Node {
	emptyAll := html.Button(
		ui.ID("caches-empty-all"),
		ui.Text("Empty all"),
		ui.OnClick(func() {
			s.emptyCaches()
			s.showCaches()
		}),
	)
	head := html.Div(
		ui.ID("caches-head"),
		html.H2(ui.Text("Caches")),
		emptyAll,
	)
	hint := html.P(
		ui.Class("hint"),
		ui.Text("What light keeps to draw again faster. A cache emptied fills again as pages draw, and they look "+
			"the same. Empty all empties those above too."),
	)
	return []*ui.Node{head, hint}
}

// cacheRow is the row of a cache no value bounds.
func (s *Screen) cacheRow(state *cacheState) *ui.Node {
	label := strings.ToUpper(state.name[:1]) + state.name[1:]
	switch state.name {
	case glyphsKept:
		label += " of light's fonts"
	case pageGlyphsKept:
		label += " of the pages' fonts"
	}

	id := "cache-" + strings.ReplaceAll(state.name, " ", "-")
	return html.Div(
		ui.ID(id+"-row"),
		ui.Class("setting"),
		html.Label(ui.Text(label)),
		s.cacheLine(id, state),
	)
}

// cacheLine is the state of a cache, said again while the page shows
// (watchCaches), with the button that empties it.
func (s *Screen) cacheLine(id string, state *cacheState) *ui.Node {
	key := state.cacheKey
	said := html.Span(
		ui.ID(id+"-state"),
		ui.Class("hint"),
		ui.Text(state.said()),
	)
	s.cacheLines[key] = said

	emptyIt := html.Button(
		ui.ID(id+"-empty"),
		ui.Text("Empty"),
		ui.OnClick(func() {
			s.emptyCache(key)
			s.showCaches()
		}),
	)
	return html.Div(ui.Class("cache"), said, emptyIt)
}
