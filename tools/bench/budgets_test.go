package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func reportForBudgets() *Report {
	return &Report{
		Provenance: Provenance{
			At: time.Date(2026, 12, 15, 18, 0, 0, 0, time.UTC), Machine: "m4", Runs: 5,
			Builds: map[string]Build{BuildLight: {Light: "abc", Ember: "def"}},
		},
		Results: []Result{
			{Target: "home", Scenario: "rest", Build: BuildLight,
				Median: measures{MeasureCPU: 100, MeasureGPU: 0, MeasureFrames: 300, MeasureStyle: 2},
				Spread: measures{MeasureCPU: 0.04, MeasureStyle: 0.1}},
			{Target: "home", Scenario: "rest", Build: BuildAgainst, Median: measures{MeasureCPU: 90}},
		},
	}
}

func TestBudgetsAreSetFromTheLightBuildsCostsWithAnAllowanceFromTheSpread(t *testing.T) {
	b := budgetsFrom(reportForBudgets())

	if b.Machine != "m4" || b.Light != "abc" || b.Ember != "def" || b.Runs != 5 {
		t.Errorf("provenance %+v", b)
	}
	if len(b.Measures) != 2 {
		t.Fatalf("budgets %v: the frames, a zero and the other build are left out", b.Measures)
	}
	cpu := b.Measures["home/rest/cpu.ms_per_s"]
	if cpu.Value != 100 || cpu.Spread != 0.04 || cpu.Allow != 0.08 {
		t.Errorf("cpu budget %+v: allows twice the spread", cpu)
	}
	if style := b.Measures["home/rest/style.ms"]; style.Allow != 0.2 {
		t.Errorf("style budget %+v", style)
	}
	if allowance(0.01) != allowFloor {
		t.Error("a steady measure is allowed the floor")
	}
}

func TestACheckFailsOnAMeasurePastItsAllowanceAndNamesTheUnbudgeted(t *testing.T) {
	r := reportForBudgets()
	b := budgetsFrom(r)
	r.Results[0].Median[MeasureCPU] = 109
	r.Results[0].Median[MeasureStyle] = 2.3
	r.Results[0].Median[MeasureLayout] = 1
	r.Results[0].Spread[MeasureCPU] = 0.02
	r.Results = append(r.Results, Result{Target: "home", Scenario: "scroll", Build: BuildLight,
		Median: measures{MeasureStyle: 0.013, MeasureRestyled: 3}, Spread: measures{}})
	b.Measures["home/scroll/style.ms"] = Budget{Value: 0.01, Allow: 0.05}
	b.Measures["home/scroll/restyled"] = Budget{Value: 2, Allow: 0.05}

	findings, unbudgeted := check(r, b)
	var out bytes.Buffer
	failed := printCheck(&out, findings, unbudgeted)

	if len(findings) != 4 || !findings[0].Over || findings[0].Key != "home/rest/cpu.ms_per_s" {
		t.Fatalf("findings %+v: the one over budget comes first", findings)
	}
	if findings[0].Spread != 0.02 || findings[1].Over {
		t.Errorf("findings %+v: style at +15%% is within its 20%%", findings)
	}
	for _, f := range findings[1:] {
		if f.Over {
			t.Errorf("%s at %+.0f%% is over: a change too small to tell apart", f.Key, f.Worse*100)
		}
	}
	if len(unbudgeted) != 1 || unbudgeted[0] != "home/rest/layout.ms" {
		t.Errorf("unbudgeted %v", unbudgeted)
	}
	text := out.String()
	for line := range strings.Lines(text) {
		small := strings.HasPrefix(line, "ok   home/scroll/")
		if strings.Contains(line, "too small a change to tell") != small {
			t.Errorf("only a change past its allowance and too small to tell says so: %s", line)
		}
	}
	if !failed || !strings.HasPrefix(text, "OVER home/rest/cpu.ms_per_s") || !strings.Contains(text, "+9.0%") ||
		!strings.Contains(text, "allowed  8.0%") || !strings.Contains(text, "1 over budget") {
		t.Errorf("printed:\n%s", text)
	}
}

func TestAFewKilobytesAFrameAreNeverOverBudget(t *testing.T) {
	for _, name := range []string{MeasureAlloc, MeasureAllocMedian} {
		if !negligible(name, 15) {
			t.Errorf("%s: 15 KB more a frame is under what the bench tells apart", name)
		}
		if negligible(name, 16) {
			t.Errorf("%s: 16 KB more a frame counts", name)
		}
	}
}

func TestATightenedBudgetFailsTheRunItWasSetFrom(t *testing.T) {
	r := reportForBudgets()
	b := budgetsFrom(r)
	tight := b.Measures["home/rest/cpu.ms_per_s"]
	tight.Value = 90
	b.Measures["home/rest/cpu.ms_per_s"] = tight

	loose, _ := check(r, budgetsFrom(r))
	findings, _ := check(r, b)

	for _, f := range loose {
		if f.Over {
			t.Errorf("the run a budget was set from is over it: %+v", f)
		}
	}
	if !findings[0].Over {
		t.Errorf("a budget made tighter by hand lets the run pass: %+v", findings[0])
	}
}

func TestBudgetsAreWrittenAndReadBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "budgets.json")
	b := budgetsFrom(reportForBudgets())

	if err := writeBudgets(path, b); err != nil {
		t.Fatal(err)
	}
	got, err := readBudgets(path)

	if err != nil {
		t.Fatal(err)
	}
	if got.Machine != b.Machine || len(got.Measures) != len(b.Measures) || !got.Set.Equal(b.Set) {
		t.Errorf("read back %+v", got)
	}
	if _, err = readBudgets(filepath.Join(t.TempDir(), "none.json")); err == nil {
		t.Error("missing budgets are an error")
	}
}

func TestLoadsRecordedByAnotherRuleAreNotHeldToTheirBudgetsAndTheCheckSaysSo(t *testing.T) {
	r := reportForBudgets()
	r.LoadRule = loadRule
	for _, scenario := range []string{ScenarioLoad, ScenarioReload} {
		r.Results = append(r.Results, Result{Target: "home", Scenario: scenario, Build: BuildLight,
			Median: measures{MeasureRestyled: 24493}, Spread: measures{}})
	}
	same := budgetsFrom(r)
	older := budgetsFrom(r)
	older.LoadRule = 0

	held, _ := check(r, same)
	findings, unbudgeted := check(r, older)

	if len(held) != 4 || ruleNote(r, same) != "" {
		t.Errorf("%d measures held, note %q: loads of one rule compare", len(held), ruleNote(r, same))
	}
	if len(findings) != 2 || len(unbudgeted) != 0 {
		t.Errorf("findings %+v, unbudgeted %v: want the rest's two alone", findings, unbudgeted)
	}
	if note := ruleNote(r, older); !strings.Contains(note, "rule 2") || !strings.Contains(note, "rule 0") {
		t.Errorf("the note %q does not name both rules", note)
	}
}
