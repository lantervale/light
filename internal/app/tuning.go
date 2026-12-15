package app

import (
	"strings"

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
	// cache is the name of the engine's cache it bounds, whose state the
	// row shows under it; "" for none.
	cache string
}

// tunables are the values the Tuning page shows, one row each: a value
// is added there once Merlin ruled its default.
func tunables() []tunable {
	return []tunable{{
		id:    "tune-sheet-cache",
		label: "Stylesheet cache",
		unit:  "MB",
		does: "The stylesheets light keeps parsed for every page, by the size of their text: a sheet read " +
			"lately, on this site or another, is not parsed again.",
		higher: "Higher: more sheets skip parsing when a page is loaded again or shares its sheets, for more " +
			"memory.",
		lower: "Lower: less memory; 0 keeps none, and every sheet is parsed each time a page loads it.",
		low:   config.MinSheetCache,
		high:  config.MaxSheetCache,
		of:    func(c *config.Config) *int { return &c.SheetCache },
		cache: "parsed sheets",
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
		low:   config.MinMeasuredText,
		high:  config.MaxMeasuredText,
		of:    func(c *config.Config) *int { return &c.MeasuredText },
		cache: "measured text",
	}}
}

// tuningBody is the Tuning page: each value a field that applies as it
// changes, with what it does and what higher and lower do, and the
// state of the cache it bounds under it; then the engine's other
// caches, each emptied on its own or all at once.
func tuningBody(s *Screen) []*ui.Node {
	s.fields = nil
	s.cacheLines = map[cacheKey]*ui.Node{}
	states := s.cacheStates()
	body := []*ui.Node{
		ui.H1(ui.Text(tuningTitle)),
		ui.P(ui.Class("hint"), ui.Text("Values that trade memory, quality or care for speed. Each applies as it "+
			"changes, and is kept with the settings.")),
	}
	bounded := map[string]bool{}
	for _, t := range tunables() {
		body = append(body, s.tuningRow(t, states))
		bounded[t.cache] = true
	}
	body = append(body,
		ui.Div(
			ui.ID("caches-head"),
			ui.H2(ui.Text("Caches")),
			ui.Button(ui.ID("caches-empty-all"), ui.Text("Empty all"), ui.OnClick(s.emptyAllShown)),
		),
		ui.P(ui.Class("hint"), ui.Text("What the engine keeps to draw again faster. Emptying one costs the time "+
			"to fill it again, and draws the same pages.")),
	)
	for _, state := range states {
		if !bounded[state.Name] {
			body = append(body, s.cacheRow(state))
		}
	}
	return body
}

// tuningRow is the row of t: its field, with what it does, then what
// higher and lower do, under it, and the state of the cache it bounds.
func (s *Screen) tuningRow(t tunable, states []cacheState) *ui.Node {
	hint := t.does + " In " + t.unit + ","
	row := s.numberSetting(t.id, t.label, hint, t.low, t.high, t.of)
	row.SetAttr("id", t.id+"-row")
	row.Append(
		ui.Span(ui.Class("hint"), ui.Text(t.higher)),
		ui.Span(ui.Class("hint"), ui.Text(t.lower)),
	)
	for _, state := range states {
		if state.Name == t.cache {
			row.Append(s.cacheLine(t.id, state))
		}
	}
	return row
}

// cacheRow is the row of a cache no value bounds: its name, its state
// and its Empty button.
func (s *Screen) cacheRow(state cacheState) *ui.Node {
	id := cacheID(state)
	label := strings.ToUpper(state.Name[:1]) + state.Name[1:]
	switch {
	case state.shared:
		label += " (shared)"
	case state.Name == glyphAtlas:
		label += " (page fonts)"
	}
	row := ui.Div(
		ui.ID(id+"-row"),
		ui.Class("setting"),
		ui.Label(ui.Text(label)),
		s.cacheLine(id, state),
	)
	return row
}

// cacheLine is the state of a cache, kept up to date while the page
// shows (watchCaches), with the button that empties it.
func (s *Screen) cacheLine(id string, state cacheState) *ui.Node {
	said := ui.Span(ui.ID(id+"-state"), ui.Class("hint"), ui.Text(state.said()))
	s.cacheLines[cacheKey{state.Name, state.shared}] = said
	empty := ui.Button(ui.ID(id+"-empty"), ui.Text("Empty"), ui.OnClick(func() {
		s.emptyCache(state.Name, state.shared)
		s.showCaches()
	}))
	line := ui.Div(ui.Class("cache"), said, empty)
	return line
}

// cacheID is the id a cache's row is known by on the page.
func cacheID(state cacheState) string {
	id := "cache-" + strings.ReplaceAll(state.Name, " ", "-")
	if state.shared {
		id += "-shared"
	}
	return id
}
