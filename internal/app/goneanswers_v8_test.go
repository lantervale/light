//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // light's own page is driven through its elements

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// goneAt is a shop whose answer to a form light no longer has: a page is let go of so only where its
// scripts ran.
func goneAt(t *testing.T) *ordering {
	t.Helper()
	s := orderingAt(t, "no-store", asScripted)
	s.visit(shop + "/other")

	return s
}

func (s *ordering) slow(wait time.Duration) { s.takes.Store(int64(wait)) }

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
