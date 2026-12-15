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
