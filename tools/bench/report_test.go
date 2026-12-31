package main

import (
	"strings"
	"testing"
)

func TestSamplesAggregateByTargetScenarioAndBuildWithMedianAndSpread(t *testing.T) {
	samples := []sample{
		{"home", "rest", BuildLight, measures{MeasureCPU: 100, MeasureFrames: 300}},
		{"home", "rest", BuildAgainst, measures{MeasureCPU: 50}},
		{"home", "rest", BuildLight, measures{MeasureCPU: 120, MeasureFrames: 300}},
		{"home", "rest", BuildLight, measures{MeasureCPU: 90, MeasureFrames: 300}},
	}

	results := aggregate(samples)

	if len(results) != 2 || results[0].Build != BuildLight || results[1].Build != BuildAgainst {
		t.Fatalf("results %+v", results)
	}
	light := results[0]
	if len(light.Runs) != 3 || light.Median[MeasureCPU] != 100 || light.Spread[MeasureCPU] != 0.1 ||
		light.Spread[MeasureFrames] != 0 {
		t.Errorf("light %+v", light)
	}
	if _, has := light.Median[MeasureShown]; has {
		t.Error("a measure no run has is not summarized")
	}
	reasons := aggregate([]sample{{"a", "rest", BuildLight, measures{"repaint.live": 3}}})
	if reasons[0].Median["repaint.live"] != 3 {
		t.Errorf("a reason's count is summarized too: %v", reasons[0].Median)
	}
}

func TestTheMarkdownHasATableATargetAndCompairsBuilds(t *testing.T) {
	r := &Report{
		LoadRule: loadRule,
		Provenance: Provenance{Machine: "studio", Runs: 3, HiddenFPS: "60", Builds: map[string]Build{
			BuildLight:   {Light: "41a5380f0d3a9999", Ember: "16d05ada", EmberFrom: "stamp"},
			BuildAgainst: {Light: "8b56369", LightModified: true, Ember: "v0.2.3", EmberFrom: "binary"},
		}},
		Corpus:   CorpusState{Differ: []string{"github-repo"}},
		Failures: []string{"home, typing, light, run 2: the driver hung"},
		Results: aggregate([]sample{
			{"home", "rest", BuildLight, measures{MeasureCPU: 100, MeasureFrames: 300}},
			{"home", "rest", BuildAgainst, measures{MeasureCPU: 80, MeasureFrames: 300}},
			{"home", "load", BuildLight, measures{MeasureShown: 250.5}},
		}),
	}

	text := markdown(r)

	for _, want := range []string{
		"### home", "| load |", "250.50 ±0%",
		"| rest, -against (light 8b56369+changes, ember v0.2.3) |",
		"| rest, -light (light 41a5380f0d3a, ember 16d05ada) |",
		"| rest, difference |", " too few runs (+25.0%) |", " the same |",
		"**-against is the base and -light the change.**",
		"light 41a5380f0d3a, ember 16d05ada (stamp)", "light 8b56369+changes, ember v0.2.3 (binary)",
		"corpus differs from tools/bench/corpus.sum: github-repo", "**Failed**",
		"- home, typing, light, run 2: the driver hung", "loads recorded by rule 2",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the markdown lacks %q:\n%s", want, text)
		}
	}
	if strings.Index(text, "| load |") > strings.Index(text, "| rest, ") {
		t.Error("the scenarios come in their running order, load first")
	}
}

func TestADifferenceSaysWhichWayTheChangeGoes(t *testing.T) {
	for _, c := range []struct {
		name          string
		against, with []float64
		want          string
	}{
		{MeasureCPU, []float64{100, 101, 102}, []float64{80, 81, 82}, "**less with -light** (-19.8%)"},
		{MeasureLayout, []float64{49.7, 49.9, 50.2}, []float64{51.4, 51.6, 51.9}, "**more with -light** (+3.4%)"},
		{MeasureRestyled, []float64{0, 0, 0}, []float64{12, 12, 12}, "**more with -light** (new)"},
		{MeasureCPU, []float64{100, 110, 130}, []float64{120, 125, 140}, "runs overlap (+13.6%)"},
		{MeasureCPU, []float64{100, 100}, []float64{200, 200}, "too few runs (+100.0%)"},
		{MeasureStyle, []float64{0.05, 0.05, 0.05}, []float64{0.01, 0.01, 0.01}, "too small to tell (-80.0%)"},
		{MeasureRestyled, []float64{0, 0, 0}, []float64{0, 0, 0}, "the same"},
	} {
		light := resultOf(BuildLight, c.name, c.with)
		against := resultOf(BuildAgainst, c.name, c.against)

		if got := difference(c.name, light, against); got != c.want {
			t.Errorf("%s from %v to %v: %q, want %q", c.name, c.against, c.with, got, c.want)
		}
	}
}

// resultOf is what a build's runs of one measure come to.
func resultOf(build, name string, values []float64) *Result {
	var samples []sample
	for _, value := range values {
		samples = append(samples, sample{"home", ScenarioRest, build, measures{name: value}})
	}

	return &aggregate(samples)[0]
}

func TestAChangeFromNothingIsNew(t *testing.T) {
	if change(0, 5) != "new" || change(100, 105) != "+5.0%" || number(3) != "3" || number(2.5) != "2.50" {
		t.Error("changes and numbers print as the table shows them")
	}
}

func TestABuildIsNamedByItsCommitOrItsRelease(t *testing.T) {
	for given, want := range map[string]string{
		"":                                      "?",
		"16d05ada":                              "16d05ada",
		"41a5380f0d3a99990000":                  "41a5380f0d3a",
		"v0.2.3":                                "v0.2.3",
		"v0.3.0-rc.1":                           "v0.3.0-rc.1",
		"v0.2.11-0.20261230164327-1004cdb74a9a": "1004cdb74a9a",
	} {
		if got := short(given); got != want {
			t.Errorf("%q is %q, want %q", given, got, want)
		}
	}
}
