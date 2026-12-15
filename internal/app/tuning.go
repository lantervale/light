package app

import (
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
	}}
}

// tuningBody is the Tuning page: each value a field that applies as it
// changes, with what it does and what higher and lower do.
func tuningBody(s *Screen) []*ui.Node {
	s.fields = nil
	body := []*ui.Node{
		ui.H1(ui.Text(tuningTitle)),
		ui.P(ui.Class("hint"), ui.Text("Values that trade memory, quality or care for speed. Each applies as it "+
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
		ui.Span(ui.Class("hint"), ui.Text(t.higher)),
		ui.Span(ui.Class("hint"), ui.Text(t.lower)),
	)
	return row
}
