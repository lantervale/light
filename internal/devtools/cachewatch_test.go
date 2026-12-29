package devtools_test

import (
	"testing"

	"github.com/lantervale/ember/caches"

	"github.com/lantervale/light/internal/devtools"
)

func TestACacheOverflowsWhereItDropsWhileItIsNearlyFull(t *testing.T) {
	type look = caches.Stats
	inBytes := func(held int, drops uint64) look {
		return look{Entries: 1, Bytes: held, Limit: 1000, LimitBytes: true, Drops: drops}
	}
	inEntries := func(held int, drops uint64) look {
		return look{Entries: held, Bytes: 1, Limit: 10, Drops: drops}
	}
	for name, c := range map[string]struct {
		looks []look
		want  bool
	}{
		"stale things dropped, far from its limit": {[]look{inBytes(20, 0), inBytes(20, 17)}, false},
		"full before the tab opened":               {[]look{inBytes(950, 17)}, true},
		"nearly full, and nothing dropped":         {[]look{inBytes(990, 0), inBytes(990, 0)}, false},
		"full, then half of it let go of":          {[]look{inBytes(900, 0), inBytes(500, 4)}, true},
		"full, then all of it":                     {[]look{inEntries(9, 0), inEntries(0, 9)}, true},
		"filled up between two looks":              {[]look{inEntries(2, 0), inEntries(10, 3)}, true},
		"and still, once it has room":              {[]look{inEntries(10, 3), inEntries(1, 3)}, true},
		"emptied after":                            {[]look{inEntries(10, 3), inEntries(1, 0)}, false},
		"nearly full once, stale things dropped later": {
			[]look{inBytes(950, 0), inBytes(20, 0), inBytes(20, 5)}, false,
		},
		"without a limit": {[]look{{Entries: 5, Bytes: 5}, {Entries: 5, Bytes: 5, Drops: 5}}, false},
	} {
		t.Run(name, func(t *testing.T) {
			s := show(t)
			s.state.Tab = devtools.CachesTab
			for _, stats := range c.looks {
				s.caches.List = []devtools.Cache{{Name: "measured text", Parts: []devtools.CachePart{{Stats: stats}}}}
				s.panel.Refresh()
				s.frame()
			}

			if got := s.node("dt-cache-measured").HasClass("dt-overflows"); got != c.want {
				t.Errorf("it is said to overflow: %v", got)
			}
			if s.visible("dt-caches-over") != c.want {
				t.Error("the foot says otherwise")
			}
		})
	}
}

// TestThePagesLeftFillTheirCacheAndWarnOfNothing has them stand at their limit and drop the oldest,
// as they do for anyone who goes from page to page.
func TestThePagesLeftFillTheirCacheAndWarnOfNothing(t *testing.T) {
	s := show(t)
	s.state.Tab = devtools.CachesTab
	for drops := range uint64(3) {
		stats := caches.Stats{Name: "pages left", Entries: 4, Bytes: 990, Limit: 1000, LimitBytes: true, Drops: drops}
		s.caches.List = []devtools.Cache{{Name: "pages left", Shared: true, Parts: []devtools.CachePart{{Stats: stats}}}}
		s.panel.Refresh()
		s.frame()
	}

	if s.node("dt-cache-left").HasClass("dt-overflows") || s.visible("dt-caches-over") {
		t.Error("they are said to overflow")
	}
}
