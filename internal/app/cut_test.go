package app //nolint:testpackage // the bar is checked with the screen that shows it

import (
	"runtime"
	"strings"
	"testing"
	"weak"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/pkg/config"
)

// lines is a page of n paragraphs, the last one named.
func lines(n int) string {
	return "<title>Lines</title>" + strings.Repeat("<p>line", n-1) + `<p id="last">the end`
}

// shortest is the least that a page may be read up to.
const shortest = config.MinPageElements

// longPages is a screen that reads the shortest of long pages, and where the pages of a few lengths are.
func longPages(t *testing.T) (*shown, string) {
	t.Helper()
	srv, _ := answers(t, map[string]answer{
		"/long":     typed("text/html", lines(shortest)),
		"/cut":      typed("text/html", lines(shortest+1)),
		"/scripted": typed("text/html", "<script>made = 1</script>"+lines(shortest+1)),
		"/short":    typed("text/html", lines(2)),
	})
	s := showWith(t, Options{Downloads: t.TempDir(), ScriptBudget: waitAtMost})
	s.configure(func(c *config.Config) { c.PageElements = shortest })

	return s, srv.URL
}

func TestALongPageIsShownToItsEnd(t *testing.T) {
	s, at := longPages(t)

	s.visit(at + "/long")
	s.frame()

	last := s.shownPage().Doc.ByID("last")
	require.NotNil(t, last)
	assert.Equal(t, "the end", last.Text())
	assert.Positive(t, s.shownPage().Doc.BorderBox(last).H)
	assert.Nil(t, s.doc.ByID("cut"))
}

func TestAPageThatIsCutSaysSo(t *testing.T) {
	s, at := longPages(t)
	s.visit(at + "/cut")
	s.frame()

	require.NotNil(t, s.doc.ByID("cut"))
	assert.Nil(t, s.shownPage().Doc.ByID("last"))
	assert.Contains(t, s.doc.ByID("cut-says").Text(), "first 10,000 elements")
	s.clean()

	s.visit(at + "/short")
	s.frame()
	assert.Nil(t, s.doc.ByID("cut"), "the next page is whole")
}

// TestAPageThatWasCutIsHeldByNothingOnceItsTabIsClosed closes it while the bar says so.
func TestAPageThatWasCutIsHeldByNothingOnceItsTabIsClosed(t *testing.T) {
	s, at := longPages(t)
	s.visit(at + "/cut")
	s.frame()
	require.NotNil(t, s.doc.ByID("cut"))
	page := weak.Make(s.shownPage().Doc)

	s.click("new-tab")
	s.closeTab(0)
	for range 5 {
		s.frame()
	}
	runtime.GC()
	runtime.GC()

	assert.True(t, page.Value() == nil, "the page is still held")
	runtime.KeepAlive(s)
}

func TestAPageWhoseTextIsTooLongNamesHowMuchIsRead(t *testing.T) {
	paragraph := "<p>" + strings.Repeat("words ", 200)
	srv, _ := answers(t, map[string]answer{"/text": typed("text/html", strings.Repeat(paragraph, 1200))})
	s := showWith(t, Options{Downloads: t.TempDir(), ScriptBudget: waitAtMost})
	s.configure(func(c *config.Config) { c.PageText = 1 })

	s.visit(srv.URL + "/text")
	s.frame()

	require.NotNil(t, s.doc.ByID("cut"))
	assert.Equal(t, "This page is very long. light shows its first 1 MB of text, and not its end.",
		s.doc.ByID("cut-says").Text())

	s.configure(func(c *config.Config) { c.PageText = 2 })
	s.visit(srv.URL + "/text?again")
	s.frame()

	assert.Nil(t, s.doc.ByID("cut"), "all its text is read now")
}

func TestAPageOfXMLWhoseTextIsTooLongShowsItsBeginning(t *testing.T) {
	page := `<html xmlns="http://www.w3.org/1999/xhtml"><body><p id="first">first</p>` +
		strings.Repeat("<p>some words</p>", 1<<17) + `</body></html>`
	srv, _ := answers(t, map[string]answer{"/page": typed("application/xhtml+xml", page)})
	s := showWith(t, Options{Downloads: t.TempDir(), ScriptBudget: waitAtMost})
	s.configure(func(c *config.Config) { c.PageText = 1 })

	s.visit(srv.URL + "/page")
	s.frame()

	first := s.shownPage().Doc.ByID("first")
	require.NotNil(t, first)
	assert.Positive(t, s.shownPage().Doc.BorderBox(first).H)
	require.NotNil(t, s.doc.ByID("cut"))
	assert.Contains(t, s.doc.ByID("cut-says").Text(), "first 1 MB of text")
}

func TestTheBarOfACutPageIsClosedOnce(t *testing.T) {
	s, at := longPages(t)
	s.configure(func(c *config.Config) { c.Appearance = config.AppearanceDark })
	s.visit(at + "/cut")
	s.frame()
	require.NotNil(t, s.doc.ByID("cut"))
	assert.True(t, s.doc.ByID("cut").HasClass("dark"))

	s.click("cut-close")
	s.frame()
	assert.Nil(t, s.doc.ByID("cut"))

	s.visit(at + "/cut?other")
	s.frame()
	require.NotNil(t, s.doc.ByID("cut"), "another page says it again")
	s.click("cut-close")
	s.click("back")
	s.frame()

	assert.Nil(t, s.doc.ByID("cut"), "the first one stays closed")
}

func TestANumberIsWrittenWithItsThousandsApart(t *testing.T) {
	for n, want := range map[int]string{999: "999", 10_000: "10,000", 200_000: "200,000", 1_000_000: "1,000,000"} {
		assert.Equal(t, want, thousands(n))
	}
}
