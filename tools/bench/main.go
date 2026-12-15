// Command bench measures light's rendering on a fixed corpus of pages, the
// harness of ember#751: record builds the corpus with tools/replay,
// ember's kit pages exported; the runs and the budgets come in their own
// commands.
//
//	go run ./tools/bench record [-corpus .bench/corpus] [-light .bench/light] [page...]
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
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
	case "record":
		err = runRecord(ctx, args[1:])
	case "run":
		err = runRun(ctx, args[1:])
	default:
		usage()
		return 2
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	return 0
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: bench record [-corpus DIR] [-light BIN] [-replay-port N] [-driver-port N] [page...]")
	fmt.Fprintln(os.Stderr, "       bench run [-corpus DIR] [-light BIN] [-against BIN] [-runs N] [-out FILE]"+
		" [-pages a,b] [-scenarios a,b] [-fps N]")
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
	flags := flag.NewFlagSet("record", flag.ContinueOnError)
	r := &recorder{}
	flags.StringVar(&r.corpus, "corpus", ".bench/corpus", "the folder the recordings go in")
	flags.StringVar(&r.light, "light", ".bench/light", "the light driven through the pages")
	flags.IntVar(&r.replayPort, "replay-port", 8453, "the port the replay records on")
	flags.IntVar(&r.driverPort, "driver-port", 4493, "the port light is driven on")
	if err := flags.Parse(args); err != nil {
		return err
	}

	root, err := moduleRoot(ctx)
	if err != nil {
		return err
	}
	r.root = root

	return r.record(ctx, flags.Args())
}

// runRun parses the run command's flags, runs the bench and prints its
// table, the report written as JSON.
func runRun(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	r := &runner{}
	var pages, scenarios string
	flags.StringVar(&r.corpus, "corpus", ".bench/corpus", "the folder the recordings are in")
	flags.StringVar(&r.light, "light", ".bench/light", "the light measured")
	flags.StringVar(&r.against, "against", "", "a second light, measured alternately with the first and compared")
	flags.IntVar(&r.runs, "runs", 3, "how many times each scenario runs")
	flags.StringVar(&r.out, "out", ".bench/report.json", "where the report goes")
	flags.StringVar(&pages, "pages", "", "the pages run, a comma between; every one by default")
	flags.StringVar(&scenarios, "scenarios", "", "the scenarios run, a comma between; every one by default")
	flags.StringVar(&r.hiddenFPS, "fps", defaultHiddenFPS, "the frames a second the hidden light is paced at")
	flags.IntVar(&r.replayPort, "replay-port", 8453, "the port the replay serves on")
	flags.IntVar(&r.driverPort, "driver-port", 4493, "the port light is driven on")
	if err := flags.Parse(args); err != nil {
		return err
	}
	r.pages, r.scenarios = splitList(pages), splitList(scenarios)

	root, err := moduleRoot(ctx)
	if err != nil {
		return err
	}
	r.root = root

	report, err := r.run(ctx)
	if err != nil {
		return err
	}
	if err = writeJSON(r.out, report); err != nil {
		return err
	}
	_, err = os.Stdout.WriteString(markdown(report))

	return err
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
