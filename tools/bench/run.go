package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/lantervale/light/internal/profiler"
	"github.com/lantervale/light/tools/internal/driver"
)

// runner runs the scenarios on the corpus, N times, with one or two
// lights, and reports.
type runner struct {
	root, corpus, light, against, out string
	runs                              int
	replayPort, driverPort            int
	hiddenFPS                         string
	pages, scenarios                  []string
	replay, logs                      string
	// checked is set for a run held to the budgets: a page that looks wrong is not timed.
	checked bool
	// failures are the scenarios that did not run to their end so far, and wrong the pages that do not
	// look as they were recorded, skipped those of them that were not timed.
	failures, wrong, skipped []string
	// leftOut are the scenarios that a light has no command for.
	leftOut []string
}

// runTimeout is the longest one run of one page may take, and
// scenarioTimeout the longest one scenario may: past it the scenario
// fails, light is started anew and the run goes on.
const (
	runTimeout      = 10 * time.Minute
	scenarioTimeout = 60 * time.Second
)

// defaultHiddenFPS paces the hidden light as a display would; a hidden
// run without it draws frames as fast as they come, and its CPU means
// nothing.
const defaultHiddenFPS = "60"

// run runs the bench and returns its report.
func (r *runner) run(ctx context.Context) (*Report, error) {
	pages, err := chosenPages(r.pages)
	if err != nil {
		return nil, err
	}
	if err = r.prepare(ctx); err != nil {
		return nil, err
	}
	report := &Report{LoadRule: loadRule, Provenance: Provenance{
		At: time.Now(), Machine: machine(ctx), OS: runtime.GOOS, Arch: runtime.GOARCH, Go: runtime.Version(),
		LoadBegin: loadAverage(ctx), HiddenFPS: r.hiddenFPS, Runs: r.runs, Builds: map[string]Build{},
	}}
	for name, bin := range r.builds() {
		build, buildErr := buildOf(ctx, bin)
		if buildErr != nil {
			return nil, buildErr
		}
		report.Provenance.Builds[name] = build
	}
	if report.Corpus, err = r.corpusState(); err != nil {
		return nil, err
	}

	var samples []sample
	for _, p := range pages {
		got, pageErr := r.runPage(ctx, p)
		if pageErr != nil {
			return nil, pageErr
		}
		samples = append(samples, got...)
	}
	report.Results = aggregate(samples)
	report.Failures, report.Wrong, report.Skipped = r.failures, r.wrong, r.skipped
	report.LeftOut = r.leftOut
	report.Provenance.LoadEnd = loadAverage(ctx)

	return report, nil
}

// prepare builds the replay, makes the logs folder and checks the lights.
func (r *runner) prepare(ctx context.Context) error {
	for _, bin := range r.builds() {
		if _, err := os.Stat(bin); err != nil {
			return fmt.Errorf("bench: no light at %s: %w", bin, err)
		}
	}
	replay, err := buildReplay(ctx, r.root, r.corpus)
	if err != nil {
		return err
	}
	r.replay = replay
	r.logs = filepath.Join(filepath.Dir(r.corpus), "logs")

	return os.MkdirAll(r.logs, 0o750)
}

// builds are the lights measured, by build name.
func (r *runner) builds() map[string]string {
	builds := map[string]string{BuildLight: r.light}
	if r.against != "" {
		builds[BuildAgainst] = r.against
	}

	return builds
}

// corpusState is the corpus's checksums, and what differs from the
// committed list; a recording the corpus lacks is an error.
func (r *runner) corpusState() (CorpusState, error) {
	sums, err := corpusSums(r.corpus, corpus())
	if err != nil {
		return CorpusState{}, err
	}
	state := CorpusState{Sums: sums}
	committed, err := committedSums()
	if err != nil {
		return state, err
	}
	state.Differ = sumsDiffer(sums, committed)

	return state, nil
}

// committedSums is tools/bench/corpus.sum, empty when there is none yet.
func committedSums() (map[string]string, error) {
	f, err := os.Open(filepath.Join("tools", "bench", sumsFile))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	return parseSums(f)
}

// chosenPages are the pages called names, every page for none.
func chosenPages(names []string) ([]Page, error) {
	if len(names) == 0 {
		return corpus(), nil
	}
	var pages []Page
	for _, name := range names {
		p, err := pageNamed(name)
		if err != nil {
			return nil, err
		}
		pages = append(pages, p)
	}

	return pages, nil
}

// buildOrder is the order the builds run in for run i: alternating, so
// that neither always goes first into a warm or a loaded machine.
func buildOrder(i int, against bool) []string {
	if !against {
		return []string{BuildLight}
	}
	if i%2 == 0 {
		return []string{BuildLight, BuildAgainst}
	}

	return []string{BuildAgainst, BuildLight}
}

// runPage serves the page's recording and runs every scenario on each
// of its targets, run by run, build by build.
func (r *runner) runPage(ctx context.Context, p Page) ([]sample, error) {
	dir := filepath.Join(r.corpus, p.Recording)
	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("bench: %s has no recording at %s: run record first", p.Name, dir)
	}
	replayAddress := "127.0.0.1:" + strconv.Itoa(r.replayPort)
	replay, err := startReplay(ctx, r.replay, dir, replayAddress, false)
	if err != nil {
		return nil, err
	}
	defer stop(replay)

	wrong, err := r.checkLooks(ctx, p, replayAddress)
	if err != nil {
		return nil, err
	}
	r.wrong = append(r.wrong, wrong...)
	if r.checked && len(wrong) > 0 {
		r.skipped = append(r.skipped, p.Name)
		return nil, nil
	}

	var samples []sample
	for i := range r.runs {
		for _, build := range buildOrder(i, r.against != "") {
			log.Printf("bench: %s, run %d of %d, %s", p.Name, i+1, r.runs, build)
			got, runErr := r.runOnce(ctx, p, build, i, hostMap(p, replayAddress), filepath.Join(dir, "ca.pem"))
			if runErr != nil {
				return nil, runErr
			}
			samples = append(samples, got...)
		}
	}

	return samples, nil
}

// runOnce runs the scenarios on each target of p in a light of its own:
// a target whose scenario fails is noted, and the next gets a fresh
// light, since a hung one answers nothing more.
func (r *runner) runOnce(ctx context.Context, p Page, build string, i int, hosts, ca string) ([]sample, error) {
	ctx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()

	var samples []sample
	for n, tg := range measured(p) {
		logName := fmt.Sprintf("%s-%s-%d-%d.log", p.Name, build, i+1, n+1)
		got, err := r.runInFreshLight(ctx, tg, build, hosts, ca, logName)
		if err != nil {
			return nil, err
		}
		samples = append(samples, got...)
	}

	return samples, nil
}

// runInFreshLight starts a light, runs the scenarios on one target and
// stops it; a scenario that fails is noted in the failures with the run
// it belongs to, and the target's other scenarios are given up.
func (r *runner) runInFreshLight(ctx context.Context, tg target, build, hosts, ca, logName string) ([]sample,
	error) {
	logFile, err := os.Create(filepath.Join(r.logs, logName))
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

	samples, err := r.runTarget(ctx, s, tg, build)
	if err != nil {
		failure := fmt.Sprintf("%s, %s, %s: %v (light's log: %s)", tg.Name, build, strings.TrimSuffix(logName, ".log"),
			err, logFile.Name())
		log.Printf("bench: failed: %s", failure)
		r.failures = append(r.failures, failure)
		if errors.Is(err, context.DeadlineExceeded) {
			dumpGoroutines(light)
		}
	}

	return samples, nil
}

// dumpGoroutines has a light that answers no more write every goroutine's
// stack to its log, as Go does on SIGQUIT, so that where it waits can be
// read; stop then finds it gone.
func dumpGoroutines(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = cmd.Process.Signal(syscall.SIGQUIT)
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
	}
}

// runTarget loads the target, the load recorded, opens the developer
// tools on the devtools page, and records each scenario that fits.
func (r *runner) runTarget(ctx context.Context, s *driver.Session, tg target, build string) ([]sample, error) {
	if err := s.Navigate(ctx, "about:blank"); err != nil {
		return nil, err
	}
	if err := pause(ctx, 300*time.Millisecond); err != nil {
		return nil, err
	}

	var samples []sample
	loaded, err := loadRecorded(ctx, s, tg.URL)
	for attempt := 1; err != nil && attempt < loadAttempts && isNotReached(err); attempt++ {
		log.Printf("bench: %s was not reached, loading again (%d of %d): %v", tg.Name, attempt+1, loadAttempts, err)
		if err = pause(ctx, time.Second); err != nil {
			return nil, err
		}
		loaded, err = loadRecorded(ctx, s, tg.URL)
	}
	if err != nil {
		return samples, fmt.Errorf("%s: %w", ScenarioLoad, err)
	}
	if r.wants(ScenarioLoad) {
		samples = append(samples, sample{tg.Name, ScenarioLoad, build, loaded})
	}
	if r.wants(ScenarioReload) {
		reloaded, reloadErr := r.reload(ctx, s, tg)
		if reloadErr != nil {
			return samples, fmt.Errorf("%s: %w", ScenarioReload, reloadErr)
		}
		samples = append(samples, sample{tg.Name, ScenarioReload, build, reloaded})
	}

	if tg.Page.Kind == KindDevtools {
		if err = s.SetDevtools(ctx, true, splitFrom); err != nil {
			return samples, err
		}
	}
	field, err := hasField(ctx, s)
	if err != nil {
		return samples, err
	}
	for _, name := range scenarioNames() {
		if isLoad(name) || !r.wants(name) || !scenarioFits(name, tg, field) {
			continue
		}
		got, scenarioErr := r.runOne(ctx, s, name)
		if lacksCommand(scenarioErr) {
			r.leaveOut(tg.Name, name, build)
			continue
		}
		if scenarioErr != nil {
			return samples, fmt.Errorf("%s: %w", name, scenarioErr)
		}
		samples = append(samples, sample{tg.Name, name, build, got})
	}

	return samples, nil
}

// leaveOut notes that build has no command for a scenario, once for all its
// runs.
func (r *runner) leaveOut(target, scenario, build string) {
	left := fmt.Sprintf("%s, %s, %s", target, scenario, build)
	if slices.Contains(r.leftOut, left) {
		return
	}

	log.Printf("bench: left out, as this light has no command for it: %s", left)
	r.leftOut = append(r.leftOut, left)
}

// loadAttempts is how many times a load is tried when the page is not
// reached: a connection the replay dropped, not the page.
const loadAttempts = 3

// loadWindow is how long a load's recording stays open once the page is
// complete: the same time for every page and light, so that what counts
// does not depend on when a burst of work lands. The last restyle seen
// came 2.1 s after (GitHub, light#290) and the next event, a request that
// restyles nothing, at about 5 s: the edge is midway, far from both.
const loadWindow = 3500 * time.Millisecond

// unsettled is how near the window's end a restyle says that the page had
// not settled, so that its load may be cut short.
const unsettled = 500 * time.Millisecond

// loadTimes are what the bench's own clock saw of a load.
type loadTimes struct {
	shown    time.Duration
	complete time.Time
}

// loadRecorded loads address within a recording that stays open for
// loadWindow, and measures it with the time to the page shown and the
// tail.
func loadRecorded(ctx context.Context, s *driver.Session, address string) (measures, error) {
	var times loadTimes
	rec, m, err := recorded(ctx, s, func() error {
		var loadErr error
		times, loadErr = loadAndHold(ctx, s, address, loadWindow)
		return loadErr
	})
	if err != nil {
		return nil, err
	}

	tail := tailOf(rec, times.complete)
	if tail > loadWindow-unsettled {
		log.Printf("bench: %s still restyled %s after its load, as its recording ended", address, tail)
	}
	m[MeasureShown] = ms(times.shown)
	m[MeasureTail] = ms(tail)

	return m, nil
}

// loadAndHold loads address, waits until the page is complete, then for
// window more. The time to the page shown leaves both waits out.
func loadAndHold(ctx context.Context, s *driver.Session, address string, window time.Duration) (loadTimes, error) {
	var times loadTimes
	began := time.Now()
	if err := s.Navigate(ctx, address); err != nil {
		return times, err
	}
	times.shown = time.Since(began)

	if err := s.WaitComplete(ctx); err != nil {
		return times, err
	}
	times.complete = time.Now()

	return times, pause(ctx, window)
}

// tailOf is how long after the page was complete the last frame that
// restyled an element began, 0 when none came after. A frame's At is when
// its costs were read, as the next frame begins, which may be seconds
// later on a page at rest: Took before it is when the frame began. Light
// runs on the bench's machine, so the recording's clock is the bench's.
func tailOf(rec *profiler.Recording, complete time.Time) time.Duration {
	var last time.Duration
	for _, f := range rec.Frames {
		if f.Restyled > 0 {
			last = f.At - f.Took
		}
	}
	tail := rec.Began.Add(last).Sub(complete)

	return max(tail, 0)
}

// isNotReached reports whether err is light saying a page was not
// reached, the connection's fault rather than the page's.
func isNotReached(err error) bool {
	return err != nil && strings.Contains(err.Error(), "was not reached")
}

// reload loads the page a second time in the same light, as a visitor
// coming back to a page or going on to another of its site does: what
// the light kept of the first load shows in the time to shown.
func (r *runner) reload(ctx context.Context, s *driver.Session, tg target) (measures, error) {
	ctx, cancel := context.WithTimeout(ctx, scenarioTimeout)
	defer cancel()

	if err := s.Navigate(ctx, "about:blank"); err != nil {
		return nil, err
	}

	return loadRecorded(ctx, s, tg.URL)
}

// runOne records one scenario within its time.
func (r *runner) runOne(ctx context.Context, s *driver.Session, name string) (measures, error) {
	ctx, cancel := context.WithTimeout(ctx, scenarioTimeout)
	defer cancel()

	if err := readyScenario(ctx, s, name); err != nil {
		return nil, err
	}

	_, got, err := recorded(ctx, s, func() error {
		return runScenario(ctx, s, name)
	})

	return got, err
}

// wants reports whether the run includes the scenario: every one unless
// some were named.
func (r *runner) wants(scenario string) bool {
	if len(r.scenarios) == 0 {
		return true
	}
	for _, name := range r.scenarios {
		if name == scenario {
			return true
		}
	}

	return false
}

// recorded runs do within a recording of the frames, and answers the
// recording with its measures.
func recorded(ctx context.Context, s *driver.Session, do func() error) (*profiler.Recording, measures, error) {
	if err := s.StartRecording(ctx, "frames"); err != nil {
		return nil, nil, err
	}
	doErr := do()
	data, stopErr := s.StopRecording(ctx)
	if doErr != nil {
		return nil, nil, doErr
	}
	if stopErr != nil {
		return nil, nil, stopErr
	}

	rec, cpu, err := profiler.Open(data)
	if err != nil {
		return nil, nil, err
	}
	m, err := measureRecording(rec, cpu)

	return rec, m, err
}

// startLightLogging is startLight with light's output written to w.
func startLightLogging(ctx context.Context, bin, listens, hostMap, ca string, env []string, w *os.File) (*exec.Cmd,
	error) {
	args := []string{"drive", "--address", listens, "--host-map", hostMap, "--trust-ca", ca}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = append(append(os.Environ(), "EMBER_HIDDEN=1"), env...)
	cmd.Stderr = w
	cmd.Stdout = w
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("bench: starting light: %w", err)
	}
	if err := driver.Wait(ctx, "http://"+listens); err != nil {
		stop(cmd)
		return nil, fmt.Errorf("%w (its log: %s)", err, w.Name())
	}

	return cmd, nil
}

// splitList reads a comma-separated list of names, none for "".
func splitList(list string) []string {
	if strings.TrimSpace(list) == "" {
		return nil
	}
	var names []string
	for _, name := range strings.Split(list, ",") {
		names = append(names, strings.TrimSpace(name))
	}

	return names
}
