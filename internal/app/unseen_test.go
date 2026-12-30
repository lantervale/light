package app //nolint:testpackage // what a tab holds shows nowhere else

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/config"
)

// lettersOf is how many sizes of fonts doc holds letters drawn in.
func lettersOf(doc *ui.Document) int {
	for _, stats := range doc.Caches().Stats() {
		if stats.Name == "glyph atlases" {
			return stats.Entries
		}
	}

	return 0
}

// passes runs frames for as long as seconds take by light's clock.
func (s *shown) passes(seconds float32) {
	s.t.Helper()
	for until := s.clock + seconds; s.clock < until; {
		s.frame()
	}
}

// twoTabs has two pages in a tab each, the second shown, and tabs let go after so many seconds.
func twoTabs(t *testing.T, seconds int) (*shown, *ui.Document) {
	t.Helper()
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", lines(20))})
	s := show(t)
	s.configure(func(c *config.Config) { c.UnseenTab = seconds })
	first := s.visit(srv.URL + "/")
	s.frame()
	require.Positive(t, lettersOf(first))

	s.OpenInNewTab(srv.URL + "/?second")
	s.until("the second page shows", func() bool { return s.shownPage() != nil && s.shownPage().Doc != first })

	return s, first
}

func TestATabNotShownForLongLetsGoOfWhatItDrew(t *testing.T) {
	s, first := twoTabs(t, 2)

	s.passes(1.5)
	assert.Positive(t, lettersOf(first), "its time is not up")

	s.passes(1)
	assert.Zero(t, lettersOf(first))
	assert.Positive(t, lettersOf(s.shownPage().Doc), "the tab that is shown keeps its own")

	s.browser.Select(0)
	s.show()
	s.passes(0.1)
	assert.Positive(t, lettersOf(first), "it draws them again")
}

func TestATabLookedAtAgainInTimeLosesNothing(t *testing.T) {
	s, first := twoTabs(t, 2)

	for range 4 {
		s.passes(1.5)
		s.browser.Select(0)
		s.show()
		s.passes(0.1)
		assert.Positive(t, lettersOf(first))
		s.browser.Select(1)
		s.show()
		s.passes(0.1)
	}
}
