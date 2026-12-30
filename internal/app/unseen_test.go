package app //nolint:testpackage // what a tab holds shows nowhere else

import (
	"testing"
	"time"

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

// sleeper is a window whose clock a test sets: at rest it draws no frame until it is asked for one.
type sleeper struct {
	*shown

	now time.Time
}

// sleeps has the window at rest for so long, and draws the frame that ends it.
func (s *sleeper) sleeps(rest time.Duration) {
	s.t.Helper()
	s.now = s.now.Add(rest)
	s.world.Tick(float32(rest.Seconds()))
	s.frame()
}

// looksAt shows the tab at index.
func (s *sleeper) looksAt(index int) {
	s.t.Helper()
	s.browser.Select(index)
	s.show()
	s.frame()
}

// twoTabs has two pages in a tab each, the second shown, and tabs let go after a minute.
func twoTabs(t *testing.T) (*sleeper, *ui.Document) {
	t.Helper()
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", lines(20))})
	s := &sleeper{now: time.Date(2026, time.December, 30, 12, 0, 0, 0, time.UTC)}
	s.shown = showWith(t, Options{Downloads: t.TempDir(), Now: func() time.Time { return s.now }})
	s.configure(func(c *config.Config) { c.UnseenTab = 60 })
	first := s.visit(srv.URL + "/")
	s.frame()
	require.Positive(t, lettersOf(first))

	s.OpenInNewTab(srv.URL + "/?second")
	s.until("the second page shows", func() bool { return s.shownPage() != nil && s.shownPage().Doc != first })
	s.frame()

	return s, first
}

func TestATabNotShownForLongLetsGoOfWhatItDrew(t *testing.T) {
	s, first := twoTabs(t)

	s.sleeps(55 * time.Second)
	assert.Positive(t, lettersOf(first), "its time is not up")

	s.sleeps(5 * time.Second)
	assert.Zero(t, lettersOf(first))
	assert.Positive(t, lettersOf(s.shownPage().Doc), "the tab that is shown keeps its own")

	s.looksAt(0)
	assert.Positive(t, lettersOf(first), "it draws them again")
}

func TestATabLookedAtAgainInTimeLosesNothing(t *testing.T) {
	s, first := twoTabs(t)

	for range 4 {
		s.sleeps(45 * time.Second)
		s.looksAt(0)
		assert.Positive(t, lettersOf(first))
		s.looksAt(1)
	}
}

func TestATabReadInAWindowAtRestIsUnseenOnlyFromWhenItIsLeft(t *testing.T) {
	s, first := twoTabs(t)
	s.looksAt(0)

	s.now = s.now.Add(10 * time.Minute)
	s.looksAt(1)
	assert.Positive(t, lettersOf(first), "it was read until now")

	s.sleeps(55 * time.Second)
	assert.Positive(t, lettersOf(first))

	s.sleeps(5 * time.Second)
	assert.Zero(t, lettersOf(first))
}
