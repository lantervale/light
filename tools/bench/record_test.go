package main

import (
	"strings"
	"testing"
)

func TestAWalkStopsAViewportAtATimeDownToTheBottom(t *testing.T) {
	stops := scrollStops(2500, 1000)

	if len(stops) != 2 || stops[0] != 1000 || stops[1] != 2000 {
		t.Errorf("stops %v", stops)
	}
	if scrollStops(800, 1000) != nil || scrollStops(800, 0) != nil {
		t.Error("a page within its viewport needs no walk")
	}
}

func TestTheRecordingsChosenAreThoseOfThePagesNamedOnceEach(t *testing.T) {
	pages := corpus()

	chosen, err := chosenRecordings(pages, []string{"devtools", "wikipedia-home", "kit"})

	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(chosen))
	for i, p := range chosen {
		names[i] = p.Recording
	}
	if strings.Join(names, " ") != "wikipedia-home kit" {
		t.Errorf("chosen %v", names)
	}
	if all, _ := chosenRecordings(pages, nil); len(all) != 4 {
		t.Errorf("%d recordings with no name, want every one", len(all))
	}
	if _, err = chosenRecordings(pages, []string{"nope"}); err == nil {
		t.Error("a page of no name was accepted")
	}
}
