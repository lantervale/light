package devtools_test

import (
	"testing"

	"github.com/lantervale/ember/geom"

	"github.com/lantervale/light/internal/devtools"
)

// overLane puts the pointer at a share of the lane's width.
func (s *shown) overLane(share float32) {
	s.t.Helper()
	box, shows := s.doc.BoxOf(s.node("dt-caches-lane"))
	if !shows {
		s.t.Fatal("no lane shows")
	}
	s.in.SetMouse(geom.V2(box.X+share*box.W, box.Center().Y))
	s.frames(2)
}

func TestTheLaneTellsOfTheMomentUnderThePointer(t *testing.T) {
	s := showCaches(t)
	s.tall()
	s.click("dt-cache-shaped")
	s.click("dt-caches-record")
	s.caches.List[2].Parts = []devtools.CachePart{{Stats: s.caches.List[2].Parts[0].Stats}}
	s.caches.List[2].Parts[0].Bytes = 2 * mega
	s.caches.List[2].Parts[0].Drops += 4096
	s.frames(33)
	s.caches.List[2].Parts[0].Bytes = 5 * mega
	s.frames(5 * 60)

	s.overLane(0.999)
	s.expect("the end", s.node("dt-caches-tip").Text(), "now · 5 MB")

	// The drop was half a second into some five and a half.
	s.overLane(1 - 5.0/60)
	s.expect("the drop", s.node("dt-caches-tip").Text(), "5 s ago · 2 MB · 4,096 dropped")
	tip, lane := s.doc.BorderBox(s.node("dt-caches-tip")), s.doc.BorderBox(s.node("dt-caches-lane"))
	if tip.Y+tip.H > lane.Y {
		t.Errorf("the tip, down to %v, hides the lane from %v", tip.Y+tip.H, lane.Y)
	}

	s.overLane(0.2)
	if s.visible("dt-caches-tip") || s.visible("dt-caches-hover") {
		t.Error("a time before the recording has a tip")
	}

	s.overLane(0.999)
	s.click("dt-caches-watch")
	if s.visible("dt-caches-tip") {
		t.Error("the tip stays once the pointer left")
	}
	s.clean()
}
