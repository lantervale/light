package app

import (
	_ "embed"
	"errors"
	"time"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/tabs"
)

//go:embed sendagain.css
var sendAgainSheet string

// errAnswerGone is a page that answered a form, and that light has no more: only the form, sent
// again, would give it.
var errAnswerGone = errors.New("light no longer has the answer of its form")

// answerYes is the value the question closes with when the reader has the form sent again.
const answerYes = "send"

// takesNoPress is how long the question takes no yes after it shows: a page chooses when it
// comes, and could have the reader press where it will stand.
const takesNoPress = 500 * time.Millisecond

// resending is the question whether the form that page answered is sent again.
type resending struct {
	page *web.Page
	node *ui.Node
	// yes is its button that sends, disabled until then.
	yes  *ui.Node
	then time.Time
	// styled is whether the window has the sheet of the question and of the page.
	styled bool
}

func (s *Screen) styleSendAgain() {
	if !s.resending.styled {
		s.resending.styled = true
		css.AddSheet(s.doc, sendAgainSheet)
	}
}

// formGone is what shows in the place of an answer light no longer has. It has the form sent
// where light still has that.
func (s *Screen) formGone(address string) shownPage {
	says := "It was the answer to a form you sent to " + hostOf(address) + ". light no longer has it, and has not " +
		"sent the form again: that could repeat what it did, such as an order or a payment."
	body := []*ui.Node{
		html.H1(ui.Text("This page came from a form")),
		html.P(ui.Text(says)),
	}
	if s.canSendAgain(s.browser.Tab()) {
		s.styleSendAgain()
		send := html.Button(ui.ID("send-again"), ui.Text("Send the form again"), ui.OnClick(s.sendAgain))
		body = append(body, html.P(send))
	}

	return shownPage{class: "unreachable", body: body}
}

func (s *Screen) canSendAgain(tab *tabs.Tab) bool {
	kept := s.sessionOf(tab).answerOf(tab)

	return kept != nil && kept.form != nil
}

// sendAgain sends the form that the shown page answers once more, as the reader said.
func (s *Screen) sendAgain() {
	tab, session := s.browser.Tab(), s.session()
	if !s.canSendAgain(tab) || s.loading() {
		return
	}

	kept := session.answerOf(tab)
	session.posts[kept.address] = *kept.form
	session.note = ""
	s.keep(tab)
	s.depart(kept.address, true, func() { s.restore(tab, "") })
}

// ofForm reports whether the page that tab stands on is what a form gave, so that only the
// form, sent again, would give it.
func (session *session) ofForm(tab *tabs.Tab) bool {
	page, kept := session.pages[shownBy(tab.Current())], session.answerOf(tab)
	if page == nil || kept == nil || kept.named {
		return false
	}

	return page.Posted() || errors.Is(page.Err, errAnswerGone)
}

// reloadPage fetches the shown page again. One that answered a form asks the reader first, as
// the form is what would be sent.
func (s *Screen) reloadPage() {
	tab, session := s.browser.Tab(), s.session()
	address := tab.Current()
	if !session.ofForm(tab) {
		s.keep(tab)
		s.depart(address, true, func() { s.restore(tab, "") })
		return
	}
	if s.canSendAgain(tab) {
		s.askToSendAgain(session.pages[shownBy(address)])
	}
}

// reloadByPage is the reload a script of the page of tab asks for. Once the reader said no to
// sending its form again, the page asks no more until they press something in it.
func (s *Screen) reloadByPage(tab *tabs.Tab, page *web.Page) {
	session := s.sessionOf(tab)
	if session.ofForm(tab) && (tab != s.browser.Tab() || session.declined == page) {
		return
	}

	s.reloadOrStop()
}

func (s *Screen) askToSendAgain(page *web.Page) {
	q := &s.resending
	if q.node != nil {
		return
	}
	s.styleSendAgain()

	title := "Send the form again?"
	says := "This page is the answer to a form you sent. To reload it, light has to send the form to " +
		hostOf(page.Address) + " again, which could repeat what it did, such as an order or a payment."
	cancel := html.Button(
		ui.ID("resend-cancel"),
		ui.Text("Cancel"),
		ui.Value("cancel"),
		ui.Attr("formmethod", "dialog"),
		ui.Attr("autofocus", ""),
	)
	send := html.Button(
		ui.ID("resend-send"),
		ui.Text("Send again"),
		ui.Value(answerYes),
		ui.Attr("formmethod", "dialog"),
		ui.Attr("disabled", ""),
	)

	q.page = page
	q.yes, q.then = send, time.Now().Add(takesNoPress)
	s.win.RequestFrameAt(q.then)
	q.node = html.Dialog(
		ui.ID("resend"),
		ui.Attr("role", "alertdialog"),
		ui.Attr("aria-label", title),
		ui.OnClose(s.answeredSendAgain),
		html.H2(ui.Text(title)),
		html.P(ui.Text(says)),
		html.Div(ui.ID("resend-buttons"), cancel, send),
	)
	toggle(q.node, "dark", s.dark())
	s.doc.Body().Append(q.node)
	s.doc.ShowModal(q.node)
}

func (s *Screen) answeredSendAgain(e ui.Event) {
	q := &s.resending
	if q.node == nil || e.Node != q.node {
		return
	}

	page := q.page
	s.unaskSendAgain()
	if e.Value == answerYes {
		s.sendAgain()
		return
	}
	s.session().declined = page
}

func (s *Screen) unaskSendAgain() {
	q := &s.resending
	node := q.node
	q.page, q.node, q.yes = nil, nil, nil
	s.doc.Close(node, "")
	node.Remove()
}

// followSendAgain takes the question away with the page it is of, and hears the reader press
// something in a page whose form they would not have sent again.
func (s *Screen) followSendAgain() {
	session := s.session()
	shown := session.pages[shownBy(s.browser.Tab().Current())]
	if s.resending.node != nil {
		switch q := &s.resending; {
		case q.page != shown:
			s.unaskSendAgain()
		case !time.Now().Before(q.then):
			q.yes.RemoveAttr("disabled")
		}
		return
	}

	if session.declined != nil && (session.declined != shown || s.pressedInPage()) {
		session.declined = nil
	}
}

// pressedInPage reports whether the reader just pressed the pointer or a key in the shown page.
func (s *Screen) pressedInPage() bool {
	in := s.win.Input()
	if in.Pressed(input.MouseLeft) {
		_, on := s.onPage()
		return on
	}
	typed := len(in.Text()) > 0 || in.Pressed(input.KeyEnter) || in.Pressed(input.KeySpace)

	return typed && s.host != nil && s.doc.Focused(s.host)
}
