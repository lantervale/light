// Command bench measures light's rendering on a fixed corpus of pages, the
// harness of ember#751: record builds the corpus with tools/replay,
// ember's kit pages exported; run drives the scenarios and reports;
// budgets sets the budgets from a report, and run -check holds a run to
// them. build builds a light that names the ember it was built with.
//
//	go run ./tools/bench build [-out .bench/light]
//	go run ./tools/bench record [-corpus .bench/corpus] [-light .bench/light] [page...]
//	go run ./tools/bench run [-check] [-budgets tools/bench/budgets.json] ...
//	go run ./tools/bench budgets [-report .bench/report.json] [-out tools/bench/budgets.json]
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// run runs the command args name and returns the exit code.
func run(args []string) int {
	if len(args) < 1 {
		usage()
		return 2
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	var err error
	switch args[0] {
	case "build":
		err = runBuild(ctx, args[1:])
	case "record":
		err = runRecord(ctx, args[1:])
	case "looks":
		err = runLooks(ctx, args[1:])
	case "run":
		err = runRun(ctx, args[1:])
	case "budgets":
		err = runBudgets(ctx, args[1:])
	default:
		usage()
		return 2
	}
	switch {
	case errors.Is(err, errLooksWrong):
		return 4
	case errors.Is(err, errOverBudget):
		return 3
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	return 0
}

// errOverBudget is run -check's answer to a measure over its budget: the
// findings are printed already, the exit code says it.
var errOverBudget = errors.New("bench: over budget")

// errLooksWrong is its answer to a page that looks wrong, whatever the budgets say of the others: a
// gate has to tell a broken page from a slow one.
var errLooksWrong = errors.New("bench: a page looks wrong")

func usage() {
	fmt.Fprintln(os.Stderr, "usage: bench build [-out BIN]")
	fmt.Fprintln(os.Stderr, "       bench record [-corpus DIR] [-light BIN] [-replay-port N] [-driver-port N] [page...]")
	fmt.Fprintln(os.Stderr, "       bench looks [-corpus DIR] [-light BIN] [-replay-port N] [-driver-port N] [page...]")
	fmt.Fprintln(os.Stderr, "       bench run [-corpus DIR] [-light BIN] [-against BIN] [-runs N] [-out FILE]"+
		" [-pages a,b] [-scenarios a,b] [-fps N] [-check] [-budgets FILE]")
	fmt.Fprintln(os.Stderr, "       bench budgets [-report FILE] [-out FILE]")
	fmt.Fprintln(os.Stderr, "pages:", strings.Join(pageNames(), ", "))
	fmt.Fprintln(os.Stderr, "scenarios:", strings.Join(scenarioNames(), ", "))
}

// pageNames are the names of the corpus's pages.
func pageNames() []string {
	var names []string
	for _, p := range corpus() {
		names = append(names, p.Name)
	}

	return names
}

// runRecord parses the record command's flags and records.
func runRecord(ctx context.Context, args []string) error {
	r := &recorder{}
	names, err := r.asked(ctx, "record", args)
	if err != nil {
		return err
	}

	return r.record(ctx, names)
}

// runLooks parses the looks command's flags and keeps how the recorded pages look.
func runLooks(ctx context.Context, args []string) error {
	r := &recorder{}
	names, err := r.asked(ctx, "looks", args)
	if err != nil {
		return err
	}

	return r.looks(ctx, names)
}

// asked sets r as the flags of a command say, and is the pages named after them.
func (r *recorder) asked(ctx context.Context, command string, args []string) ([]string, error) {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.StringVar(&r.corpus, "corpus", ".bench/corpus", "the folder the recordings go in")
	flags.StringVar(&r.light, "light", ".bench/light", "the light driven through the pages")
	flags.IntVar(&r.replayPort, "replay-port", 8453, "the port the replay records on")
	flags.IntVar(&r.driverPort, "driver-port", 4493, "the port light is driven on")
	if err := flags.Parse(args); err != nil {
		return nil, err
	}

	root, err := moduleRoot(ctx)
	if err != nil {
		return nil, err
	}
	r.root = root

	return flags.Args(), nil
}

// runRun parses the run command's flags, runs the bench and prints its
// table, the report written as JSON.
func runRun(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	r := &runner{}
	var pages, scenarios string
	flags.StringVar(&r.corpus, "corpus", ".bench/corpus", "the folder the recordings are in")
	flags.StringVar(&r.light, "light", ".bench/light", "the light measured: with -against, the one with the change")
	flags.StringVar(&r.against, "against", "",
		"the base that -light is compared with, such as main or the last release; the two alternate")
	flags.IntVar(&r.runs, "runs", 3, "how many times each scenario runs")
	flags.StringVar(&r.out, "out", ".bench/report.json", "where the report goes")
	flags.StringVar(&pages, "pages", "", "the pages run, a comma between; every one by default")
	flags.StringVar(&scenarios, "scenarios", "", "the scenarios run, a comma between; every one by default")
	flags.StringVar(&r.hiddenFPS, "fps", defaultHiddenFPS, "the frames a second the hidden light is paced at")
	flags.IntVar(&r.replayPort, "replay-port", 8453, "the port the replay serves on")
	flags.IntVar(&r.driverPort, "driver-port", 4493, "the port light is driven on")
	var checked bool
	var budgetsPath string
	flags.BoolVar(&checked, "check", false, "hold the run to the budgets: exit 3 past one, 4 where a page looks wrong")
	flags.StringVar(&budgetsPath, "budgets", "", "the budgets checked against; "+budgetsFile+" by default")
	if err := flags.Parse(args); err != nil {
		return err
	}
	r.pages, r.scenarios, r.checked = splitList(pages), splitList(scenarios), checked

	root, err := moduleRoot(ctx)
	if err != nil {
		return err
	}
	r.root = root
	if budgetsPath == "" {
		budgetsPath = filepath.Join(root, budgetsFile)
	}
	var budgets *Budgets
	if checked {
		if budgets, err = readBudgets(budgetsPath); err != nil {
			return err
		}
	}

	report, err := r.run(ctx)
	if err != nil {
		return err
	}
	if err = writeJSON(r.out, report); err != nil {
		return err
	}
	if _, err = os.Stdout.WriteString(markdown(report)); err != nil {
		return err
	}
	if !checked {
		return nil
	}

	return checkReport(report, budgets)
}

// checkReport prints how the report stands to the budgets and answers
// errOverBudget when a measure is over.
func checkReport(report *Report, budgets *Budgets) error {
	findings, unbudgeted := check(report, budgets)
	if _, err := os.Stdout.WriteString("\n" + ruleNote(report, budgets)); err != nil {
		return err
	}
	over := printCheck(os.Stdout, findings, unbudgeted)
	if err := sayUnchecked(os.Stdout, report); err != nil {
		return err
	}
	if over {
		return errOverBudget
	}

	return nil
}

// runBudgets sets the budgets from a report.
func runBudgets(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("budgets", flag.ContinueOnError)
	var reportPath, out string
	flags.StringVar(&reportPath, "report", ".bench/report.json", "the report the budgets are set from")
	flags.StringVar(&out, "out", "", "where the budgets go; "+budgetsFile+" by default")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if out == "" {
		root, err := moduleRoot(ctx)
		if err != nil {
			return err
		}
		out = filepath.Join(root, budgetsFile)
	}

	report, err := readReport(reportPath)
	if err != nil {
		return err
	}
	budgets := budgetsFrom(report)
	if err = writeBudgets(out, budgets); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "bench: %d budgets set from %s's %d runs into %s\n",
		len(budgets.Measures), budgets.Machine, budgets.Runs, out)

	return nil
}

// moduleRoot is light's folder, the module this command is run in.
func moduleRoot(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "go", "list", "-m", "-f", "{{.Dir}}", "github.com/lantervale/light").Output()
	if err != nil {
		return "", fmt.Errorf("bench: run it in light's folder: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}

// unmarshal reads JSON into v.
func unmarshal(raw []byte, v any) error {
	return json.Unmarshal(raw, v)
}
