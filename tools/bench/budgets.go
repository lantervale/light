package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strings"
	"time"
)

// budgetsFile is the budgets' path under light's folder.
const budgetsFile = "tools/bench/budgets.json"

// Budgets are what each measure of each scenario may cost: the gate
// machine's medians, with the spread they were measured at and how much
// worse a run may be before the check fails.
type Budgets struct {
	// Machine, Light, Ember and Runs say where the budgets come from: the
	// report of the gate machine's run.
	Machine string    `json:"machine"`
	Light   string    `json:"light"`
	Ember   string    `json:"ember"`
	Runs    int       `json:"runs"`
	Set     time.Time `json:"set"`
	// LoadRule is the rule the report's loads were recorded by.
	LoadRule int `json:"loadRule"`
	// Measures are the budgets by "target/scenario/measure".
	Measures map[string]Budget `json:"measures"`
}

// Budget is one measure's budget: the median it was set from, the spread
// it was measured at, and Allow, the share over Value a run may reach
// before it is over budget: twice the spread, allowFloor at least, so a
// measure as noisy as the spread says passes and a steady one is held
// close.
type Budget struct {
	Value  float64 `json:"value"`
	Spread float64 `json:"spread"`
	Allow  float64 `json:"allow"`
}

const (
	// allowFloor is the least a measure may worsen without failing: the
	// run-to-run noise a spread of three runs understates.
	allowFloor = 0.05
	// allowSpreads is how many spreads a measure may worsen by.
	allowSpreads = 2.0
)

// budgetsFrom sets the budgets from a report: the median of every cost
// measure of the light build, frames left out (more is not worse) and a
// measure at zero too (nothing to hold). Allow comes from the spread.
func budgetsFrom(r *Report) *Budgets {
	b := &Budgets{
		Machine:  r.Provenance.Machine,
		Light:    r.Provenance.Builds[BuildLight].Light,
		Ember:    r.Provenance.Builds[BuildLight].Ember,
		Runs:     r.Provenance.Runs,
		Set:      r.Provenance.At,
		LoadRule: r.LoadRule,
		Measures: map[string]Budget{},
	}
	for _, res := range r.Results {
		if res.Build != BuildLight {
			continue
		}
		for name, value := range res.Median {
			if !budgeted(name) || value <= 0 {
				continue
			}
			spread := res.Spread[name]
			b.Measures[budgetKey(res.Target, res.Scenario, name)] = Budget{
				Value:  round(value),
				Spread: round(spread),
				Allow:  round(allowance(spread)),
			}
		}
	}

	return b
}

// budgeted reports whether a measure is a cost held to a budget: every
// one but the count of frames.
func budgeted(name string) bool {
	return name != MeasureFrames
}

// allowance is how much worse than its budget a measure may be, from
// the spread it was set at.
func allowance(spread float64) float64 {
	return math.Max(allowFloor, allowSpreads*spread)
}

// budgetKey names one measure's budget.
func budgetKey(target, scenario, measure string) string {
	return target + "/" + scenario + "/" + measure
}

// round keeps four decimals, enough for a share and a millisecond.
func round(v float64) float64 {
	return math.Round(v*10000) / 10000
}

// Finding is one measure checked against its budget.
type Finding struct {
	Key    string
	Value  float64
	Budget Budget
	// Spread is the spread the run measured, beside the budget's.
	Spread float64
	// Worse is the share the value is over the budget, under zero for
	// better; Over says it is past what the budget allows.
	Worse float64
	Over  bool
	// Small says it is past that by too little for the bench to tell, and so not over.
	Small bool
}

// check holds every measure of the light build in r to its budget: the
// findings by key, the ones over budget first, and the measures that
// cost something and have no budget, by key. The loads are left out when
// the budgets' were recorded by another rule.
func check(r *Report, b *Budgets) ([]Finding, []string) {
	var findings []Finding
	var unbudgeted []string
	for _, res := range r.Results {
		if res.Build != BuildLight || (isLoad(res.Scenario) && r.LoadRule != b.LoadRule) {
			continue
		}
		for name, value := range res.Median {
			if !budgeted(name) {
				continue
			}
			key := budgetKey(res.Target, res.Scenario, name)
			budget, has := b.Measures[key]
			if !has {
				if value > 0 {
					unbudgeted = append(unbudgeted, key)
				}
				continue
			}
			worse := value/budget.Value - 1
			past := worse > budget.Allow
			small := negligible(name, value-budget.Value)
			findings = append(findings, Finding{
				Key:    key,
				Value:  value,
				Budget: budget,
				Spread: res.Spread[name],
				Worse:  worse,
				Over:   past && !small,
				Small:  past && small,
			})
		}
	}
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Over != findings[j].Over {
			return findings[i].Over
		}
		return findings[i].Key < findings[j].Key
	})
	sort.Strings(unbudgeted)

	return findings, unbudgeted
}

// isLoad reports whether a scenario is recorded by the load rule.
func isLoad(scenario string) bool {
	return scenario == ScenarioLoad || scenario == ScenarioReload
}

// ruleNote says that the loads were not checked, "" when they were.
func ruleNote(r *Report, b *Budgets) string {
	if r.LoadRule == b.LoadRule {
		return ""
	}

	return fmt.Sprintf("load and reload not checked: recorded by rule %d, their budgets by rule %d;"+
		" set the budgets again on the gate machine\n", r.LoadRule, b.LoadRule)
}

// negligible reports whether a change of a measure is under what the
// bench can tell apart: a twentieth of a millisecond a frame, five
// milliseconds of CPU a second, sixteen kilobytes a frame, ten of a
// count; a share of next to nothing is not a finding.
func negligible(name string, change float64) bool {
	switch {
	case name == MeasureCPU:
		return change < 5
	case name == MeasureAlloc, name == MeasureAllocMedian:
		return change < 16
	case strings.HasSuffix(name, ".ms"):
		return change < 0.05
	default:
		return change < 10
	}
}

// printCheck writes the findings, the ones over budget first, each with
// its value, budget, change, allowance and the two spreads, then the
// measures without a budget and the verdict; it reports whether any is
// over budget.
func printCheck(w io.Writer, findings []Finding, unbudgeted []string) bool {
	over := 0
	for _, f := range findings {
		verdict := "ok  "
		if f.Over {
			verdict = "OVER"
			over++
		}
		why := ""
		if f.Small {
			why = "  too small a change to tell"
		}
		fmt.Fprintf(w, "%s %-50s %10s  budget %10s  %+6.1f%%  allowed %4.1f%%  spread %4.1f%% (budget's %4.1f%%)%s\n",
			verdict, f.Key, number(f.Value), number(f.Budget.Value), f.Worse*100, f.Budget.Allow*100,
			f.Spread*100, f.Budget.Spread*100, why)
	}
	if len(unbudgeted) > 0 {
		fmt.Fprintf(w, "\nno budget for %d measures: %s\n", len(unbudgeted), strings.Join(unbudgeted, ", "))
	}
	fmt.Fprintf(w, "\n%d measures checked, %d over budget\n", len(findings), over)

	return over > 0
}

// readBudgets reads the budgets at path.
func readBudgets(path string) (*Budgets, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("bench: no budgets: %w", err)
	}
	var b Budgets
	if err = json.Unmarshal(data, &b); err != nil {
		return nil, fmt.Errorf("bench: the budgets at %s: %w", path, err)
	}

	return &b, nil
}

// writeBudgets writes the budgets to path, the measures sorted by key.
func writeBudgets(path string, b *Budgets) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, append(data, '\n'), 0o600)
}

// readReport reads a report written by run.
func readReport(path string) (*Report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("bench: no report: %w", err)
	}
	var r Report
	if err = json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("bench: the report at %s: %w", path, err)
	}

	return &r, nil
}
