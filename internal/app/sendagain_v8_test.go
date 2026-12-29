//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // light's own question is driven through its elements

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAPageThatReloadsOverAndOverAsksOnce has the page that answered a form reload at each turn.
func TestAPageThatReloadsOverAndOverAsksOnce(t *testing.T) {
	s := orderingAt(t, "", `<script>setInterval(() => location.reload(), 5)</script>`)
	s.until("it asks", s.asks)
	s.waits()
	assert.Equal(t, 1, s.sends())

	s.click("resend-cancel")
	for range 5 {
		s.waits()
		require.False(t, s.asks(), "the reader said no")
	}

	s.clickAt(s.inPage("more"))
	s.until("they pressed something in the page, and it asks again", s.asks)
	assert.Equal(t, 1, s.sends())
}

// TestAStateAScriptNamedReloadsWithAGet: Chrome 158 asks nothing there, and sends no form.
func TestAStateAScriptNamedReloadsWithAGet(t *testing.T) {
	for name, c := range map[string]struct {
		script string
		asks   bool
	}{
		"a state":            {`history.replaceState(1, "", "/done?state")`, false},
		"with no address":    {`history.replaceState(1, "")`, false},
		"one pushed":         {`history.pushState(1, "", "/done?state")`, false},
		"a place is no name": {`location.hash = "rest"`, true},
	} {
		t.Run(name, func(t *testing.T) {
			s := orderingAt(t, "", asScripted)
			s.waits()
			s.does("", c.script)
			s.waits()

			s.click("reload")
			s.waits()

			assert.Equal(t, c.asks, s.asks())
			if !c.asks {
				s.until("it is asked for", func() bool { return s.shownPage() != nil && s.shownPage().Title == "GET" })
			}
			assert.Equal(t, 1, s.sends())
		})
	}
}

func TestADriverThatReloadsAnAnswerSendsItsForm(t *testing.T) {
	s := orderingAt(t, "", asScripted)
	assert.True(t, s.session().ofForm(s.browser.Tab()))

	s.sendAgain()
	s.until("it is sent", func() bool { return s.sends() == 2 })

	assert.False(t, s.asks())
}
