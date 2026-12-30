package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/lantervale/light/internal/profiler"
	"github.com/lantervale/light/tools/internal/driver"
	"github.com/lantervale/light/tools/internal/recording"
)

// tabsRunner measures what tabs that are not shown hold, and what coming back to one costs: at once, and
// after so long that light had them let go of what they drew.
type tabsRunner struct {
	runner

	tabs int
	wait time.Duration
}

// The measures of the tabs, as the report names them.
const (
	measureOpen        = "memory.open.mb"
	measureWaited      = "memory.waited.mb"
	measureSwitchFrame = "switch.longest-frame.ms"
	measureSwitchWork  = "switch.first-second.ms"
	measureReturnFrame = "return.longest-frame.ms"
	measureReturnWork  = "return.first-second.ms"
)

func tabMeasures() []string {
	return []string{
		measureOpen, measureWaited, measureSwitchFrame, measureSwitchWork, measureReturnFrame, measureReturnWork,
	}
}

const (
	tabsPage     = "wikipedia-article"
	tabsScenario = "tabs"
	// settleFor is the time a page has after it is scrolled, and light before its memory is read.
	settleFor = 2 * time.Second
	// tabsTimeout is the longest one run may take.
	tabsTimeout = 15 * time.Minute
)

// runTabs parses the tabs command's flags, runs it and prints its table.
func runTabs(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet(tabsScenario, flag.ContinueOnError)
	r := &tabsRunner{}
	flags.StringVar(&r.corpus, "corpus", ".bench/corpus", "the folder the recordings are in")
	flags.StringVar(&r.light, "light", ".bench/light", "the light measured")
	flags.StringVar(&r.against, "against", "", "a second light, measured alternately with the first and compared")
	flags.IntVar(&r.runs, "runs", 3, "how many times each light runs")
	flags.IntVar(&r.tabs, "tabs", 6, "how many tabs are open, the long article in each")
	flags.DurationVar(&r.wait, "wait", 65*time.Second, "how long tabs are not looked at before coming back to them")
	flags.StringVar(&r.out, "out", ".bench/tabs.json", "where the report goes")
	flags.StringVar(&r.hiddenFPS, "fps", defaultHiddenFPS, "the frames a second the hidden light is paced at")
	flags.IntVar(&r.replayPort, "replay-port", 8453, "the port the replay serves on")
	flags.IntVar(&r.driverPort, "driver-port", 4493, "the port light is driven on")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if r.tabs < 2 {
		return fmt.Errorf("bench: %d tabs leave none to come back to", r.tabs)
	}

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
	_, err = os.Stdout.WriteString(tabsTable(report))

	return err
}

func (r *tabsRunner) run(ctx context.Context) (*Report, error) {
	page, err := pageNamed(tabsPage)
	if err != nil {
		return nil, err
	}
	if err = r.prepare(ctx); err != nil {
		return nil, err
	}

	report, err := r.begin(ctx)
	if err != nil {
		return nil, err
	}

	dir := filepath.Join(r.corpus, page.Recording)
	if _, err = os.Stat(filepath.Join(dir, recording.File)); err != nil {
		return nil, fmt.Errorf("bench: %s has no recording at %s: run record first", page.Name, dir)
	}
	address := "127.0.0.1:" + strconv.Itoa(r.replayPort)
	replay, err := startReplay(ctx, r.replay, dir, address, false)
	if err != nil {
		return nil, err
	}
	defer stop(replay)

	var samples []sample
	for i := range r.runs {
		for _, build := range buildOrder(i, r.against != "") {
			log.Printf("bench: %d tabs, run %d of %d, %s", r.tabs, i+1, r.runs, build)
			got, runErr := r.runLight(ctx, page, build, i, hostMap(page, address), filepath.Join(dir, "ca.pem"))
			if runErr != nil {
				return nil, runErr
			}
			samples = append(samples, sample{target: page.Name, scenario: tabsScenario, build: build, measures: got})
		}
	}

	report.Results = aggregate(samples)
	report.Provenance.LoadEnd = loadAverage(ctx)

	return report, nil
}

// runLight measures the tabs in a light of its own.
func (r *tabsRunner) runLight(ctx context.Context, page Page, build string, i int, hosts, ca string) (measures, error) {
	ctx, cancel := context.WithTimeout(ctx, tabsTimeout)
	defer cancel()

	logFile, err := os.Create(filepath.Join(r.logs, fmt.Sprintf("tabs-%s-%d.log", build, i+1)))
	if err != nil {
		return nil, err
	}
	defer func() { _ = logFile.Close() }()

	listens := "127.0.0.1:" + strconv.Itoa(r.driverPort)
	env := []string{"EMBER_HIDDEN_FPS=" + r.hiddenFPS}
	light, err := startLightLogging(ctx, r.builds()[build], listens, hosts, ca, env, logFile)
	if err != nil {
		return nil, err
	}
	defer stop(light)

	s, err := driver.New(ctx, "http://"+listens)
	if err != nil {
		return nil, err
	}
	defer func() { _ = s.Close(ctx) }()
	if err = s.SetWindowRect(ctx, windowWidth, windowHeight); err != nil {
		return nil, err
	}

	return r.measure(ctx, s, page.URL, func() (float64, error) { return memoryOf(ctx, light.Process.Pid) })
}

// measure opens the tabs, reads light's memory, goes to and fro between the last two, waits, reads the
// memory again, and comes back to each tab that was not shown.
func (r *tabsRunner) measure(ctx context.Context, s *driver.Session, address string,
	memory func() (float64, error),
) (measures, error) {
	handles, err := r.open(ctx, s, address)
	if err != nil {
		return nil, err
	}
	last := len(handles) - 1

	m := measures{}
	if m[measureOpen], err = memory(); err != nil {
		return nil, err
	}

	toAndFro := []string{handles[last-1], handles[last], handles[last-1], handles[last]}
	if m[measureSwitchFrame], m[measureSwitchWork], err = comeTo(ctx, s, toAndFro); err != nil {
		return nil, err
	}

	if err = pause(ctx, r.wait); err != nil {
		return nil, err
	}
	if m[measureWaited], err = memory(); err != nil {
		return nil, err
	}
	m[measureReturnFrame], m[measureReturnWork], err = comeTo(ctx, s, handles[:last])

	return m, err
}

// open opens address in each tab, reads down the page and back, and leaves the last tab shown.
func (r *tabsRunner) open(ctx context.Context, s *driver.Session, address string) ([]string, error) {
	first, err := s.Handle(ctx)
	if err != nil {
		return nil, err
	}

	handles := []string{first}
	for i := range r.tabs {
		if i > 0 {
			made, tabErr := s.NewTab(ctx)
			if tabErr != nil {
				return nil, tabErr
			}
			handles = append(handles, made)
		}
		if err = s.Show(ctx, handles[i]); err != nil {
			return nil, err
		}
		if err = s.Navigate(ctx, address); err != nil {
			return nil, err
		}
		if err = s.WaitComplete(ctx); err != nil {
			return nil, err
		}
		if err = scroll(ctx, s); err != nil {
			return nil, err
		}
	}

	return handles, pause(ctx, settleFor)
}

// comeTo shows each tab for a second, and gives the longest frame of that second and the work of all its
// frames, each as the median over the tabs.
func comeTo(ctx context.Context, s *driver.Session, handles []string) (float64, float64, error) {
	var longest, work []float64
	for _, handle := range handles {
		rec, _, err := recorded(ctx, s, func() error {
			if err := s.Show(ctx, handle); err != nil {
				return err
			}

			return pause(ctx, time.Second)
		})
		if err != nil {
			return 0, 0, err
		}

		most, all := workOf(rec.Frames)
		longest, work = append(longest, most), append(work, all)
	}

	return median(longest), median(work), nil
}

// workOf is the work of the frame with the most of it, and of all of them, in milliseconds: what style,
// layout and paint took, without the time a frame waits.
func workOf(frames []profiler.Frame) (float64, float64) {
	most, all := 0.0, 0.0
	for _, f := range frames {
		work := ms(f.Style + f.Layout + f.Paint)
		most = max(most, work)
		all += work
	}

	return most, all
}

// memoryOf is the memory of the process pid in megabytes: on macOS its footprint, as Activity Monitor
// tells it, which has what the GPU holds for it too; elsewhere what of it is in memory.
func memoryOf(ctx context.Context, pid int) (float64, error) {
	name, args := "ps", []string{"-o", "rss=", "-p", strconv.Itoa(pid)}
	read := residentOf
	if runtime.GOOS == "darwin" {
		name, args, read = "footprint", []string{"-p", strconv.Itoa(pid)}, footprintOf
	}

	said, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return 0, fmt.Errorf("bench: reading light's memory with %s: %w", name, err)
	}

	return read(string(said))
}

func residentOf(said string) (float64, error) {
	kilobytes, err := strconv.ParseFloat(strings.TrimSpace(said), 64)
	if err != nil {
		return 0, fmt.Errorf("bench: ps said %q of light's memory", said)
	}

	return kilobytes / 1024, nil
}

var footprintSaid = regexp.MustCompile(`Footprint: ([\d.]+) (KB|MB|GB)`)

func footprintOf(said string) (float64, error) {
	found := footprintSaid.FindStringSubmatch(said)
	if found == nil {
		return 0, fmt.Errorf("bench: footprint said nothing of light's memory: %.200q", said)
	}

	megabytes, err := strconv.ParseFloat(found[1], 64)
	switch found[2] {
	case "KB":
		megabytes /= 1024
	case "GB":
		megabytes *= 1024
	}

	return megabytes, err
}

// tabsTable is a row for each measure, its median and spread, and those of the second light.
func tabsTable(report *Report) string {
	light := find(report.Results, tabsPage, tabsScenario, BuildLight)
	if light == nil {
		return "nothing was measured\n"
	}
	against := find(report.Results, tabsPage, tabsScenario, BuildAgainst)

	var b strings.Builder
	p := report.Provenance
	fmt.Fprintf(&b, "## bench tabs: %s, %d runs, load %s → %s\n\n", p.Machine, p.Runs, p.LoadBegin, p.LoadEnd)
	for _, name := range buildNames(p.Builds) {
		build := p.Builds[name]
		fmt.Fprintf(&b, "- %s: light %s%s, ember %s%s\n", name, short(build.Light), modified(build.LightModified),
			short(build.Ember), modified(build.EmberModified))
	}
	b.WriteString("\n| measure | light | against |\n|---|---:|---:|\n")
	for _, name := range tabMeasures() {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", name, tabsCell(light, name), tabsCell(against, name))
	}

	return b.String()
}

func tabsCell(r *Result, name string) string {
	if r == nil {
		return ""
	}

	return fmt.Sprintf("%.1f ±%.0f %%", r.Median[name], 100*r.Spread[name])
}
