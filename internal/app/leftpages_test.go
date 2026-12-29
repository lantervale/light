package app //nolint:testpackage // what a tab holds shows nowhere else

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/web"
)

// heavy is how many lines a page has of which two are kept once left, and not three.
const heavy = int(leftPagesLimit / web.ElementWeight * 2 / 5)

func heavySite(t *testing.T) (*httptest.Server, *asked) {
	t.Helper()
	page := typed("text/html", `<style>p { height: 20px; margin: 0 }</style>`+lines(heavy))

	return answers(t, map[string]answer{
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
