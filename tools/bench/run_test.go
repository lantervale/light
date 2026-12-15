package main

import (
	"errors"
	"strings"
	"testing"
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
