package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/tools/internal/driver"
	"github.com/lantervale/light/tools/internal/layout"
)

// github is the layout of a repository's page, as it should be.
func github() layout.Layout {
	return layout.Layout{Elements: 6176, Shown: 3000, Positioned: 62, Icon: 32, Height: 23_060}
}

// lightWith is a session on a driver whose page is of so many elements, an absolute one in ten, and is
// walked 1,000 at a time. grows has it a hundred more at each look, until it has them all.
func lightWith(t *testing.T, elements, grows int) *driver.Session {
	t.Helper()
	shown := elements - grows
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Script string `json:"script"`
			Args   []int  `json:"args"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)

		var value any
		switch {
		case strings.Contains(body.Script, "readyState"):
			value = "complete"
		case strings.Contains(body.Script, "scrollHeight"):
			value = 5000
			shown = min(shown+100, elements)
		case len(body.Args) == 1:
			from := body.Args[0]
			until := min(from+1000, shown)
			next := until
			if until == shown {
				next = 0
			}
			value = map[string]int{
				"elements":   shown,
				"shown":      until - from,
				"positioned": (until - from) / 10,
				"icon":       from / 100,
				"next":       next,
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"value": value})
	}))
	t.Cleanup(server.Close)

	return driver.At(server.URL, "s1", server.Client())
}

func TestALongPageIsWalkedInParts(t *testing.T) {
	got, err := layout.Of(t.Context(), lightWith(t, 3500, 0))

	require.NoError(t, err)
	assert.Equal(t, layout.Layout{Elements: 3500, Shown: 3500, Positioned: 350, Icon: 30, Height: 5000}, got)
}

func TestAPageIsMeasuredOnceItStaysAsItIs(t *testing.T) {
	got, err := shownBy(t.Context(), lightWith(t, 1500, 300), "https://a.test/", 0)

	require.NoError(t, err)
	assert.Equal(t, 1500, got.Elements)
}

func TestAPageWithoutElementsWasNotReached(t *testing.T) {
	_, err := shownBy(t.Context(), lightWith(t, 0, 0), "https://a.test/", 0)

	assert.Error(t, err)
}

func TestWhatALivePageChangesIsNoDifference(t *testing.T) {
	later := github()
	later.Elements += 40
	later.Shown += 45
	later.Positioned += 3
	later.Height += 380

	assert.Empty(t, row{before: github(), after: later}.differences())
}

func TestASmallPageThatLosesAPartDiffers(t *testing.T) {
	small := layout.Layout{Elements: 197, Shown: 175, Positioned: 2, Height: 3490}
	less := small
	less.Shown -= 20

	assert.Equal(t, []string{"shown"}, row{before: small, after: less}.differences())
}

func TestAPageThatOnlyTheNewLightFailsToShowDiffers(t *testing.T) {
	r := opening(t.Context(), lightWith(t, 1500, 0), lightWith(t, 0, 0), "https://a.test/", 0)
	same := row{address: "https://b.test/", before: github(), after: github()}

	require.NoError(t, r.unreached)
	assert.Contains(t, r.verdict(), "**differs: not shown: https://a.test/ has no elements**")
	assert.Contains(t, table([]row{r}), "| 1500 → – | 5000 → – |")
	assert.EqualError(t, failure([]row{r, same}), "1 of 2 pages differ")
}

func TestAPageThatNeitherLightShowsWasNotReached(t *testing.T) {
	r := opening(t.Context(), lightWith(t, 0, 0), lightWith(t, 0, 0), "https://a.test/", 0)

	assert.Contains(t, r.verdict(), "not reached")
	assert.Empty(t, r.differences())
}

// TestAPageLaidOverItselfDiffers has the numbers of github.com while an empty :is() matched all of it.
func TestAPageLaidOverItselfDiffers(t *testing.T) {
	broken := layout.Layout{Elements: 6191, Shown: 6100, Positioned: 6159, Icon: 1024, Height: 1785}

	names := row{before: github(), after: broken}.differences()

	assert.Equal(t, []string{"height", "shown", "positioned", "widest icon"}, names)
}

func TestTheTableNamesWhatDiffersAndWhatWasNotReached(t *testing.T) {
	wide := github()
	wide.Icon = 900
	rows := []row{
		{address: "https://a.test/", before: github(), after: github()},
		{address: "https://b.test/", before: github(), after: wide},
		{address: "https://c.test/", unreached: errors.New("no\nanswer")},
	}

	lines := strings.Split(strings.TrimSpace(table(rows)), "\n")

	assert.Equal(t, "| https://a.test/ | 6176 | 23060 | 3000 | 62 | 32 | the same |", lines[2])
	assert.Equal(t, "| https://b.test/ | 6176 | 23060 | 3000 | 62 | 32 → 900 | **differs: widest icon** |", lines[3])
	assert.Equal(t, "| https://c.test/ | – | – | – | – | – | not reached: no answer |", lines[4])
	assert.EqualError(t, failure(rows), "1 of 2 pages differ")
	assert.NoError(t, failure(rows[:1]))
	assert.EqualError(t, failure(rows[2:]), "no page was reached")
}
