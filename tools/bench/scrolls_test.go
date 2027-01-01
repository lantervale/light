package main

import (
	"context"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/lantervale/light/tools/internal/driver"
)

func TestASwipeSpeedsUpThenGlidesToItsEnd(t *testing.T) {
	steps := swipeSteps()

	fastest := slices.Index(steps, slices.Max(steps))
	if !slices.IsSorted(steps[:fastest+1]) {
		t.Errorf("the fingers' steps %v do not only grow", steps[:fastest+1])
	}
	glide := slices.Clone(steps[fastest:])
	slices.Reverse(glide)
	if !slices.IsSorted(glide) {
		t.Errorf("the glide %v does not only slow down", steps[fastest:])
	}
	if len(glide) < 2*fastest {
		t.Errorf("%d steps of the fingers and %d of the glide, which is the longer part of a swipe", fastest, len(glide))
	}
	if steps[0] < 1 || steps[len(steps)-1] != 1 || slices.Max(steps) > wheelNotch/2 {
		t.Errorf("a trackpad's steps are small ones, and its glide ends by single pixels: %v", steps)
	}
}

func TestATrackpadGivesAStepAFrameOverTheMiddleOfThePage(t *testing.T) {
	sources := trackpadActions(640, 400, []int{3, 5})

	if len(sources) != 1 || sources[0]["type"] != "wheel" {
		t.Fatalf("sources %v, want the one wheel", sources)
	}
	actions := actionsOf(t, sources)
	if len(actions) != 2 || actions[0]["deltaY"] != 3 || actions[1]["deltaY"] != 5 {
		t.Fatalf("actions %v, want one a step", actions)
	}
	for _, action := range actions {
		if action["x"] != 640 || action["y"] != 400 || action["duration"] != 0 {
			t.Errorf("%v: want it at the middle, and no longer than its frame", action)
		}
	}
}

func TestTheScrollByProgramGoesAsFarAsTheTrackpadsInAsManyFrames(t *testing.T) {
	steps := scrollSteps()
	stops := stopsOf(steps)

	if len(stops) != len(steps) || !slices.IsSorted(stops) {
		t.Fatalf("%d stops for %d steps: %v", len(stops), len(steps), stops)
	}
	far := 0
	for _, step := range steps {
		far += step
	}
	if stops[0] != steps[0] || stops[len(stops)-1] != far {
		t.Errorf("stops from %d to %d, want %d to %d", stops[0], stops[len(stops)-1], steps[0], far)
	}
	if far < 4*windowHeight {
		t.Errorf("a scroll of %d goes through less than four views of a page", far)
	}
}

// sourcesOf are sources read from JSON, as the bench writes them.
func sourcesOf(read []map[string]any) []map[string]any {
	for _, source := range read {
		var actions []map[string]any
		listed, _ := source["actions"].([]any)
		for _, each := range listed {
			action, _ := each.(map[string]any)
			actions = append(actions, action)
		}
		source["actions"] = actions
	}

	return read
}

func TestTheScrollsAreToldApart(t *testing.T) {
	for name, want := range map[string]struct {
		actions, turns int
		script         string
	}{
		ScenarioScroll:         {1, 0, ""},
		ScenarioScrollNotches:  {1, spins * spinNotches, ""},
		ScenarioScrollTrackpad: {swipes + 1, 0, ""},
		ScenarioScrollProgram:  {2, 0, "requestAnimationFrame"},
	} {
		t.Run(name, func(t *testing.T) {
			fake := &fakeDriver{}
			server := httptest.NewServer(fake.handler())
			defer server.Close()
			ctx := context.Background()
			s, err := driver.New(ctx, server.URL)
			if err != nil {
				t.Fatal(err)
			}

			if err = runScenario(ctx, s, name); err != nil {
				t.Fatal(err)
			}

			scripts := strings.Join(fake.scripts, "\n")
			if len(fake.performed) != want.actions || len(fake.turned) != want.turns ||
				!strings.Contains(scripts, want.script) {
				t.Errorf("%d sets of actions, %d turns and the scripts %q", len(fake.performed), len(fake.turned), scripts)
			}
			for _, turn := range fake.turned {
				if turn["x"] != 1250.0 || turn["y"] != 500.0 || turn["notches"] != 1.0 {
					t.Errorf("turned %v, want a notch at the middle", turn)
				}
			}
			if last := fake.scripts[len(fake.scripts)-1]; last != toTopScript {
				t.Errorf("the next scenario begins where %q left the page, not at its top", last)
			}
			moves := actionsOf(t, sourcesOf(fake.performed[len(fake.performed)-1]))
			if last := moves[len(moves)-1]; last["x"] != 0.0 || last["y"] != 0.0 {
				t.Errorf("the next scenario begins with the pointer at %v, %v, not in the corner", last["x"], last["y"])
			}
		})
	}
}

func TestALightWithoutTheWheelsCommandLeavesItsScenarioOut(t *testing.T) {
	fake := &fakeDriver{wheelless: true}
	server := httptest.NewServer(fake.handler())
	defer server.Close()
	ctx := context.Background()
	s, err := driver.New(ctx, server.URL)
	if err != nil {
		t.Fatal(err)
	}

	err = runScenario(ctx, s, ScenarioScrollNotches)

	if !lacksCommand(err) {
		t.Fatalf("%v is not told as a command that the light lacks", err)
	}
	r := &runner{}
	r.leaveOut("home", ScenarioScrollNotches, BuildAgainst)
	r.leaveOut("home", ScenarioScrollNotches, BuildAgainst)
	if len(r.leftOut) != 1 {
		t.Errorf("left out %v, want it said once for all its runs", r.leftOut)
	}
	if told := markdown(&Report{LeftOut: r.leftOut}); !strings.Contains(told, "home, scroll-notches, against") {
		t.Errorf("the report does not say what was left out: %s", told)
	}
}
