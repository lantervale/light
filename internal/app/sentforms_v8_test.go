//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // a page's own script moves its history

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTheStepsOfAnAnswersPageAreOfThatAnswer has the page that answered a form take a step by itself,
// or give its own another address. Chrome 158 shows the answer on Back after each, and asks for nothing.
func TestTheStepsOfAnAnswersPageAreOfThatAnswer(t *testing.T) {
	for _, c := range []struct{ name, script, at string }{
		{"a frame goes elsewhere", `f.contentWindow.location.href = "/framed"`, "/done"},
		{"a frame names its step", `f.contentWindow.history.pushState(1, "", "/named")`, "/done"},
		{"a state is pushed", `history.pushState(1, "", "/done?state")`, "/done?state"},
		{"a state is replaced", `history.replaceState(1, "", "/done?state")`, "/done?state"},
		{"a state with no address", `history.replaceState(1, "")`, "/done"},
		{"a place", `location.hash = "rest"`, "/done#rest"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := orderingAt(t, "", `<iframe id="f" src="/inside"></iframe><script>made = 1</script>`)
			s.until("its frame is loaded", func() bool { return s.within("", `document.readyState`) == "complete" })
			steps := s.browser.Tab().Len()

			s.does("", c.script)
			for range 20 {
				s.frame()
			}
			require.LessOrEqual(t, s.browser.Tab().Len(), steps+1)
			s.at(shop + c.at)
			s.visit(shop + "/other")
			s.moves("back")

			s.at(shop + c.at)
			assert.Equal(t, "POST what=tea", s.shownPage().Title)
			assert.Equal(t, 1, strings.Count(s.lines(), "/done"))
			assert.Empty(t, s.session().answered)
		})
	}
}

// TestAnAnswerThatManyStepsShareWeighsOnce has the answer's page push states, each a step of it.
func TestAnAnswerThatManyStepsShareWeighsOnce(t *testing.T) {
	s := orderingAt(t, "", asScripted)
	s.waits()
	alone := s.answersWeight()

	s.does("", `for (let i = 0; i < 40; i++) location.hash = "a" + i`)
	s.waits()

	assert.Len(t, s.session().answers, 41)
	assert.Equal(t, alone, s.answersWeight())

	for _, kept := range s.session().answers {
		kept.weight = s.leftPagesLimit() + 1
	}
	s.OpenInNewTab(shop + "/other")
	kept := s.sessionOf(s.browser.Tabs[0]).answers[5]
	assert.NotNil(t, kept.answer, "the page its tab shows is made of it")
}
