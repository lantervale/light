package app //nolint:testpackage // light's own question and page are driven through its elements

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/input"
)

// sends is how many times the shop was sent the form.
func (s *ordering) sends() int { return strings.Count(s.lines(), "POST /done") }

// saysSend presses "Send again", once it takes a press.
func (s *shown) saysSend() {
	s.t.Helper()
	s.until("the question takes a yes", func() bool { return !s.disabled("resend-send") })
	s.click("resend-send")
}

func (s *ordering) asks() bool { return s.doc.ByID("resend") != nil }

// waits runs frames in which whatever is on its way would come.
func (s *ordering) waits() {
	for range 20 {
		s.frame()
	}
}

func goneAt(t *testing.T) *ordering {
	t.Helper()
	s := orderingAt(t, "no-store", asScripted)
	s.visit(shop + "/other")

	return s
}

func TestBackToAnAnswerThatIsGoneSaysSoAndSendsNothing(t *testing.T) {
	s := goneAt(t)

	s.click("back")
	s.waits()

	s.at(shop + "/done")
	text := s.node("page").Text()
	assert.Contains(t, text, "This page came from a form")
	assert.Contains(t, text, "you sent to shop.site.test. light no longer has it, and has not sent the form again")
	assert.Equal(t, "GET /order, POST /done, GET /other", s.lines())
	s.clean()

	s.click("send-again")
	s.until("the form is answered again", func() bool { return s.title(shop+"/done") == "POST what=tea" })
	assert.False(t, s.asks(), "the page said it already")
	assert.Equal(t, 2, s.sends())
	s.at(shop + "/done")

	s.moves("forward")
	s.at(shop + "/other")
}

func TestAnAnswerWhoseFormIsGoneTooHasNoButton(t *testing.T) {
	s := goneAt(t)
	for _, kept := range s.session().answers {
		kept.lighten()
	}

	s.click("back")
	s.waits()

	assert.Contains(t, s.node("page").Text(), "This page came from a form")
	assert.Nil(t, s.doc.ByID("send-again"))

	s.click("reload")
	s.waits()
	assert.False(t, s.asks())
	assert.Equal(t, "GET /order, POST /done, GET /other", s.lines())
}

func TestReloadOfAnAnswerAsksBeforeTheFormIsSent(t *testing.T) {
	for name, answer := range map[string]func(s *ordering){
		"Cancel":                         func(s *ordering) { s.click("resend-cancel") },
		"Escape":                         func(s *ordering) { s.press(input.KeyEscape) },
		"Enter, as Cancel has the focus": func(s *ordering) { s.press(input.KeyEnter) },
	} {
		t.Run(name, func(t *testing.T) {
			s := orderingAt(t, "", `<input id="note" style="position: absolute; top: 100px; left: 0; height: 24px">`+asScripted)
			s.clickAt(s.inPage("note"))
			s.types("cats")
			page := s.shownPage()

			s.click("reload")
			require.True(t, s.asks())
			s.waits()
			assert.Equal(t, 1, s.sends(), "nothing is sent while it asks")
			assert.Contains(t, s.node("resend").Text(), "light has to send the form to shop.site.test again")
			s.clean()

			answer(s)
			s.waits()

			assert.False(t, s.asks())
			assert.Equal(t, 1, s.sends())
			assert.Same(t, page, s.shownPage(), "the page is the one there was")
			assert.Equal(t, "cats", page.Doc.Value(page.Doc.ByID("note")))
		})
	}
}

func TestReloadSendsTheFormOnceTheReaderSaysSo(t *testing.T) {
	s := orderingAt(t, "", asScripted)
	page := s.shownPage()

	s.click("reload")
	s.saysSend()
	s.until("the form is answered again", func() bool { return s.shownPage() != nil && s.shownPage() != page })

	assert.Equal(t, 2, s.sends())
	assert.Equal(t, "POST what=tea", s.shownPage().Title)
	assert.False(t, s.asks())
}

func TestAnotherPageReloadsWithoutAQuestion(t *testing.T) {
	s := orderingAt(t, "", asScripted)
	s.visit(shop + "/other")

	s.click("reload")
	s.until("it is asked for again", func() bool { return strings.Count(s.lines(), "GET /other") == 2 })

	assert.False(t, s.asks())
}

func TestTheQuestionGoesWithItsPage(t *testing.T) {
	s := orderingAt(t, "", asScripted)
	s.click("reload")
	require.True(t, s.asks())

	s.OpenInNewTab(shop + "/other")
	s.waits()

	assert.False(t, s.asks())
	assert.Equal(t, 1, s.sends())
}

func TestTheQuestionTakesNoYesAsItComes(t *testing.T) {
	s := orderingAt(t, "", asScripted)

	s.click("reload")
	s.click("resend-send")
	s.waits()

	assert.True(t, s.asks(), "a press meant for the page is no yes")
	assert.Equal(t, 1, s.sends())

	s.saysSend()
	s.until("the form is sent", func() bool { return s.sends() == 2 })
}

// TestAFormIsSentOnceHoweverOftenItsButtonIsPressed presses it twice while the site takes its time.
func TestAFormIsSentOnceHoweverOftenItsButtonIsPressed(t *testing.T) {
	s := goneAt(t)
	s.click("back")
	s.waits()

	s.slow(300 * time.Millisecond)
	s.click("send-again")
	require.NotNil(t, s.doc.ByID("send-again"), "the page waits for the answer")
	s.click("send-again")
	assert.Empty(t, s.session().posts)
	s.until("the form is answered again", func() bool { return s.title(shop+"/done") == "POST what=tea" })

	s.visit(shop + "/other")
	s.visit(shop + "/done")

	assert.Equal(t, "GET", s.shownPage().Title)
	assert.Equal(t, 2, s.sends())
}

func TestALinkToTheAddressOfAGoneAnswerAsksForThePage(t *testing.T) {
	s := goneAt(t)
	s.click("back")
	s.waits()
	s.moves("back")
	s.at(shop + "/order")

	s.visit(shop + "/done")

	assert.Equal(t, "GET", s.shownPage().Title)
	assert.Equal(t, 1, s.sends())
}
