package devtools_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/css"

	"github.com/lantervale/light/internal/devtools"
)

// blocks are the caches of the memory row, from the left.
func (s *shown) blocks() string {
	var ids []string
	for _, block := range s.node("dt-caches-blocks").Children() {
		id := strings.TrimPrefix(block.ID(), "dt-cache-")
		ids = append(ids, strings.TrimSuffix(id, "-block"))
	}

	return strings.Join(ids, " ")
}

func TestTheMemoryRowHasABlockACacheAsWideAsWhatItHolds(t *testing.T) {
	s := showCaches(t)

	s.expect("held", s.node("dt-caches-held").Text(), "5.5 MB")
	s.expect("count", s.node("dt-caches-count").Text(), "3 caches")
	s.expect("the blocks", s.blocks(), "shaped sheets")

	shaped := s.doc.BorderBox(s.node("dt-cache-shaped-block")).W
	sheets := s.doc.BorderBox(s.node("dt-cache-sheets-block")).W
	if ratio := shaped / sheets; ratio < 2.6 || ratio > 2.7 {
		t.Errorf("4 MB beside 1.5 MB are %v by %v", shaped, sheets)
	}
	s.expect("the pointer on one", titleOf(s.node("dt-cache-shaped-block")), "Shaped text 4 MB")
	s.clean()
}

func TestABlockKeepsItsStyleWhileItsCacheHoldsAboutAsMuch(t *testing.T) {
	s := showCaches(t)
	styleOf := func() string {
		style, _ := s.node("dt-cache-shaped-block").Attr("style")

		return style
	}
	before := styleOf()
	at := slices.IndexFunc(s.caches.List, func(cache devtools.Cache) bool { return cache.Name == "shaped runs" })
	shaped := &s.caches.List[at].Parts[0]

	shaped.Bytes += 100
	s.panel.Refresh()
	s.frame()
	s.expect("the style with 100 bytes more", styleOf(), before)

	shaped.Bytes += 4 * mega
	s.panel.Refresh()
	s.frame()
	if styleOf() == before {
		t.Errorf("4 MB more leave the style %q", before)
	}
	s.clean()
}

func TestTheMemoryRowFollowsTheScopeTheFilterAndTheOrder(t *testing.T) {
	s := showCaches(t)

	s.click("dt-column-caches-reused")
	s.expect("by what was reused", s.blocks(), "sheets shaped")

	s.click("dt-caches-scope-page")
	s.expect("the pages' own", s.blocks(), "shaped")
	s.expect("held", s.node("dt-caches-held").Text(), "4 MB")
	s.expect("count", s.node("dt-caches-count").Text(), "1 cache")

	s.caches = devtools.Caches{Pages: 1}
	s.panel.Refresh()
	s.frame()
	s.expect("nothing is held", s.node("dt-caches-held").Text(), "0 B")
	s.clean()
}

func TestABlockReadsItsNameWhereItFits(t *testing.T) {
	s := showCaches(t)
	s.caches.List = append(s.caches.List, devtools.Cache{
		Name:   "gradient ramps",
		Shared: true,
		Parts:  []devtools.CachePart{{Stats: caches.Stats{Entries: 1, Bytes: 100 * kilo}}},
	})
	s.panel.Refresh()
	s.frames(3)

	for id, fits := range map[string]bool{"shaped": true, "sheets": true, "ramps": false} {
		block := s.node("dt-cache-" + id + "-block")
		if reads := !block.HasClass("dt-tight"); reads != fits {
			t.Errorf("%s reads its name: %v", id, reads)
		}
	}

	css.SetStyle(s.panel.Node(), "width: 360px")
	s.frames(3)
	if !s.node("dt-cache-sheets-block").HasClass("dt-tight") {
		t.Error("a name is cut in a narrow window")
	}
}

func TestTheTotalHasTheRoomItAsksFor(t *testing.T) {
	s := showCaches(t)
	s.caches.List[1].Parts[0].Bytes = 1234 * mega
	s.panel.Refresh()
	s.frame()

	total := s.doc.BorderBox(s.node("dt-caches-held"))
	bar := s.doc.BorderBox(s.node("dt-caches-blocks"))
	if total.X+total.W > bar.X {
		t.Errorf("a total of %q ends at %v, over the bar at %v", s.node("dt-caches-held").Text(), total.X+total.W, bar.X)
	}
	s.clean()
}
