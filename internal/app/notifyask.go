package app

import (
	_ "embed"
	"strconv"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/pkg/config"
)

//go:embed notifyask.css
var notifyAskSheet string

// notifyNotch is how far the card's notch stands from the label's middle.
const notifyNotch = 40

// notifyAsking is the shown page's question whether its site may notify:
// a label in the address field while its site waits for an answer, and
// the card it opens.
type notifyAsking struct {
	label *ui.Node
	card  *ui.Node
}

// buildNotifyAsk makes the label and the card, once.
func (s *Screen) buildNotifyAsk() {
	n := &s.notifyAsk
	css.AddSheet(s.doc, notifyAskSheet)
	pill := html.Span(ui.Class("pill"), ui.Text("Notifications?"))
	n.label = html.Button(
		ui.ID("notify-label"),
		ui.Attr("aria-haspopup", "dialog"),
		ui.Attr("aria-label", "This site asks to show notifications"),
		pill,
		ui.OnClick(s.toggleNotifyAsk),
	)
	s.field.Remove(s.star)
	s.field.Append(n.label, s.star)
	n.card = html.Div(
		ui.ID("notify-ask"),
		ui.Class("sheet"),
		ui.Attr("role", "dialog"),
		ui.Attr("aria-label", "Notifications of this site"),
		ui.OnBack(func(e ui.Event) {
			s.closeNotifyAsk(true)
			e.StopPropagation()
		}),
	)
	s.view.Parent().Append(n.card)
}

// notifyAskOpen reports whether the card is open.
func (s *Screen) notifyAskOpen() bool { return s.notifyAsk.card.HasClass("shown") }

// askingToNotify is the site of the shown page when it waits for an answer, ""
// for none.
func (s *Screen) askingToNotify() string {
	origin := originOf(shownBy(s.browser.Tab().Current()))
	for _, asked := range s.notifying.asks {
		if asked == origin && origin != "" {
			return origin
		}
	}
	return ""
}

func (s *Screen) toggleNotifyAsk() {
	if s.notifyAskOpen() {
		s.closeNotifyAsk(false)
		return
	}
	s.openNotifyAsk()
}

// openNotifyAsk opens the card of the shown page's site: who asks, and
// the two answers.
func (s *Screen) openNotifyAsk() {
	origin := s.askingToNotify()
	if origin == "" {
		return
	}
	s.menu.Close()
	s.closePanel(false)
	s.closeCard(false)
	s.closeChoices()
	s.closeSheets(s.notifyAsk.card)
	answer := func(rule config.NotifyRule) func() {
		return func() {
			s.answerNotifications(origin, rule)
			s.closeNotifyAsk(true)
		}
	}
	card := s.notifyAsk.card
	empty(card)
	head := sheetHead(s.siteTile(origin, "big"), "notify-ask", siteOf(origin)+" asks to show notifications",
		"In this Mac's notifications, while light runs", nil)
	block := html.Button(ui.ID("notify-block"), ui.Text("Block"), ui.OnClick(answer(config.NotifyBlocked)))
	allow := html.Button(ui.ID("notify-allow"), ui.Text("Allow"), ui.OnClick(answer(config.NotifyAllowed)))
	card.Append(html.Span(ui.Class("notch")), head, sheetFoot([]*ui.Node{block}, allow))
	card.AddClass("shown")
	s.notifyAsk.label.SetAttr("aria-expanded", "true")
}

// closeNotifyAsk closes the card, the question left as it is.
func (s *Screen) closeNotifyAsk(refocus bool) {
	n := &s.notifyAsk
	if !s.notifyAskOpen() {
		return
	}
	n.card.RemoveClass("shown")
	empty(n.card)
	n.label.SetAttr("aria-expanded", "false")
	if refocus && n.label.HasClass("shown") {
		s.doc.Focus(n.label)
	}
}

// followNotifyAsk shows the label while the shown page's site waits for
// an answer, keeps the open card under it, and closes the card when it
// is left or the question went.
func (s *Screen) followNotifyAsk() {
	n := &s.notifyAsk
	waits := s.askingToNotify() != ""
	toggle(n.label, "shown", waits)
	if !s.notifyAskOpen() {
		return
	}
	if !waits || s.choosing() || s.cardOpen() || s.panelOpen() || s.leftBy(n.card, n.label) {
		s.closeNotifyAsk(false)
		return
	}
	s.hang(n.card, n.label, notifyNotch)
}

// notificationsSetting is the settings' list of the sites answered on
// notifications, each with its answer and a button that forgets it, so
// that its pages ask again.
func (s *Screen) notificationsSetting() *ui.Node {
	list := html.Div(ui.ID("set-notifications"), ui.Class("setting"))
	fill := func() {
		empty(list)
		rows := s.notifyRows()
		if len(rows) == 0 {
			list.Append(html.Span(ui.Class("hint"), ui.Text("No site has asked to show notifications yet.")))
			return
		}
		list.Append(rows...)
	}
	fill()
	s.fields = append(s.fields, fill)

	return list
}

// notifyRows are the rows of the sites answered: allowed, then blocked.
func (s *Screen) notifyRows() []*ui.Node {
	var rows []*ui.Node
	for _, kind := range []struct {
		listed, said string
	}{
		{s.config.NotifyAllowedSites, "Allowed"},
		{s.config.NotifyBlockedSites, "Blocked"},
	} {
		for _, origin := range config.Origins(kind.listed) {
			forget := html.Button(ui.ID("forget-notify-"+strconv.Itoa(len(rows))), ui.Text("Forget"),
				ui.Attr("aria-label", "Forget "+origin), ui.OnClick(func() {
					s.configure(func(c *config.Config) { *c = c.WithNotifyRule(origin, config.NotifyAsk) })
				}))
			row := html.Div(
				ui.Class("site-rule"),
				html.Span(ui.Class("origin"), ui.Text(origin)),
				html.Span(ui.Class("hint"), ui.Text(kind.said)),
				forget,
			)
			rows = append(rows, row)
		}
	}
	return rows
}

// frameNotifications are the notifications of a frame's page: it asks
// nobody and shows nothing, its permission default, as it waits.
func frameNotifications() *dom.Notifications {
	return &dom.Notifications{
		Permission: func() string { return "default" },
		Ask:        func() {},
		Show:       func(int, string, string) {},
	}
}
