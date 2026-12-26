package app

import (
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
		low:  config.MinMeasuredText,
		high: config.MaxMeasuredText,
		of:   func(c *config.Config) *int { return &c.MeasuredText },
	}}
}

// tuningBody is the Tuning page: each value a field that applies as it
// changes, with what it does and what higher and lower do.
func tuningBody(s *Screen) []*ui.Node {
	s.fields = nil
	body := []*ui.Node{
		html.H1(ui.Text(tuningTitle)),
		html.P(ui.Class("hint"), ui.Text("Values that trade memory, quality or care for speed. Each applies as it "+
			"changes, and is kept with the settings.")),
	}
	for _, t := range tunables() {
		body = append(body, s.tuningRow(t))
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
