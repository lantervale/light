package app

import (
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/devtools"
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
		does: "The stylesheets light keeps parsed for every page, by the memory they take: a sheet read " +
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
	}, {
		id:    "tune-kept-shadows",
		label: "Kept shadows",
		unit:  "points",
		does: "The shapes of blurred shadows kept for every page, so that one drawn before is not worked out again. " +
			"The more rounded and blurred a shadow is, the more points its shape has. 1,048,576 points take " +
			"some 40 to 100 MB, and only where pages have that many: twelve ordinary ones, one after the other, " +
			"came to 180,000.",
		higher: "Higher: several shadows larger than the screen stay kept side by side, for more memory.",
		lower: "Lower: less memory; past it all are let go of but the last one, and a page with very large shadows " +
			"moves less smoothly, as each is worked out again. 0 keeps the last one alone.",
		low:  config.MinKeptShadows,
		high: config.MaxKeptShadows,
		of:   func(c *config.Config) *int { return &c.KeptShadows },
	}}
}

// tuningBody is the Tuning page: the way to what the caches hold, the
// presets and the values they set, then each other value a field that
// applies as it changes, with what it does and what higher and lower do.
func tuningBody(s *Screen) []*ui.Node {
	s.fields = nil
	body := []*ui.Node{
		html.H1(ui.Text(tuningTitle)),
		html.P(ui.Class("hint"), ui.Text("Values that trade memory, quality or care for speed. Each applies as it "+
			"changes, and is kept with the settings.")),
		s.cachesLink(),
	}
	body = append(body, s.presetRow())
	for _, value := range choosables() {
		body = append(body, s.choiceRow(value))
	}
	for _, t := range tunables() {
		body = append(body, s.tuningRow(t))
	}

	return body
}

// cachesLink leads to the tab of the developer tools that shows what the
// caches hold.
func (s *Screen) cachesLink() *ui.Node {
	link := html.Button(
		ui.ID("tuning-caches"),
		ui.Text("Caches"),
		ui.OnClick(s.openCaches),
	)

	return html.P(
		ui.Class("hint"),
		ui.Text("What light keeps in memory now: "),
		link,
	)
}

// openCaches opens the developer tools on the Caches tab.
func (s *Screen) openCaches() {
	tools := &s.session().tools
	tools.Open = true
	tools.Tab = devtools.CachesTab
	s.show()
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
