package main

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/internal/profiler"
	"github.com/lantervale/light/tools/internal/driver"
)

func TestTwoBuildsAlternateWhichGoesFirst(t *testing.T) {
	if got := buildOrder(0, true); strings.Join(got, " ") != "light against" {
		t.Errorf("run 1: %v", got)
	}
	if got := buildOrder(1, true); strings.Join(got, " ") != "against light" {
		t.Errorf("run 2: %v", got)
	}
	if got := buildOrder(1, false); len(got) != 1 || got[0] != BuildLight {
		t.Errorf("one build: %v", got)
	}
}

func TestTheRunnerTakesListsAndWantsEveryScenarioUnlessNamed(t *testing.T) {
	r := &runner{scenarios: splitList(" rest, scroll ")}

	if splitList("") != nil || len(r.scenarios) != 2 || r.scenarios[1] != "scroll" {
		t.Errorf("list %v", r.scenarios)
	}
	if !r.wants(ScenarioRest) || r.wants(ScenarioHover) || !(&runner{}).wants(ScenarioHover) {
		t.Error("the scenarios named are the ones wanted; none named wants every one")
	}
	if pages, err := chosenPages(nil); err != nil || len(pages) != 5 {
		t.Errorf("every page by default: %d (%v)", len(pages), err)
	}
	if _, err := chosenPages([]string{"nope"}); err == nil {
		t.Error("a page of no name is refused")
	}
}

func TestALoadIsTriedAgainOnlyWhenThePageWasNotReached(t *testing.T) {
	notReached := errors.New("bench: POST url: unknown error: https://a.test/ was not reached: context deadline exceeded")

	if !isNotReached(notReached) || isNotReached(errors.New("bench: POST url: invalid argument")) || isNotReached(nil) {
		t.Error("only a page not reached is tried again")
	}
}

func TestALoadIsRecordedForItsWholeWindowAndItsTailCountsFromThePageBeingComplete(t *testing.T) {
	t.Parallel()
	fake := &fakeDriver{frames: []profiler.Frame{
		{At: 10 * time.Millisecond, Took: 10 * time.Millisecond, Restyled: 40},
		{At: 2100 * time.Millisecond, Took: 2 * time.Second},
		{At: 3500 * time.Millisecond, Took: 1400 * time.Millisecond, Restyled: 2},
	}}
	server := httptest.NewServer(fake.handler())
	defer server.Close()
	s := driver.At(server.URL, "s1", server.Client())

	m, err := loadRecorded(t.Context(), s, "https://a.test/")
	if err != nil {
		t.Fatal(err)
	}

	if open := fake.stoppedAt.Sub(fake.completeAt); open < loadWindow {
		t.Errorf("the recording stopped %s after the page was complete, want %s at least", open, loadWindow)
	}
	// The recording is saved and read back, and so keeps the wall clock alone.
	sinceStart := fake.completeAt.Round(0).Sub(fake.startedAt.Round(0))
	if want := ms(2100*time.Millisecond - sinceStart); m[MeasureTail] > want || m[MeasureTail] < want-500 {
		t.Errorf("the tail is %.0f ms, want the %.0f ms to the last frame that restyled", m[MeasureTail], want)
	}
	if m[MeasureRestyled] != 42 {
		t.Errorf("%v restyled, want the late burst counted with the load", m[MeasureRestyled])
	}
	if _, has := m[MeasureShown]; !has {
		t.Error("the load has no time to shown")
	}
}

func TestATailIsWhenTheLastFrameThatRestyledBeganAfterThePageWasComplete(t *testing.T) {
	began := time.Date(2026, 12, 28, 3, 0, 0, 0, time.UTC)
	complete := began.Add(time.Second)
	restyle := func(from, to time.Duration) profiler.Frame {
		return profiler.Frame{At: to, Took: to - from, Restyled: 1}
	}
	idle := profiler.Frame{At: 4 * time.Second, Took: time.Second}
	early := restyle(0, time.Second)
	late := restyle(3*time.Second, 4*time.Second)

	for name, c := range map[string]struct {
		frames []profiler.Frame
		want   time.Duration
	}{
		"no frame":                 {nil, 0},
		"a restyle before alone":   {[]profiler.Frame{restyle(0, 900*time.Millisecond)}, 0},
		"a restyle, then an idle":  {[]profiler.Frame{restyle(2*time.Second, 3*time.Second), idle}, time.Second},
		"a burst after a long gap": {[]profiler.Frame{early, late}, 2 * time.Second},
	} {
		rec := &profiler.Recording{Began: began, Frames: c.frames}
		if got := tailOf(rec, complete); got != c.want {
			t.Errorf("%s: a tail of %s, want %s", name, got, c.want)
		}
	}
}
