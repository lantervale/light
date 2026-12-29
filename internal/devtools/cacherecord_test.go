package devtools_test

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/caches"

	"github.com/lantervale/light/internal/devtools"
)

func (s *shown) records() string {
	var says []string
	for _, id := range []string{"dt-caches-record", "dt-caches-watch", "dt-caches-live"} {
		says = append(says, s.node(id).Text())
	}

	return strings.Join(says, " | ")
}

func TestTheTwoRecordButtonsAreOneSwitch(t *testing.T) {
	s := showCaches(t)
	s.tall()
	s.click("dt-cache-shaped")
	s.expect("to begin with", s.records(), "Record | Record | Stopped")
	if s.visible("dt-caches-lane") {
		t.Error("a lane shows with nothing recorded")
	}

	s.click("dt-caches-record")
	s.expect("started by the bar", s.records(), "Stop | Stop | Recording, every 0.5 s")
	if !s.visible("dt-caches-lane") {
		t.Error("no lane shows what is recorded")
	}

	s.click("dt-caches-watch")
	s.expect("stopped by the pane", s.records(), "Record | Record | Stopped")
	if !s.visible("dt-caches-lane") {
		t.Error("what was recorded went as it stopped")
	}
	s.clean()
}

// readings counts the times the tab asks for the caches over n frames.
func (s *shown) readings(n int) int {
	before := s.looks
	s.frames(n)

	return s.looks - before
}

func TestARecordingGoesOnUnderAnotherTabAndNotUnderClosedTools(t *testing.T) {
	s := showCaches(t)
	s.click("dt-tab-console")
	if n := s.readings(120); n != 0 {
		t.Fatalf("the caches are read %d times with nothing recorded", n)
	}

	s.click("dt-tab-caches")
	s.click("dt-caches-record")
	s.click("dt-tab-console")
	if n := s.readings(120); n < 3 || n > 5 {
		t.Errorf("two seconds of a recording read the caches %d times", n)
	}
	if foot := s.node("dt-foot").Text(); !strings.HasPrefix(foot, "0 messages") {
		t.Errorf("the recording writes in the console's foot: %q", foot)
	}

	s.click("dt-close")
	if n := s.readings(120); n != 0 {
		t.Errorf("the caches are read %d times under closed tools", n)
	}
}

func TestALaneIsTheLastMinuteWithAMarkAtEachOverflow(t *testing.T) {
	held := func(bytes int, drops uint64) []devtools.Cache {
		stats := caches.Stats{Entries: 1, Bytes: bytes, Drops: drops}
		return []devtools.Cache{{Name: "shaped runs", Parts: []devtools.CachePart{{Stats: stats}}}}
	}
	lane := devtools.LaneOf("shaped", "#abc",
		held(500, 7), held(1000, 7), held(0, 9), held(1000, 9))

	want := `<polygon points="0.0,28 0.0,15.0 100.0,2.0 200.0,28.0 300.0,2.0 300,28" fill="#abc" fill-opacity="0.8"/>` +
		`<path d="M200.0 0V28" stroke="#e22850" stroke-dasharray="2 2"/>`
	if lane != want {
		t.Errorf("the lane is\n%s\nnot\n%s", lane, want)
	}

	long := devtools.LaneOf("shaped", "#abc",
		held(1, 0), held(1, 0), held(1, 0), held(1, 0), held(1, 0), held(1, 0))
	if points := strings.Count(long, ",2.0"); points != 4 {
		t.Errorf("%d samples of the last minute are kept, not 4", points)
	}
}

func TestALaneFallsToTheGroundWhileTheToolsWereClosed(t *testing.T) {
	held := []devtools.Cache{{
		Name:  "shaped runs",
		Parts: []devtools.CachePart{{Stats: caches.Stats{Entries: 1, Bytes: 9}}},
	}}

	lane := devtools.LaneOf("shaped", "#abc", held, nil, held, held)

	want := `points="0.0,28 0.0,2.0 0.0,28 200.0,28 200.0,2.0 300.0,2.0 300,28"`
	if !strings.Contains(lane, want) {
		t.Errorf("the lane is\n%s\nand has not\n%s", lane, want)
	}
}
