package main

import (
	"testing"
	"time"
)

func TestASweepGoesThereAndBackByStepsEndsIncluded(t *testing.T) {
	widths := resizeWidths(1280, 1200, 40)
	heights := splitHeights(300, 350, 20)

	if got := widths; len(got) != 4 || got[0] != 1240 || got[1] != 1200 || got[2] != 1240 || got[3] != 1280 {
		t.Errorf("widths %v", got)
	}
	if got := heights; len(got) != 6 || got[0] != 320 || got[1] != 340 || got[2] != 350 || got[3] != 330 ||
		got[4] != 310 || got[5] != 300 {
		t.Errorf("heights %v", got)
	}
}

// actionsOf are the actions of the one source of a Perform Actions body.
func actionsOf(t *testing.T, sources []map[string]any) []map[string]any {
	t.Helper()
	if len(sources) != 1 {
		t.Fatalf("%d sources, want one", len(sources))
	}
	actions, ok := sources[0]["actions"].([]map[string]any)
	if !ok {
		t.Fatalf("the source's actions are %T", sources[0]["actions"])
	}
	return actions
}

func TestTheActionsAreOneSourceEachAsWebDriverSpellsThem(t *testing.T) {
	wheel := wheelActions(120, 3)
	sweep := sweepActions(1280, 800)
	keys := typingActions("ab", 10*time.Millisecond)
	hovering := hoverActions(10, 20, 2)

	if wheel[0]["type"] != "wheel" || len(actionsOf(t, wheel)) != 3 {
		t.Errorf("wheel %v", wheel)
	}
	moves := actionsOf(t, sweep)
	if sweep[0]["type"] != "pointer" || len(moves) != sweepSteps+1 || moves[0]["x"] != 1.0 ||
		moves[sweepSteps]["x"] != 1279.0 || moves[sweepSteps]["y"] != 799.0 {
		t.Errorf("sweep from %v to %v", moves[0], moves[sweepSteps])
	}
	presses := actionsOf(t, keys)
	if keys[0]["type"] != "key" || len(presses) != 6 || presses[0]["type"] != "keyDown" || presses[0]["value"] != "a" ||
		presses[1]["type"] != "keyUp" || presses[2]["type"] != "pause" {
		t.Errorf("keys %v", presses)
	}
	if len(actionsOf(t, hovering)) != 8 {
		t.Errorf("hover %v", hovering)
	}
}

func TestTheDevtoolsDragRunsOnTheDevtoolsPageAndTypingWhereAFieldIs(t *testing.T) {
	devtools, _ := pageNamed("devtools")
	home, _ := pageNamed("wikipedia-home")

	if !scenarioFits(ScenarioDevtools, measured(devtools)[0], false) ||
		scenarioFits(ScenarioDevtools, measured(home)[0], true) {
		t.Error("the split drag runs on the devtools page alone")
	}
	if !scenarioFits(ScenarioInspector, measured(devtools)[0], false) ||
		scenarioFits(ScenarioInspector, measured(home)[0], true) {
		t.Error("the scroll under the Inspector runs on the devtools page alone")
	}
	for _, name := range []string{ScenarioTyping, ScenarioSlowTyping} {
		if !scenarioFits(name, measured(home)[0], true) || scenarioFits(name, measured(home)[0], false) {
			t.Errorf("%s runs where the page has a field", name)
		}
	}
	if !scenarioFits(ScenarioScroll, measured(home)[0], false) {
		t.Error("the others run everywhere")
	}
}

func TestTheReloadFollowsTheLoadAndIsNoScenarioOfItsOwnToRun(t *testing.T) {
	names := scenarioNames()

	if names[0] != ScenarioLoad || names[1] != ScenarioReload || names[2] != ScenarioRest {
		t.Errorf("scenarios %v: the reload comes after the load and before the rest", names)
	}
	if err := runScenario(t.Context(), nil, ScenarioReload); err == nil {
		t.Error("the reload is the caller's, as load is, not a scenario runScenario runs")
	}
}
