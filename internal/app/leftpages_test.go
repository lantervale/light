package app //nolint:testpackage // what a tab holds shows nowhere else

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/config"
)

// heavy is how many lines a page has of which two are kept once left, and not three.
const heavy = (256 << 20) / web.ElementWeight * 2 / 5

func heavySite(t *testing.T) (*httptest.Server, *asked) {
	t.Helper()
	page := typed("text/html", `<style>p { height: 20px; margin: 0 }</style>`+lines(heavy))

	fields := `<style>body { margin: 0 } input, iframe { display: block; height: 24px }</style>
		<form method="post" action="/a"><input id="field"><input type="checkbox" id="box">
		<input type="submit" id="send"></form>`

	return answers(t, map[string]answer{
		"/form":    typed("text/html", fields+lines(heavy)),
		"/a":       page,
		"/b":       page,
		"/c":       page,
		"/d":       page,
		"/short":   typed("text/html", lines(3)),
		"/framing": typed("text/html", `<iframe id="inner" src="/a"></iframe>`),
	})
}

func (s *shown) goesBack() {
	s.t.Helper()
	s.click("back")
	s.until("the page before shows", func() bool { return s.session().pending == nil && s.shownPage() != nil })
}

func TestAPageLeftLongAgoIsFetchedAgain(t *testing.T) {
	srv, seen := heavySite(t)
	s := show(t)
	s.visit(srv.URL + "/a")
	s.scroll(500)
	for _, path := range []string{"/b", "/c", "/d"} {
		s.visit(srv.URL + path)
	}

	assert.Nil(t, s.session().pages[srv.URL+"/a"], "the oldest of three is let go of")

	s.goesBack()
	s.goesBack()
	assert.Equal(t, 1, seen.count("/c"))
	assert.Equal(t, 1, seen.count("/b"), "the last two are at hand")

	s.goesBack()
	assert.Equal(t, 2, seen.count("/a"))
	assert.InDelta(t, 500, s.scrolled(), 0, "it stands where it was left")
}

func TestShortPagesAreAllKept(t *testing.T) {
	srv, seen := heavySite(t)
	s := show(t)
	s.visit(srv.URL + "/short")
	for _, path := range []string{"/a", "/b"} {
		s.visit(srv.URL + path)
	}

	s.goesBack()
	s.goesBack()

	assert.Equal(t, 1, seen.count("/short"))
}

func TestThePagesLeftInAllTabsAreBoundedTogether(t *testing.T) {
	srv, _ := heavySite(t)
	s := show(t)
	s.visit(srv.URL + "/a")
	s.visit(srv.URL + "/b")
	first := s.session()

	s.click("new-tab")
	for _, path := range []string{"/a", "/c", "/d"} {
		s.visit(srv.URL + path)
	}

	assert.Nil(t, first.pages[srv.URL+"/a"], "the first left, in another tab")
	assert.NotNil(t, first.pages[srv.URL+"/b"], "a tab keeps the page it shows")
	assert.NotNil(t, s.session().pages[srv.URL+"/c"])
}

func TestAPageWeighsWhatItsFramesHold(t *testing.T) {
	srv, _ := heavySite(t)
	s := show(t)
	s.visit(srv.URL + "/framing")
	framing := s.shownPage()
	s.until("the frame shows", func() bool {
		frames := s.session().frames[framing].frameList()
		return len(frames) == 1 && frames[0].page != nil && frames[0].page.Doc.ByID("last") != nil
	})

	for _, path := range []string{"/b", "/c", "/d"} {
		s.visit(srv.URL + path)
	}

	assert.Nil(t, s.session().pages[srv.URL+"/framing"])
	assert.NotContains(t, s.session().frames, framing)
}

// leaves goes on to three pages of which the bound keeps two.
func (s *shown) leaves(site string) {
	s.t.Helper()
	for _, path := range []string{"/b", "/c", "/d"} {
		s.visit(site + path)
	}
}

func (s *shown) comesBack() {
	s.t.Helper()
	for range 3 {
		s.goesBack()
	}
}

func TestAPageTheReaderFilledInIsNotLetGoOf(t *testing.T) {
	srv, seen := heavySite(t)
	for name, fill := range map[string]func(s *shown){
		"typed": func(s *shown) {
			s.clickAt(s.inPage("field"))
			s.types("cats")
		},
		"checked": func(s *shown) { s.clickAt(s.inPage("box")) },
	} {
		t.Run(name, func(t *testing.T) {
			s := show(t)
			s.visit(srv.URL + "/form")
			fill(s)
			doc, before := s.shownPage().Doc, seen.count("/form")
			value, checked := doc.Value(doc.ByID("field")), doc.Checked(doc.ByID("box"))
			assert.True(t, checked || value == "cats")

			s.leaves(srv.URL)
			s.comesBack()

			doc = s.shownPage().Doc
			assert.Equal(t, before, seen.count("/form"))
			assert.Equal(t, value, doc.Value(doc.ByID("field")))
			assert.Equal(t, checked, doc.Checked(doc.ByID("box")))
		})
	}
}

func TestAFormThatNobodyFilledInIsLetGoOf(t *testing.T) {
	srv, seen := heavySite(t)
	s := show(t)
	s.visit(srv.URL + "/form")

	s.leaves(srv.URL)
	s.comesBack()

	assert.Equal(t, 2, seen.count("/form"))
}

func TestAPageThatAnsweredAFormIsNeitherLetGoOfNorAskedForAgain(t *testing.T) {
	srv, seen := heavySite(t)
	s := show(t)
	s.visit(srv.URL + "/form")
	s.clickAt(s.inPage("send"))
	s.until("the form was answered", func() bool { return s.browser.Tab().Current() == srv.URL+"/a" })

	s.leaves(srv.URL)
	s.comesBack()

	s.at(srv.URL + "/a")
	assert.Equal(t, 1, seen.count("/a"))
}

func TestHowMuchThePagesLeftMayHoldIsTuned(t *testing.T) {
	srv, seen := heavySite(t)
	s := show(t)
	s.visit(srv.URL + "/short")
	s.visit(srv.URL + "/a")
	s.visit(srv.URL + "/b")
	assert.NotNil(t, s.session().pages[srv.URL+"/a"])

	s.configure(func(c *config.Config) { c.LeftPages = 64 })
	assert.Nil(t, s.session().pages[srv.URL+"/a"], "at once")

	s.configure(func(c *config.Config) { c.LeftPages = 0 })
	s.goesBack()
	s.goesBack()
	assert.Equal(t, 2, seen.count("/short"), "none is kept")
}
