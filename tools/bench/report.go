package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// The builds a report compares: the light measured, and the one it is
// measured against when -against names one.
const (
	BuildLight   = "light"
	BuildAgainst = "against"
)

// Report is one run of the bench: what it ran with, the corpus it ran
// on, and the results by target, scenario and build.
type Report struct {
	// LoadRule is the rule the loads were recorded by, 0 in a report made
	// before the rules had numbers.
	LoadRule   int         `json:"loadRule"`
	Provenance Provenance  `json:"provenance"`
	Corpus     CorpusState `json:"corpus"`
	Results    []Result    `json:"results"`
	// Failures are the scenarios that did not run to their end, each
	// "target, scenario, build, run: why"; their results lack that run.
	Failures []string `json:"failures,omitempty"`
}

// loadRule numbers how a load is recorded, its row and the reload's; it
// goes up when that changes, as the rows of two rules do not compare. 2 is
// the fixed loadWindow from the page being complete.
const loadRule = 2

// CorpusState is the corpus a run measured: its recordings' checksums,
// and which differ from the committed list, the gate machine's.
type CorpusState struct {
	Sums   map[string]string `json:"sums"`
	Differ []string          `json:"differ,omitempty"`
}

// Result is one scenario on one target with one build: each run's
// measures, their median and their spread, a share of the median.
type Result struct {
	Target   string     `json:"target"`
	Scenario string     `json:"scenario"`
	Build    string     `json:"build"`
	Runs     []measures `json:"runs"`
	Median   measures   `json:"median"`
	Spread   measures   `json:"spread"`
}

// sample is one run's measures of a scenario on a target with a build.
type sample struct {
	target, scenario, build string
	measures                measures
}

// aggregate groups samples by target, scenario and build, in the order
// they first came, with each measure's median and spread over the runs.
func aggregate(samples []sample) []Result {
	var results []Result
	index := map[[3]string]int{}
	for _, s := range samples {
		key := [3]string{s.target, s.scenario, s.build}
		i, seen := index[key]
		if !seen {
			i = len(results)
			index[key] = i
			results = append(results, Result{Target: s.target, Scenario: s.scenario, Build: s.build})
		}
		results[i].Runs = append(results[i].Runs, s.measures)
	}

	for i := range results {
		results[i].Median, results[i].Spread = summarize(results[i].Runs)
	}

	return results
}

// summarize is the median and the spread of each measure over runs,
// the named ones and each reason the window was drawn again for.
func summarize(runs []measures) (measures, measures) {
	medians, spreads := measures{}, measures{}
	for _, name := range measuredNames(runs) {
		var values []float64
		for _, run := range runs {
			if v, ok := run[name]; ok {
				values = append(values, v)
			}
		}
		if len(values) == 0 {
			continue
		}
		medians[name] = median(values)
		spreads[name] = spread(values)
	}

	return medians, spreads
}

// measuredNames are the measures some run has: the named ones in their
// order, then the others by name.
func measuredNames(runs []measures) []string {
	names := measureNames()
	known := map[string]bool{}
	for _, name := range names {
		known[name] = true
	}
	var others []string
	for _, run := range runs {
		for name := range run {
			if !known[name] {
				known[name] = true
				others = append(others, name)
			}
		}
	}
	sort.Strings(others)

	return append(names, others...)
}

// writeJSON writes the report to path.
func writeJSON(path string, r *Report) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o600)
}

// markdown lays the report out as tables, one a target, a row a
// scenario, a column a measure: the median with its spread. With a
// second build a scenario has a row a build and one of the difference.
func markdown(r *Report) string {
	var b strings.Builder
	p := r.Provenance
	fmt.Fprintf(&b, "## bench: %s, %d runs, hidden at %s fps, load %s → %s\n\n", p.Machine, p.Runs, p.HiddenFPS,
		p.LoadBegin, p.LoadEnd)
	for _, name := range buildNames(p.Builds) {
		build := p.Builds[name]
		fmt.Fprintf(&b, "- %s: light %s%s, ember %s%s (%s)\n", name, short(build.Light), modified(build.LightModified),
			short(build.Ember), modified(build.EmberModified), build.EmberFrom)
	}
	if len(r.Corpus.Differ) > 0 {
		fmt.Fprintf(&b, "- corpus differs from tools/bench/%s: %s\n", sumsFile, strings.Join(r.Corpus.Differ, ", "))
	} else {
		b.WriteString("- corpus: the committed one\n")
	}
	fmt.Fprintf(&b, "- loads recorded by rule %d: the load and reload rows compare with those of the same rule only\n",
		r.LoadRule)
	b.WriteString("\nSpread is the median absolute deviation over the median, across runs." +
		" A budget tighter than it is noise.\n")
	if _, compared := p.Builds[BuildAgainst]; compared {
		b.WriteString("\n**-against is the base and -light the change.** A difference is of -light from -against:" +
			" \"less with -light\" says that the change takes less.\n")
	}
	if len(r.Failures) > 0 {
		b.WriteString("\n**Failed** (their results lack that run):\n")
		for _, f := range r.Failures {
			b.WriteString("- " + f + "\n")
		}
	}

	for _, target := range targets(r.Results) {
		fmt.Fprintf(&b, "\n### %s\n\n", target)
		b.WriteString(tableHead())
		for _, scenario := range scenarioNames() {
			light := find(r.Results, target, scenario, BuildLight)
			if light == nil {
				continue
			}
			against := find(r.Results, target, scenario, BuildAgainst)
			if against == nil {
				b.WriteString(row(scenario, light))
				continue
			}
			b.WriteString(row(scenario+", "+sideName(BuildAgainst, p.Builds), against))
			b.WriteString(row(scenario+", "+sideName(BuildLight, p.Builds), light))
			b.WriteString(differenceRow(scenario, light, against))
		}
	}

	return b.String()
}

// tableHead is the measures' header.
func tableHead() string {
	var b strings.Builder
	b.WriteString("| scenario |")
	for _, name := range measureNames() {
		b.WriteString(" " + name + " |")
	}
	b.WriteString("\n|---|")
	for range measureNames() {
		b.WriteString("---:|")
	}
	b.WriteString("\n")

	return b.String()
}

// sideName is a build as the flag that named it, with its commits: two
// builds of one light may differ in their ember alone.
func sideName(name string, builds map[string]Build) string {
	build := builds[name]

	return fmt.Sprintf("-%s (light %s%s, ember %s%s)", name, short(build.Light), modified(build.LightModified),
		short(build.Ember), modified(build.EmberModified))
}

// row is the cells of one result: median ±spread.
func row(title string, result *Result) string {
	var b strings.Builder
	b.WriteString("| " + title + " |")
	for _, name := range measureNames() {
		v, ok := result.Median[name]
		if !ok {
			b.WriteString(" |")
			continue
		}
		fmt.Fprintf(&b, " %s ±%.0f%% |", number(v), result.Spread[name]*100)
	}
	b.WriteString("\n")

	return b.String()
}

// differenceRow is how far light is from against, in words where they are apart.
func differenceRow(scenario string, light, against *Result) string {
	var b strings.Builder
	b.WriteString("| " + scenario + ", difference |")
	for _, name := range measureNames() {
		to, has := light.Median[name]
		from, had := against.Median[name]
		if !has || !had {
			b.WriteString(" |")
			continue
		}
		spread := math.Max(light.Spread[name], against.Spread[name])
		b.WriteString(" " + difference(name, from, to, spread) + " |")
	}
	b.WriteString("\n")

	return b.String()
}

// difference says how far to, the change's, is from from, the base's. They are apart by the rule of the
// budgets: past what the spread allows, and by more than the bench can tell.
func difference(name string, from, to, spread float64) string {
	by := change(from, to)
	apart := math.Abs(to-from) > allowance(spread)*from && !negligible(name, math.Abs(to-from))
	switch {
	case !apart:
		return "not apart (" + by + ")"
	case to < from:
		return "**less with -light** (" + by + ")"
	default:
		return "**more with -light** (" + by + ")"
	}
}

// change is how far to is from from, in percent with its sign; "new"
// from 0.
func change(from, to float64) string {
	if from == to {
		return "+0.0%"
	}
	if from == 0 {
		return "new"
	}

	return fmt.Sprintf("%+.1f%%", (to-from)/from*100)
}

// number prints a measure: whole for counts, two decimals otherwise.
func number(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%d", int64(v))
	}

	return fmt.Sprintf("%.2f", v)
}

// short names a build by the start of its commit, which the version of a module between two releases ends
// with, or by its release.
func short(commit string) string {
	if commit == "" {
		return "?"
	}
	if strings.HasPrefix(commit, "v") {
		last := strings.LastIndex(commit, "-")

		return commit[last+1:]
	}
	if len(commit) > 12 {
		return commit[:12]
	}

	return commit
}

func modified(yes bool) string {
	if yes {
		return "+changes"
	}

	return ""
}

// targets are the report's targets in the order they came.
func targets(results []Result) []string {
	var names []string
	seen := map[string]bool{}
	for _, r := range results {
		if !seen[r.Target] {
			seen[r.Target] = true
			names = append(names, r.Target)
		}
	}

	return names
}

// buildNames are the builds, the measured one first.
func buildNames(builds map[string]Build) []string {
	names := make([]string, 0, len(builds))
	for name := range builds {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if names[i] == BuildLight {
			return true
		}
		if names[j] == BuildLight {
			return false
		}
		return names[i] < names[j]
	})

	return names
}

// find is the result of a scenario on a target with a build, nil for none.
func find(results []Result, target, scenario, build string) *Result {
	for i := range results {
		r := &results[i]
		if r.Target == target && r.Scenario == scenario && r.Build == build {
			return r
		}
	}

	return nil
}
