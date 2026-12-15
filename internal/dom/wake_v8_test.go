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
