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
			BuildLight:   {Light: "41a5380f0d3a9999", Ember: "16d05ada", EmberFrom: "workspace"},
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
		"### home", "| rest |", "100 → 80 (-20.0%)", "300 → 300 (+0.0%)", "| load |", "250.50 ±0%",
		"light 41a5380f0d3a, ember 16d05ada (workspace)", "light 8b56369+changes, ember v0.2.3 (binary)",
		"corpus differs from tools/bench/corpus.sum: github-repo", "**Failed**",
		"- home, typing, light, run 2: the driver hung", "loads recorded by rule 2",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the markdown lacks %q:\n%s", want, text)
		}
	}
	if strings.Index(text, "| load |") > strings.Index(text, "| rest |") {
		t.Error("the scenarios come in their running order, load first")
	}
}

func TestAChangeFromNothingIsNew(t *testing.T) {
	if change(0, 5) != "new" || change(100, 105) != "+5.0%" || number(3) != "3" || number(2.5) != "2.50" {
		t.Error("changes and numbers print as the table shows them")
	}
}
