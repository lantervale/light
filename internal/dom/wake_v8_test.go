//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"
	"time"

	"github.com/lantervale/light/internal/dom"
)

func TestAnAnswerLandingOffTheFrameWakesTheHost(t *testing.T) {
	s := &scripted{t: t, answers: map[string]dom.Response{
		"https://site.test/data": {Status: 200, Body: []byte("yes")},
	}}
	woken := make(chan struct{}, 8)
	s.start(`<script>fetch("/data").then((r) => r.text()).then((text) => { window.got = text })</script>`,
		dom.Host{Wake: func() { woken <- struct{}{} }})

	select {
	case <-woken:
	case <-time.After(waitAtMost):
		t.Fatal("the answer landed and woke nothing: a host drawing on demand would never run its frame")
	}
	s.frames("the answer", func() bool { return s.eval(`window.got`) == "yes" })
}

func TestATimerDueLaterIsNextAtItsTime(t *testing.T) {
	s := run(t, `<script>setTimeout(() => {}, 5000); setInterval(() => {}, 60000)</script>`)
	s.rt.Frame()

	now, at := s.rt.Next()

	if now {
		t.Fatal("a timer due in 5 s asks for the next frame at once")
	}
	if until := time.Until(at); until < 3*time.Second || until > 5*time.Second {
		t.Errorf("the next frame is asked in %s, not at the 5 s timer", until)
	}
}

func TestAFrameCallbackIsNextAtOnce(t *testing.T) {
	s := run(t, `<script>requestAnimationFrame(function again() { requestAnimationFrame(again) })</script>`)
	s.rt.Frame()

	now, _ := s.rt.Next()

	if !now {
		t.Error("an animation frame callback waits for a wake")
	}
}

// TestATimerSetOnceItsCallbackEndedIsWaitedFor: what a callback leaves to a promise, or to an observer,
// runs after it. A page at rest sleeps until the timer set there, and not past it.
func TestATimerSetOnceItsCallbackEndedIsWaitedFor(t *testing.T) {
	for name, script := range map[string]string{
		"in the callback":      `setTimeout(() => setTimeout(done, 5000), 1)`,
		"after an await":       `(async () => { await wait(1); await wait(5000); done(); })()`,
		"by a promise":         `setTimeout(() => Promise.resolve().then(() => setTimeout(done, 5000)), 1)`,
		"by promises in a row": `setTimeout(async () => { for (let i = 0; i < 9; i++) await i; setTimeout(done, 5000); }, 1)`,
		"in a frame callback":  `requestAnimationFrame(async () => { await 0; setTimeout(done, 5000); })`,
		"by an observer": `new MutationObserver(() => setTimeout(done, 5000)).observe(document.body, { attributes: true });
			setTimeout(() => document.body.setAttribute("a", ""), 1)`,
		"by an observer of sizes": `const seen = new ResizeObserver(() => setTimeout(done, 5000));
			setTimeout(() => seen.observe(document.body), 1)`,
		"by another's promise": `setInterval(() => {}, 60000);
			setTimeout(() => Promise.resolve().then(() => setTimeout(done, 5000)), 1)`,
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<body><script>
				const done = () => {};
				const wait = (ms) => new Promise((ended) => setTimeout(ended, ms));
				`+script+`
			</script>`)
			left := s.sleepsAfter(time.Second)

			if left < 4*time.Second || left > 5*time.Second+cpuTick {
				t.Errorf("the page sleeps for %s, want about 5 s", left)
			}
		})
	}
}

// sleepsAfter draws the frames that the page asks for, each at its time, as a window at rest does, and
// is how long it sleeps then: the first wait longer than soon, 0 where it asks for none.
func (s *scripted) sleepsAfter(soon time.Duration) time.Duration {
	s.t.Helper()
	for range 1000 {
		s.rt.Frame()
		now, at := s.rt.Next()
		left := time.Until(at)
		switch {
		case now:
		case at.IsZero():
			return 0
		case left > soon:
			return left
		default:
			time.Sleep(left)
		}
	}
	s.t.Fatal("the page never comes to rest")

	return 0
}
