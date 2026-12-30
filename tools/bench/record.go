package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/lantervale/light/tools/internal/driver"
)

// recorder records the corpus: the live sites through tools/replay in its
// record mode, with a light driven through each page, and ember's kit
// pages by exporting them.
type recorder struct {
	// root is light's folder, corpus the folder the recordings go in and
	// light the binary driven; replay is the replay tool, built once a
	// record into the corpus folder.
	root, corpus, light, replay string
	replayPort, driverPort      int
}

// pageTimeout is the longest one page's recording may take.
const pageTimeout = 4 * time.Minute

// pauses are how long a walk rests at each stop, and how long a page is
// left after its last scroll, for what it fetches late.
type pauses struct {
	scroll, settle time.Duration
}

// recordingPauses are a recording's pauses.
func recordingPauses() pauses {
	return pauses{scroll: 200 * time.Millisecond, settle: 8 * time.Second}
}

// record records the pages named, every recording of the corpus with
// none, with how it looks, then writes the corpus's sums.
func (r *recorder) record(ctx context.Context, names []string) error {
	pages := corpus()
	chosen, err := chosenRecordings(pages, names)
	if err != nil {
		return err
	}
	if r.replay, err = buildReplay(ctx, r.root, r.corpus); err != nil {
		return err
	}

	for _, p := range chosen {
		log.Printf("bench: recording %s", p.Recording)
		if err = r.recordPage(ctx, p); err != nil {
			return err
		}
		if err = r.keep(ctx, p); err != nil {
			return err
		}
	}

	return writeSums(r.corpus, pages)
}

// chosenRecordings are the recordings of the pages called names, every
// one with none; a page on another's recording means that recording.
func chosenRecordings(pages []Page, names []string) ([]Page, error) {
	if len(names) == 0 {
		return recordings(pages), nil
	}

	var chosen []Page
	seen := map[string]bool{}
	for _, name := range names {
		p, err := pageNamed(name)
		if err != nil {
			return nil, err
		}
		if seen[p.Recording] {
			continue
		}
		seen[p.Recording] = true
		owner, _ := pageNamed(p.Recording)
		chosen = append(chosen, owner)
	}

	return chosen, nil
}

// recordPage records one page into its folder of the corpus, anew.
func (r *recorder) recordPage(ctx context.Context, p Page) error {
	ctx, cancel := context.WithTimeout(ctx, pageTimeout)
	defer cancel()

	dir := filepath.Join(r.corpus, p.Recording)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	if p.Kind == KindKit {
		return recordKit(ctx, r.root, dir)
	}

	return r.recordSite(ctx, p, dir)
}

// recordSite starts the replay recording into dir, drives a light through
// the page, in the window the scenarios run in so the same pictures are
// asked for, and stops both.
func (r *recorder) recordSite(ctx context.Context, p Page, dir string) error {
	replayAddress := "127.0.0.1:" + strconv.Itoa(r.replayPort)
	replay, err := startReplay(ctx, r.replay, dir, replayAddress, true)
	if err != nil {
		return err
	}
	defer stop(replay)

	listens := "127.0.0.1:" + strconv.Itoa(r.driverPort)
	light, err := startLight(ctx, r.light, listens, hostMap(p, replayAddress), filepath.Join(dir, "ca.pem"), nil)
	if err != nil {
		return err
	}
	defer stop(light)

	s, err := driver.New(ctx, "http://"+listens)
	if err != nil {
		return err
	}
	defer func() { _ = s.Close(ctx) }()
	if err = s.SetWindowRect(ctx, windowWidth, windowHeight); err != nil {
		return err
	}

	for _, tg := range measured(p) {
		if err = exercise(ctx, s, tg, recordingPauses()); err != nil {
			return err
		}
	}

	return nil
}

// exercise loads a target and puts it through what the bench will: a
// walk down the page and every scenario that fits, so that what the page
// fetches on a scroll, a hover or a narrower window is kept too; then it
// lets the page settle.
func exercise(ctx context.Context, s *driver.Session, tg target, rest pauses) error {
	if err := walkPage(ctx, s, tg.URL, pauses{scroll: rest.scroll}); err != nil {
		return err
	}
	field, err := hasField(ctx, s)
	if err != nil {
		return err
	}
	for _, name := range scenarioNames() {
		if isLoad(name) || name == ScenarioRest || name == ScenarioDevtools ||
			!scenarioFits(name, tg, field) {
			continue
		}
		if err = runScenario(ctx, s, name); err != nil {
			return fmt.Errorf("bench: %s while recording: %w", name, err)
		}
	}

	return pause(ctx, rest.settle)
}

// buildReplay builds tools/replay into the corpus folder, so that the
// bench runs and stops the binary itself: a go run in between keeps
// running once told to stop.
func buildReplay(ctx context.Context, root, corpus string) (string, error) {
	if err := os.MkdirAll(corpus, 0o750); err != nil {
		return "", err
	}
	bin, err := filepath.Abs(filepath.Join(corpus, "replay"))
	if err != nil {
		return "", err
	}

	cmd := exec.CommandContext(ctx, "go", "build", "-o", bin, "./tools/replay")
	cmd.Dir = root
	if msg, buildErr := cmd.CombinedOutput(); buildErr != nil {
		return "", fmt.Errorf("bench: building the replay: %w: %s", buildErr, msg)
	}

	return bin, nil
}

// startReplay runs the replay tool bin on dir at listen, recording or
// replaying, and returns once it listens.
func startReplay(ctx context.Context, bin, dir, listen string, record bool) (*exec.Cmd, error) {
	args := []string{"-dir", dir, "-listen", listen}
	if record {
		args = append(args, "-record")
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("bench: starting the replay: %w", err)
	}

	if err := waitForPort(ctx, listen); err != nil {
		stop(cmd)
		return nil, err
	}

	return cmd, nil
}

// startLight runs the light binary driven at listens, finding the page's
// hosts through hostMap with the replay's authority trusted, with env
// added to the environment, and returns once it answers.
func startLight(ctx context.Context, bin, listens, hostMap, ca string, env []string) (*exec.Cmd, error) {
	args := []string{"drive", "--address", listens, "--host-map", hostMap, "--trust-ca", ca}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = append(append(os.Environ(), "EMBER_HIDDEN=1"), env...)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("bench: starting light: %w", err)
	}

	if err := driver.Wait(ctx, "http://"+listens); err != nil {
		stop(cmd)
		return nil, err
	}

	return cmd, nil
}

// stop ends a process the bench started.
func stop(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = cmd.Process.Signal(os.Interrupt)
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		<-done
	}
}

// waitForPort dials address until something listens, or ctx ends.
func waitForPort(ctx context.Context, address string) error {
	for {
		dialer := &net.Dialer{Timeout: time.Second}
		conn, err := dialer.DialContext(ctx, "tcp", address)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("bench: nothing listens at %s: %w", address, ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// walkPage loads address, scrolls through it a viewport at a time so what
// the page fetches as it comes into view is fetched, and leaves it settle.
func walkPage(ctx context.Context, s *driver.Session, address string, rest pauses) error {
	if err := s.Navigate(ctx, address); err != nil {
		return err
	}
	if err := s.WaitComplete(ctx); err != nil {
		return err
	}

	height, viewport, err := pageHeights(ctx, s)
	if err != nil {
		return err
	}
	for _, y := range scrollStops(height, viewport) {
		if _, err = s.Execute(ctx, "window.scrollTo(0, arguments[0])", y); err != nil {
			return err
		}
		if err = pause(ctx, rest.scroll); err != nil {
			return err
		}
	}
	if _, err = s.Execute(ctx, "window.scrollTo(0, 0)"); err != nil {
		return err
	}

	return pause(ctx, rest.settle)
}

// pause waits for d, or ctx's end.
func pause(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// pageHeights are the page's whole height and its viewport's.
func pageHeights(ctx context.Context, s *driver.Session) (float64, float64, error) {
	raw, err := s.Execute(ctx, "return [document.documentElement.scrollHeight, window.innerHeight]")
	if err != nil {
		return 0, 0, err
	}

	var heights []float64
	if err = unmarshal(raw, &heights); err != nil || len(heights) != 2 {
		return 0, 0, errors.New("bench: the page's heights did not come as two numbers: " + string(raw))
	}

	return heights[0], heights[1], nil
}

// scrollStops are the offsets a walk down a page of height stops at, a
// viewport at a time, the last at the bottom.
func scrollStops(height, viewport float64) []float64 {
	if viewport <= 0 || height <= viewport {
		return nil
	}

	var stops []float64
	for y := viewport; y < height; y += viewport {
		stops = append(stops, y)
	}

	return stops
}
