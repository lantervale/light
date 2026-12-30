package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lantervale/light/tools/internal/driver"
)

func TestAPageLooksWrongByMoreThanATenth(t *testing.T) {
	recorded := look{Elements: 1666, Positioned: 61}
	for name, c := range map[string]struct {
		seen look
		want bool
	}{
		"the same":                           {recorded, false},
		"a few more":                         {look{Elements: 1700, Positioned: 66}, false},
		"github.com as :is() matched it all": {look{Elements: 1681, Positioned: 1649}, true},
		"half of it":                         {look{Elements: 830, Positioned: 61}, true},
		"nothing":                            {look{}, true},
	} {
		if got := c.seen.differs(recorded); got != c.want {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
	if (look{Elements: 40, Positioned: 2}).differs(look{Elements: 38}) {
		t.Error("two of a small page's elements are no difference")
	}
}

func TestTheLooksOfARecordingAreKeptBesideIt(t *testing.T) {
	dir := t.TempDir()
	if kept, err := looksKept(dir); len(kept) != 0 || err != nil {
		t.Errorf("a recording without looks has %v (%v)", kept, err)
	}

	looks := map[string]look{"kit/kit-09-button": {Elements: 40, Positioned: 2}}
	if err := keepLooks(dir, looks); err != nil {
		t.Fatal(err)
	}
	kept, err := looksKept(dir)
	if err != nil || len(kept) != 1 || kept["kit/kit-09-button"] != looks["kit/kit-09-button"] {
		t.Errorf("read back %v (%v)", kept, err)
	}
}

func TestEachTargetThatLooksWrongIsNamedWithItsLight(t *testing.T) {
	kit, err := pageNamed("kit")
	if err != nil {
		t.Fatal(err)
	}
	right := look{Elements: 100, Positioned: 5}
	kept := map[string]look{"kit/kit-09-button": right, "kit/kit-22-form": right}
	seen := map[string]look{
		"kit/kit-09-button": right,
		"kit/kit-22-form":   {Elements: 100, Positioned: 90},
		"kit/kit-24-table":  {Elements: 7},
	}

	wrong := wrongLooks(kit, BuildAgainst, kept, seen)

	want := "kit/kit-22-form, against: 90 of 100 elements out of the flow, " +
		"its recording has 5 of 100 elements out of the flow"
	if len(wrong) != 1 || wrong[0] != want {
		t.Errorf("wrong %q, want %q alone, as nothing is known of the table", wrong, want)
	}

	table := markdown(&Report{Wrong: wrong})
	if !strings.Contains(table, "**Looks wrong**") || !strings.Contains(table, "- "+want) {
		t.Errorf("the report does not say it:\n%s", table)
	}
}

func TestAPageIsLookedAtOnceItIsComplete(t *testing.T) {
	var asked []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			URL    string `json:"url"`
			Script string `json:"script"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)

		var value any
		switch {
		case body.URL != "":
			asked = append(asked, "open "+body.URL)
		case strings.Contains(body.Script, "readyState"):
			asked = append(asked, "complete?")
			value = "complete"
		case strings.Contains(body.Script, "scrollHeight"):
			value = 900
		default:
			asked = append(asked, "count")
			value = map[string]int{"elements": 12, "positioned": 3}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"value": value})
	}))
	defer server.Close()

	got, err := lookAt(t.Context(), driver.At(server.URL, "s1", server.Client()), "https://a.test/", 0)

	if err != nil || got != (look{Elements: 12, Positioned: 3}) {
		t.Errorf("looks %v (%v)", got, err)
	}
	if order := strings.Join(asked, ", "); order != "open https://a.test/, complete?, count" {
		t.Errorf("asked %s", order)
	}
}

func TestACheckSaysAtItsEndWhatItDidNotTimeAndFailsOnNothing(t *testing.T) {
	timed := []Result{{Target: "kit/kit-09-button", Scenario: ScenarioRest, Build: BuildLight}}
	for name, c := range map[string]struct {
		report Report
		says   string
		fails  bool
	}{
		"every page timed": {Report{Results: timed}, "", false},
		"one of them not": {
			Report{Results: timed, Skipped: []string{"github-repo"}},
			"\n**NOT CHECKED, as they look wrong: github-repo**\n", false,
		},
		"none of them": {
			Report{Skipped: []string{"github-repo", "kit"}},
			"\n**NOT CHECKED, as they look wrong: github-repo, kit**\nNo page was timed: the check fails.\n", true,
		},
	} {
		var said strings.Builder
		err := sayUnchecked(&said, &c.report)

		if said.String() != c.says || errors.Is(err, errNothingChecked) != c.fails {
			t.Errorf("%s: %q, %v", name, said.String(), err)
		}
	}
}
