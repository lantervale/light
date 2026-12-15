package app //nolint:testpackage // reaches the screen's landing and the profile's waker

import (
	"testing"

	"github.com/lantervale/light/internal/web"
	"github.com/stretchr/testify/assert"
)

func TestLightsWindowsDrawOnDemand(t *testing.T) {
	assert.True(t, Window(nil).FramesOnDemand())
}

func TestWhatEndsOffTheFrameAsksForTheFrameThatShowsIt(t *testing.T) {
	s := showWith(t, Options{Downloads: t.TempDir()})
	s.frame()
	s.win.TakeFrameRequest()

	s.landing(func() {})
	now, _ := s.win.TakeFrameRequest()

	assert.True(t, now, "a landing asks for its frame")

	s.frame()
	s.win.TakeFrameRequest()
	s.wake()
	now, _ = s.win.TakeFrameRequest()

	assert.True(t, now)
}

func TestTheProfileWakesTheFrameThroughAWindowOfIts(t *testing.T) {
	s := showWith(t, Options{Downloads: t.TempDir()})
	s.frame()
	s.win.TakeFrameRequest()

	s.Profile.wake()
	now, _ := s.win.TakeFrameRequest()

	assert.True(t, now, "the first screen's window")

	other := Window(nil)
	s.Profile.follow(other)
	s.Profile.wake()
	now, _ = other.TakeFrameRequest()

	assert.True(t, now)

	s.followAnother(other)
	s.Profile.wake()
	now, _ = s.win.TakeFrameRequest()

	assert.True(t, now, "back to a screen's window once the followed one closed")
}

func TestAPageShownAsksForTheFrameThatMarksItDrawn(t *testing.T) {
	site := heldServer(t)
	s := show(t)
	s.Open(site.URL + "/first")
	var timing *web.Timing
	for range 200 {
		s.win.TakeFrameRequest()
		s.frame()
		if page := s.session().pages[site.URL+"/first"]; page != nil && !page.Timing.At(web.Shown).IsZero() {
			timing = page.Timing
			break
		}
	}
	if timing == nil || !timing.At(web.Drawn).IsZero() {
		t.Fatal("the page is not freshly shown")
	}

	now, _ := s.win.TakeFrameRequest()

	assert.True(t, now, "the frame that showed the page asks for the one that marks it drawn")

	s.frame()

	assert.False(t, timing.At(web.Drawn).IsZero())
}
