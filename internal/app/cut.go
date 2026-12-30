package app

import (
	_ "embed"
	"strconv"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
)

//go:embed cut.css
var cutSheet string

// cutBar is the bar under the header that says the end of a page is not
// shown.
type cutBar struct {
	styled bool
	page   *web.Page
	node   *ui.Node
}

// tellCut shows the bar while the shown page is one that was cut, until it
// is closed.
func (s *Screen) tellCut() {
	bar, page := &s.cut, s.shownPage()
	if page != nil && !page.Cut() {
		page = nil
	}

	if page != bar.page {
		s.closeCut()
		if page != nil {
			s.openCut(page)
		}
	}
	if bar.node != nil {
		toggle(bar.node, "dark", s.dark())
	}
}

func (s *Screen) openCut(page *web.Page) {
	bar := &s.cut
	if !bar.styled {
		bar.styled = true
		css.AddSheet(s.doc, cutSheet)
	}

	shown := thousands(page.ReadUpTo()) + " elements"
	if text := page.TextUpTo(); text > 0 {
		shown = strconv.Itoa(text>>20) + " MB of text"
	}
	says := html.Span(
		ui.ID("cut-says"),
		ui.Text("This page is very long. light shows its first "+shown+", and not its end."),
	)
	dismiss := html.Button(
		ui.ID("cut-close"),
		ui.Text("Close"),
		ui.OnClick(s.dismissCut),
	)

	bar.page = page
	bar.node = html.Div(
		ui.ID("cut"),
		ui.Attr("role", "status"),
		says,
		dismiss,
	)
	s.status.Parent().Append(bar.node)
}

// dismissCut closes the bar for good, for the page it is of. The button asks for that page as it is
// pressed: a bar taken off the window may be held for a while, and must not hold a page with it.
func (s *Screen) dismissCut() {
	if page := s.cut.page; page != nil {
		page.ToldOfCut()
	}
	s.closeCut()
}

func (s *Screen) closeCut() {
	bar := &s.cut
	if bar.node != nil {
		bar.node.Remove()
	}
	bar.page, bar.node = nil, nil
}

// thousands writes n with a comma before each three of its figures.
func thousands(n int) string {
	figures := strconv.Itoa(n)
	for at := len(figures) - 3; at > 0; at -= 3 {
		figures = figures[:at] + "," + figures[at:]
	}

	return figures
}
