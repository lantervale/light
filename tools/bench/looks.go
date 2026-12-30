package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/lantervale/light/tools/internal/driver"
	"github.com/lantervale/light/tools/internal/layout"
)

// looksFile lies beside a recording's answers and keeps how its pages look as they should.
const looksFile = "looks.json"

// look is how a page is laid out, in two numbers that a page laid out wrongly does not keep: its
// elements, and those taken out of the flow.
type look struct {
	Elements   int `json:"elements"`
	Positioned int `json:"positioned"`
}

// lookSettle is what a page has after its load before it is looked at, for what it adds late.
const lookSettle = 3 * time.Second

// sameWithin is how many of a small number may differ by themselves.
const sameWithin = 3

// differs reports whether l is not the look kept: by more than a tenth of either number.
func (l look) differs(kept look) bool {
	apart := func(a, b int) bool {
		return max(a, b)-min(a, b) > max(sameWithin, max(a, b)/10)
	}

	return apart(l.Elements, kept.Elements) || apart(l.Positioned, kept.Positioned)
}

func (l look) String() string {
	return fmt.Sprintf("%d of %d elements out of the flow", l.Positioned, l.Elements)
}

// looksKept are the looks beside the recording in dir, by target, empty for a recording from before
// they were kept.
func looksKept(dir string) (map[string]look, error) {
	kept := map[string]look{}
	data, err := os.ReadFile(filepath.Join(dir, looksFile))
	if errors.Is(err, os.ErrNotExist) {
		return kept, nil
	}
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(data, &kept)

	return kept, err
}

func keepLooks(dir string, looks map[string]look) error {
	data, err := json.MarshalIndent(looks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, looksFile), data, 0o600)
}

// looker loads pages from their recordings, served at address, in lights driven at listens.
type looker struct {
	corpus, address, listens string
}

// at loads each target of p once in the light at bin, and is how they look.
func (l looker) at(ctx context.Context, p Page, bin string) (map[string]look, error) {
	ctx, cancel := context.WithTimeout(ctx, pageTimeout)
	defer cancel()

	ca := filepath.Join(l.corpus, p.Recording, "ca.pem")
	light, err := startLight(ctx, bin, l.listens, hostMap(p, l.address), ca, nil)
	if err != nil {
		return nil, err
	}
	defer stop(light)

	s, err := driver.New(ctx, "http://"+l.listens)
	if err != nil {
		return nil, err
	}
	defer func() { _ = s.Close(ctx) }()
	if err = s.SetWindowRect(ctx, windowWidth, windowHeight); err != nil {
		return nil, err
	}

	looks := map[string]look{}
	for _, tg := range measured(p) {
		if looks[tg.Name], err = lookAt(ctx, s, tg.URL, lookSettle); err != nil {
			return nil, fmt.Errorf("bench: looking at %s: %w", tg.Name, err)
		}
	}

	return looks, nil
}

func lookAt(ctx context.Context, s *driver.Session, address string, settle time.Duration) (look, error) {
	if err := s.Navigate(ctx, address); err != nil {
		return look{}, err
	}
	if err := s.WaitComplete(ctx); err != nil {
		return look{}, err
	}
	if err := pause(ctx, settle); err != nil {
		return look{}, err
	}

	seen, err := layout.Of(ctx, s)

	return look{Elements: seen.Elements, Positioned: seen.Positioned}, err
}

// wrongLooks says of each target that does not look as kept in the light called build.
func wrongLooks(p Page, build string, kept, seen map[string]look) []string {
	var wrong []string
	for _, tg := range measured(p) {
		was, known := kept[tg.Name]
		if is := seen[tg.Name]; known && is.differs(was) {
			wrong = append(wrong, fmt.Sprintf("%s, %s: %s, its recording has %s", tg.Name, build, is, was))
		}
	}

	return wrong
}

// checkLooks loads p once in each light before it is timed, and is what does not look as its recording
// does: the times of a page that is laid out wrongly are those of another page. The replay is up.
func (r *runner) checkLooks(ctx context.Context, p Page, address string) ([]string, error) {
	kept, err := looksKept(filepath.Join(r.corpus, p.Recording))
	if err != nil {
		return nil, err
	}
	if len(kept) == 0 {
		log.Printf("bench: nothing says how %s should look: run looks with a light that shows it right", p.Name)
		return nil, nil
	}

	from := looker{corpus: r.corpus, address: address, listens: "127.0.0.1:" + strconv.Itoa(r.driverPort)}
	var wrong []string
	for _, build := range buildOrder(0, r.against != "") {
		seen, lookErr := from.at(ctx, p, r.builds()[build])
		if lookErr != nil {
			return nil, lookErr
		}
		wrong = append(wrong, wrongLooks(p, build, kept, seen)...)
	}
	for _, says := range wrong {
		log.Printf("bench: LOOKS WRONG: %s", says)
	}

	return wrong, nil
}

// sayUnchecked names the pages that a check left out, last, where it is read. A check of nothing fails.
func sayUnchecked(w io.Writer, report *Report) error {
	if len(report.Skipped) == 0 {
		return nil
	}

	says := "\n**NOT CHECKED, as they look wrong: " + strings.Join(report.Skipped, ", ") + "**\n"
	nothing := len(report.Results) == 0
	if nothing {
		says += "No page was timed: the check fails.\n"
	}
	if _, err := io.WriteString(w, says); err != nil {
		return err
	}
	if nothing {
		return errNothingChecked
	}

	return nil
}

// keep looks at the pages of p's recording as it is served again, and keeps how they look beside it.
func (r *recorder) keep(ctx context.Context, p Page) error {
	dir := filepath.Join(r.corpus, p.Recording)
	address := "127.0.0.1:" + strconv.Itoa(r.replayPort)
	replay, err := startReplay(ctx, r.replay, dir, address, false)
	if err != nil {
		return err
	}
	defer stop(replay)

	from := looker{corpus: r.corpus, address: address, listens: "127.0.0.1:" + strconv.Itoa(r.driverPort)}
	looks := map[string]look{}
	for _, on := range corpus() {
		if on.Recording != p.Recording {
			continue
		}
		seen, lookErr := from.at(ctx, on, r.light)
		if lookErr != nil {
			return lookErr
		}
		for name, one := range seen {
			looks[name] = one
			log.Printf("bench: %s looks right with %s", name, one)
		}
	}

	return keepLooks(dir, looks)
}

// looks keeps how the pages named look, every recording's with none, without recording them again.
func (r *recorder) looks(ctx context.Context, names []string) error {
	chosen, err := chosenRecordings(corpus(), names)
	if err != nil {
		return err
	}
	if r.replay, err = buildReplay(ctx, r.root, r.corpus); err != nil {
		return err
	}

	for _, p := range chosen {
		if err = r.keep(ctx, p); err != nil {
			return err
		}
	}

	return nil
}
