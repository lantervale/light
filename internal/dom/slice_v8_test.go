//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/internal/dom"
)

func TestTheHostSaysHowLongOfAFrameTimersRun(t *testing.T) {
	const threeTimers = `<script>
		window.ran = 0;
		const work = () => {
			const end = performance.now() + 20;
			while (performance.now() < end);
			ran++;
		};
		addEventListener("go", () => { for (let i = 0; i < 3; i++) setTimeout(work, 0); });
	</script>`
	for name, want := range map[string]struct {
		slice time.Duration
		ran   string
	}{
		"by default the first fills the frame":  {0, "1"},
		"a longer slice holds all three timers": {time.Minute, "3"},
	} {
		t.Run(name, func(t *testing.T) {
			s := &scripted{t: t, answers: map[string]dom.Response{}}
			s.start(threeTimers, dom.Host{Slice: want.slice})
			s.rt.Fire(nil, "go", nil)
			time.Sleep(5 * time.Millisecond)
			s.rt.Frame()

			if ran := s.eval(`ran`); ran != want.ran {
				t.Fatalf("%s timers ran in one frame, want %s", ran, want.ran)
			}
		})
	}
}

func TestAPageOverTheMemoryItsHostGivesIsStopped(t *testing.T) {
	s := &scripted{t: t, answers: map[string]dom.Response{}}
	s.start(`<script>
		const hoard = [];
		while (hoard.length < 200000) hoard.push("x".repeat(1024) + hoard.length);
		window.done = true;
	</script>`, dom.Host{Memory: 32 << 20})

	for _, m := range s.console {
		if strings.Contains(m.Text, "too much memory") {
			return
		}
	}
	t.Fatalf("the console says %v", s.console)
}
