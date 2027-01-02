package devtools_test

import (
	"strings"
	"testing"
	"time"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/devtools"
)

const (
	kilo = 1 << 10
	mega = 1 << 20
)

// someCaches are three caches: one that overflows, held by two pages, a shared one, and one that
// holds nothing.
func someCaches() devtools.Caches {
	shaped := devtools.Cache{
		Name: "shaped runs",
		Parts: []devtools.CachePart{
			{Page: "Atlas", Stats: caches.Stats{
				Entries: 8192, Bytes: 3 * mega, Limit: 8192, Hits: 30, Misses: 50, Drops: 49_152,
			}},
			{Page: "Notes", Of: 1, Stats: caches.Stats{
				Entries: 100, Bytes: 512 * kilo, Limit: 8192, Hits: 10, Misses: 10,
			}},
			{Page: "Notes", Of: 1, Stats: caches.Stats{Entries: 1, Bytes: 512 * kilo, Limit: 8192}},
		},
	}
	sheets := devtools.Cache{
		Name:   "parsed sheets",
		Shared: true,
		Parts: []devtools.CachePart{{Stats: caches.Stats{
			Entries: 4, Bytes: 1536 * kilo, Limit: 64 * mega, LimitBytes: true, Hits: 999, Misses: 1,
		}}},
	}
	fonts := devtools.Cache{
		Name:   "fonts",
		Shared: true,
		Parts:  []devtools.CachePart{{Stats: caches.Stats{Limit: 32 * mega, LimitBytes: true}}},
	}

	return devtools.Caches{
		List:  []devtools.Cache{fonts, sheets, shaped},
		Pages: 2,
	}
}

func showCaches(t *testing.T) *shown {
	t.Helper()
	s := show(t)
	s.caches = someCaches()
	s.state.Tab = devtools.CachesTab
	s.panel.Refresh()
	s.frame()

	return s
}

// cacheRow is what the line of a cache reads, a text a column.
func (s *shown) cacheRow(id string) string {
	s.t.Helper()
	var texts []string
	for _, cell := range s.node("dt-cache-" + id).Children() {
		texts = append(texts, cell.Text())
	}

	return strings.TrimSpace(strings.Join(texts, " | "))
}

// cacheOrder is the caches listed, from the top.
func (s *shown) cacheOrder() string {
	var ids []string
	for _, row := range s.node("dt-table-caches").Children()[1:] {
		ids = append(ids, strings.TrimPrefix(row.ID(), "dt-cache-"))
	}

	return strings.Join(ids, " ")
}

func (s *shown) expect(what, got, want string) {
	s.t.Helper()
	if got != want {
		s.t.Errorf("%s: %q, not %q", what, got, want)
	}
}

func TestTheCachesTabHasALineACacheWithWhatItsPagesHoldTogether(t *testing.T) {
	s := showCaches(t)

	s.expect("the order", s.cacheOrder(), "shaped sheets fonts")
	s.expect("a cache of each page", s.cacheRow("shaped"), "Shaped text | page | 4 MB | 8,192 | 40% | 49,152 |")
	s.expect("a shared one", s.cacheRow("sheets"), "Stylesheets | shared | 1.5 MB | 64 MB | 99% | 0 |")
	s.expect("an empty one", s.cacheRow("fonts"), "Fonts | shared | – | 32 MB | – | 0 |")
	s.expect("the foot", s.node("dt-foot").Text(), "1 overflowing·94% reused · 2 pages openStopped")
	s.clean()
}

func TestACacheThatOverflowsStandsOutAndOneThatHoldsNothingIsDimmed(t *testing.T) {
	s := showCaches(t)

	for id, want := range map[string][2]bool{
		"shaped": {true, false},
		"sheets": {false, false},
		"fonts":  {false, true},
	} {
		row := s.node("dt-cache-" + id)
		got := [2]bool{row.HasClass("dt-overflows"), row.HasClass("dt-unused")}
		if got != want {
			t.Errorf("%s overflows and is unused: %v, not %v", id, got, want)
		}
	}

	s.caches = devtools.Caches{Pages: 1}
	s.panel.Refresh()
	s.frame()
	if s.visible("dt-caches-over") {
		t.Error("the foot still says that a cache overflows")
	}
	s.clean()
}

func TestTheMeterOfACacheIsOfItsFullestPage(t *testing.T) {
	s := showCaches(t)

	cells := s.node("dt-cache-shaped").Children()
	meter := cells[3].Children()[1]
	full := s.doc.BorderBox(meter).W
	filled := s.doc.BorderBox(meter.Children()[0]).W
	if full == 0 || filled != full {
		t.Errorf("a page fills its cache, and the meter is %v of %v", filled, full)
	}
	s.clean()
}

func TestTheScopesAndTheFilterChooseTheCachesListed(t *testing.T) {
	s := showCaches(t)

	s.click("dt-caches-scope-page")
	s.expect("the pages' own", s.cacheOrder(), "shaped")
	s.expect("the bin", titleOf(s.node("dt-caches-empty")), "Empty these")

	s.click("dt-caches-scope-shared")
	s.expect("the shared ones", s.cacheOrder(), "sheets fonts")

	s.click("dt-caches-scope-all")
	s.expect("the bin", titleOf(s.node("dt-caches-empty")), "Empty all")

	s.click("dt-caches-filter")
	for _, letter := range "SHEET" {
		s.in.AddText(letter)
	}
	s.frame()
	s.frame()
	s.expect("those the filter keeps", s.cacheOrder(), "sheets")
	s.clean()
}

func TestTheBinsEmptyOneCacheOrThoseListed(t *testing.T) {
	s := showCaches(t)

	s.click("dt-cache-fonts-empty")
	s.expect("emptied by its line", strings.Join(s.emptied, ", "), "fonts true")

	s.emptied = nil
	s.click("dt-caches-scope-page")
	s.click("dt-caches-empty")
	s.expect("emptied by the bar", strings.Join(s.emptied, ", "), "shaped runs false")
	s.clean()
}

func TestAColumnOfFiguresPutsTheLargestFirst(t *testing.T) {
	s := showCaches(t)

	s.click("dt-column-caches-reused")
	s.expect("by what was reused", s.cacheOrder(), "sheets shaped fonts")
	s.click("dt-column-caches-reused")
	s.expect("the other way", s.cacheOrder(), "fonts shaped sheets")
	s.click("dt-column-caches-name")
	s.expect("by name", s.cacheOrder(), "fonts shaped sheets")
	s.clean()
}

func TestTheLimitsAreAClickAway(t *testing.T) {
	s := showCaches(t)

	s.click("dt-caches-limits")

	if s.limits != 1 {
		t.Errorf("the limits were asked for %d times", s.limits)
	}
	s.clean()
}

func TestTheTabReadsTheCachesAgainWhileItShowsAndTimesADrop(t *testing.T) {
	s := showCaches(t)
	row := s.node("dt-cache-sheets")
	s.caches.List[1].Parts[0].Drops = 3

	s.frames(40)

	s.expect("the line", s.cacheRow("sheets"), "Stylesheets | shared | 1.5 MB | 64 MB | 99% | 3 |")
	if s.node("dt-cache-sheets") != row {
		t.Error("the line was made again: a press on it would be lost")
	}
	if foot := s.node("dt-foot").Text(); !strings.Contains(foot, "last drop now, Stylesheets") {
		t.Errorf("the foot does not time the drop: %q", foot)
	}

	s.frames(60 * 3)
	if foot := s.node("dt-foot").Text(); !strings.Contains(foot, " s ago, Stylesheets") {
		t.Errorf("the foot does not age the drop: %q", foot)
	}
	for _, in := range s.framesIn {
		if in > 500*time.Millisecond {
			t.Fatalf("a frame is asked for in %v", in)
		}
	}
	s.clean()
}

func TestTheTabAsksForNoFrameWhileAnotherShows(t *testing.T) {
	s := showCaches(t)
	s.click("dt-tab-console")
	s.framesIn = nil

	s.frames(60)

	if len(s.framesIn) > 0 {
		t.Errorf("%d frames were asked for", len(s.framesIn))
	}
	if foot := s.node("dt-foot").Text(); !strings.HasPrefix(foot, "0 messages") {
		t.Errorf("the foot is not the console's: %q", foot)
	}
	s.clean()
}

// frames runs n frames, the panel's own work before each as light does it.
func (s *shown) frames(n int) {
	for range n {
		s.frame()
	}
}

// titleOf is what n says when the pointer rests on it.
func titleOf(n *ui.Node) string {
	title, _ := n.Attr("title")

	return title
}

func TestTheTabsShortenTheirNamesInANarrowWindow(t *testing.T) {
	s := show(t)
	css.SetStyle(s.panel.Node(), "width: 560px")
	s.frame()

	whole := s.doc.BorderBox(s.panel.Node())
	closes := s.doc.BorderBox(s.node("dt-close"))
	if closes.X+closes.W > whole.X+whole.W {
		t.Errorf("the button that closes the tools ends at %v, past their %v", closes.X+closes.W, whole.W)
	}
	if tab := s.doc.BorderBox(s.node("dt-tab-warnings")); tab.H != 29 {
		t.Errorf("a tab is %v high", tab.H)
	}
}

func TestTheLinesStayWhereTheyAreWhileTheButtonIsDown(t *testing.T) {
	s := showCaches(t)
	bin, _ := s.doc.BoxOf(s.node("dt-cache-sheets-empty"))
	s.in.SetMouse(bin.Center())
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, true)
	s.frame()

	s.caches.List[1].Parts[0].Bytes = 40 * mega
	s.frames(60)
	s.expect("the order under a press", s.cacheOrder(), "shaped sheets fonts")

	s.in.SetMouseButton(input.MouseLeft, false)
	s.frames(2)
	s.expect("emptied", strings.Join(s.emptied, ", "), "parsed sheets true")
	s.expect("the order after", s.cacheOrder(), "sheets shaped fonts")
	s.clean()
}

func TestACacheOfNoKnownNameHasALineInEachScope(t *testing.T) {
	s := showCaches(t)
	s.caches.List = []devtools.Cache{
		{Name: "new things", Parts: []devtools.CachePart{{Stats: caches.Stats{Bytes: 2 * kilo}}}},
		{Name: "new things", Shared: true, Parts: []devtools.CachePart{{Stats: caches.Stats{Bytes: kilo}}}},
	}
	s.panel.Refresh()
	s.frame()

	s.expect("the lines", s.cacheOrder(), "new-things new-things-shared")
	s.expect("the shared one", s.cacheRow("new-things-shared"), "New things | shared | 1 kB | – | – | 0 |")
	s.clean()
}

func TestWhatIsKeptOfShapesAndShadowsHasABin(t *testing.T) {
	for name, row := range map[string]string{
		"masks":   "Round borders and clips | shared | 1 kB | – | – | 0 |",
		"shadows": "Shadows | shared | 1 kB | – | – | 0 |",
	} {
		t.Run(name, func(t *testing.T) {
			s := showCaches(t)
			s.caches.List = []devtools.Cache{{
				Name:   name,
				Shared: true,
				Parts:  []devtools.CachePart{{Stats: caches.Stats{Entries: 1, Bytes: kilo}}},
			}}
			s.panel.Refresh()
			s.frame()

			s.expect("its line", s.cacheRow(name), row)
			s.click("dt-cache-" + name + "-empty")
			s.expect("emptied", strings.Join(s.emptied, ", "), name+" true")
			s.clean()
		})
	}
}

// TestACacheThatNothingLetsGoOfHasNoBin: what Empty does nothing for yet offers none.
func TestACacheThatNothingLetsGoOfHasNoBin(t *testing.T) {
	stays := map[string]struct {
		cache  string
		shared bool
		row    string
	}{
		"layout":      {"kept layout", false, "Kept layout | page | 1 kB | – | – | 0 |"},
		"images":      {"pictures", false, "Pictures | page | 1 kB | – | – | 0 |"},
		"read":        {"fonts read", false, "Fonts in use | page | 1 kB | – | – | 0 |"},
		"machine":     {"characters of the machine's fonts", true, "Installed fonts | shared | 1 kB | – | – | 0 |"},
		"gpu-letters": {"glyph atlases on the GPU", true, "Letters on the GPU | shared | 1 kB | – | – | 0 |"},
		"log":         {"network log", true, "Network log | shared | 1 kB | – | – | 0 |"},
		"gpu-images":  {"pictures on the GPU", true, "Pictures on the GPU | shared | 1 kB | – | – | 0 |"},
		"gpu-masks":   {"masks on the GPU", true, "Clips on the GPU | shared | 1 kB | – | – | 0 |"},
	}
	s := showCaches(t)
	for _, c := range stays {
		s.caches.List = append(s.caches.List, devtools.Cache{
			Name:   c.cache,
			Shared: c.shared,
			Parts:  []devtools.CachePart{{Stats: caches.Stats{Entries: 1, Bytes: kilo}}},
		})
	}
	s.panel.Refresh()
	s.frame()

	for id, c := range stays {
		s.expect(id, s.cacheRow(id), c.row)
		if s.doc.ByID("dt-cache-"+id+"-empty") != nil {
			t.Errorf("%s has a bin", id)
		}
	}

	s.click("dt-caches-scope-page")
	s.click("dt-caches-empty")
	s.expect("emptied by the bar", strings.Join(s.emptied, ", "), "shaped runs false")

	s.click("dt-caches-filter")
	for _, letter := range "layout" {
		s.in.AddText(letter)
	}
	s.frame()
	s.frame()
	if _, off := s.node("dt-caches-empty").Attr("disabled"); !off {
		t.Error("the bar offers to empty what nothing lets go of")
	}
	s.clean()
}
