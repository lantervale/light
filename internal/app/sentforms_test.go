package app //nolint:testpackage // what a tab holds shows nowhere else

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// ordering is a shop: a page with a form at /order, sent to /done, which says how it was asked for.
// The query of /done is what its answer has for a Cache-Control, and ran a script it holds.
type ordering struct {
	*shown
	asked *asked
	// takes is how long the shop takes to answer, in nanoseconds.
	takes *atomic.Int64
}

func (s *ordering) slow(wait time.Duration) { s.takes.Store(int64(wait)) }

func orderingAt(t *testing.T, cache, script string) *ordering {
	t.Helper()
	seen, takes := &asked{}, &atomic.Int64{}
	n := names(t, func(w http.ResponseWriter, r *http.Request) {
		sent, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/favicon.ico" {
			seen.Lock()
			seen.paths = append(seen.paths, r.Method+" "+r.URL.Path)
			seen.Unlock()
		}
		time.Sleep(time.Duration(takes.Load()))
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/order":
			_, _ = io.WriteString(w, `<title>Order</title>
				<style>body { margin: 0 } input { display: block; height: 24px }</style>
				<form method="post" action="/done"><input id="what" name="what" value="tea"><input type="submit" id="send"></form>`)
		case "/done":
			w.Header().Set("Cache-Control", cache)
			_, _ = fmt.Fprintf(w, `<title>%s %s</title><a id="more" href="#rest">more</a><p style="height: 3000px"></p>
				<p id="rest">rest</p>%s`, r.Method, sent, script)
		default:
			_, _ = io.WriteString(w, `<title>Elsewhere</title>`+script)
		}
	})
	options := Options{Downloads: t.TempDir(), Transport: n.transport, ScriptBudget: waitAtMost}
	s := &ordering{shown: showWith(t, options), asked: seen, takes: takes}
	s.visit(shop + "/order")
	s.clickAt(s.inPage("send"))
	s.until("the form is answered", func() bool { return s.title(shop+"/done") == "POST what=tea" })

	return s
}

const shop = "http://shop.site.test"

func (s *ordering) lines() string {
	s.asked.Lock()
	defer s.asked.Unlock()

	return strings.Join(s.asked.paths, ", ")
}

// moves goes back or forward, until the page there shows.
func (s *ordering) moves(way string) {
	s.t.Helper()
	s.click(way)
	s.until("the page shows", func() bool { return s.session().pending == nil && s.shownPage() != nil })
}

const asScripted = `<script>made = 1</script>`

func TestBackToTheAnswerOfAFormShowsItAndSendsNothing(t *testing.T) {
	for name, script := range map[string]string{"without scripts": "", "with scripts": asScripted} {
		t.Run(name, func(t *testing.T) {
			s := orderingAt(t, "no-cache", script)
			s.scroll(700)
			s.visit(shop + "/other")

			s.moves("back")

			s.at(shop + "/done")
			assert.Equal(t, "POST what=tea", s.shownPage().Title)
			assert.InDelta(t, 700, s.scrolled(), 0)
			assert.Equal(t, "GET /order, POST /done, GET /other", s.lines())

			s.moves("back")
			s.moves("forward")
			assert.Equal(t, "POST what=tea", s.shownPage().Title, "and again, by Forward")
			assert.Equal(t, 1, strings.Count(s.lines(), "/done"))
		})
	}
}

func TestAPlaceInTheAnswerOfAFormIsOfThatAnswer(t *testing.T) {
	s := orderingAt(t, "", asScripted)
	s.clickAt(s.inPage("more"))
	s.at(shop + "/done#rest")
	s.visit(shop + "/other")

	s.moves("back")

	s.at(shop + "/done#rest")
	assert.Equal(t, "POST what=tea", s.shownPage().Title)
	assert.Equal(t, 1, strings.Count(s.lines(), "/done"))
}

func TestALinkToTheAddressOfAFormsAnswerAsksForThePage(t *testing.T) {
	for name, script := range map[string]string{"without scripts": "", "with scripts": asScripted} {
		t.Run(name, func(t *testing.T) {
			s := orderingAt(t, "", script)
			s.visit(shop + "/other")

			s.visit(shop + "/done")
			assert.Equal(t, "GET", s.shownPage().Title)

			s.moves("back")
			s.moves("back")
			assert.Equal(t, "POST what=tea", s.shownPage().Title, "each step has its own")

			s.moves("forward")
			s.moves("forward")
			assert.Equal(t, "GET", s.shownPage().Title)
			assert.Equal(t, 1, strings.Count(s.lines(), "POST /done"))
		})
	}
}

func TestAnAnswerItsSiteWouldNotHaveStoredIsNotKept(t *testing.T) {
	s := orderingAt(t, "private, No-Store", asScripted)
	s.visit(shop + "/other")

	for step, kept := range s.session().answers {
		assert.Nil(t, kept.answer, step)
	}
}

func TestTheAnswersKeptWeighWithThePagesLeft(t *testing.T) {
	s := orderingAt(t, "", asScripted)
	first := s.session()
	assert.Len(t, first.answers, 1)
	s.visit(shop + "/other")
	for _, kept := range first.answers {
		kept.weight = s.leftPagesLimit() + 1
	}

	s.click("new-tab")

	for step, kept := range first.answers {
		assert.Nil(t, kept.answer, step)
	}
}

func TestTheAnswerShownIsKeptWhateverItWeighs(t *testing.T) {
	s := orderingAt(t, "", asScripted)
	for _, kept := range s.session().answers {
		kept.weight = s.leftPagesLimit() + 1
	}

	s.click("new-tab")

	s.click("tab-0")
	for step, kept := range s.session().answers {
		assert.NotNil(t, kept.answer, step)
	}
}

func TestAnAnswerIsForgottenWithItsStep(t *testing.T) {
	s := orderingAt(t, "", "")
	s.visit(shop + "/other")
	s.moves("back")
	s.moves("back")
	s.at(shop + "/order")

	s.visit(shop + "/other")

	assert.Empty(t, s.session().answers, "the step it was of is cut")
}
