package devtools_test

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/caches"

	"github.com/lantervale/light/internal/devtools"
)

// read is the texts of the elements in the one named id, in their order.
func (s *shown) read(id string) string {
	s.t.Helper()
	var texts []string
	for _, n := range s.node(id).Children() {
		texts = append(texts, n.Text())
	}

	return strings.Join(texts, " | ")
}

func TestAClickOnALineOpensThePaneOfItsCache(t *testing.T) {
	s := showCaches(t)
	if s.visible("dt-caches-detail") {
		t.Fatal("a pane shows with nothing chosen")
	}

	s.click("dt-cache-shaped")

	s.expect("its name", s.node("dt-caches-name").Text(), "Shaped text")
	s.expect("what it keeps", s.node("dt-caches-keeps").Text(), "lines with letters in place")
	s.expect("the warning", s.node("dt-caches-warning").Text(), "Fills up: 49,152 dropped to make room")
	s.expect("its figures", s.read("dt-caches-facts"),
		"Held | 4 MB | Limit | 8,192 | Entries | 8,293 | Reused | 40 | Made | 60 | Dropped | 49,152")
	s.expect("its pages, the frame of one in it", s.read("dt-caches-pages"),
		"Atlas | 3 MB | 38% |  | Notes | 1 MB | 50% | ")
	for _, id := range []string{"dt-cache-shaped", "dt-cache-shaped-block"} {
		if n := s.node(id); !n.HasClass("selected") && !n.HasClass("chosen") {
			t.Errorf("%s is not marked", id)
		}
	}
	s.clean()
}

func TestThePaneOfASharedCacheHasNoPagesAndNoWarningWithoutADrop(t *testing.T) {
	s := showCaches(t)

	s.click("dt-cache-sheets")

	s.expect("its name", s.node("dt-caches-name").Text(), "Stylesheets")
	for _, id := range []string{"dt-caches-pages", "dt-caches-warning"} {
		if s.visible(id) {
			t.Errorf("%s shows", id)
		}
	}
	s.clean()
}

func TestTheCrossAndASecondClickOnTheLineCloseThePane(t *testing.T) {
	s := showCaches(t)

	s.click("dt-cache-shaped")
	s.click("dt-caches-close")
	if s.visible("dt-caches-detail") {
		t.Error("the cross leaves the pane")
	}

	s.click("dt-cache-shaped")
	s.click("dt-cache-shaped")
	if s.visible("dt-caches-detail") {
		t.Error("a second click leaves the pane")
	}
	s.clean()
}

func TestABinChoosesNoLine(t *testing.T) {
	s := showCaches(t)

	s.click("dt-cache-shaped-empty")

	if s.visible("dt-caches-detail") {
		t.Error("emptying a cache opened its pane")
	}
	s.clean()
}

func TestTwoPagesOfOneNameAreTwoLinesAndAnEarlierLineGoes(t *testing.T) {
	s := showCaches(t)
	s.click("dt-cache-shaped")

	s.caches.List[2].Parts = []devtools.CachePart{
		{Page: "News", Of: 1, Stats: caches.Stats{Entries: 1, Bytes: 2 * kilo}},
		{Page: "News", Of: 2, Stats: caches.Stats{Entries: 1, Bytes: 3 * kilo}},
		{Page: "about:blank", Of: 3},
	}
	s.panel.Refresh()
	s.frame()
	s.expect("the pages", s.read("dt-caches-pages"), "News | 3 kB | – |  | News | 2 kB | – | ")

	s.caches.List[2].Parts = s.caches.List[2].Parts[:1]
	s.panel.Refresh()
	s.frame()
	s.expect("the page left", s.read("dt-caches-pages"), "News | 2 kB | – | ")
	s.clean()
}
