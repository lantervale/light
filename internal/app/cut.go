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
	// read is the page whose bar was closed last.
	read *web.Page
}

// tellCut shows the bar while the shown page is one that was cut, until it
// is closed.
func (s *Screen) tellCut() {
	bar, page := &s.cut, s.shownPage()
	if page != nil && (!page.Cut() || page == bar.read) {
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

	shown := thousands(web.Elements)
	says := html.Span(
		ui.ID("cut-says"),
		ui.Text("This page is very long. light shows its first "+shown+" elements, and not its end."),
	)
	dismiss := html.Button(
		ui.ID("cut-close"),
		ui.Text("Close"),
		ui.OnClick(func() {
			bar.read = page
			s.closeCut()
		}),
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

func (s *Screen) closeCut() {
	bar := &s.cut
	if bar.node != nil {
		bar.node.Parent().Remove(bar.node)
	}
	bar.page, bar.node = nil, nil
}

// thousands writes n, of a thousand or more, with a comma before its last
// three figures.
func thousands(n int) string {
	figures := strconv.Itoa(n)
	at := len(figures) - 3

	return figures[:at] + "," + figures[at:]
}
