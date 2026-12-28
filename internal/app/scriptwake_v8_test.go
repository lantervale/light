//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // reaches the screen's window

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// askedAt runs frames until the screen asks for none at once, and gives
// the time it asks for one at.
func (s *shown) askedAt() time.Time {
	s.t.Helper()
	for range 400 {
		s.frame()
		now, at := s.win.TakeFrameRequest()
		if !now {
			return at
		}
	}
	s.t.Fatal("the screen asks for a frame every frame")
	return time.Time{}
}

func TestAPageTimerAsksForAFrameAtItsTimeNotEachFrame(t *testing.T) {
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<title>Timer</title><p id="log">none</p>
			<script>setTimeout(() => { document.getElementById("log").textContent = "fired" }, 5000);
			setInterval(() => {}, 60000)</script>`),
	})
	s := show(t)
	s.visit(srv.URL + "/")

	at := s.askedAt()
	until := time.Until(at)

	assert.Greater(t, until, 3*time.Second, "a timer due in 5 s asks for no frame before its time")
	assert.LessOrEqual(t, until, 5*time.Second)
}

// systemTick is how far apart the time a frame is asked at and the page's own
// may stand on Windows, where time.Now moves by the system's timer tick.
const systemTick = 16 * time.Millisecond

func TestAPageTimerFiresInTheFrameAskedAtItsTime(t *testing.T) {
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<title>Timer</title><p id="log">none</p>
			<script>setTimeout(() => { document.getElementById("log").textContent = "fired" }, 300)</script>`),
	})
	s := show(t)
	s.visit(srv.URL + "/")
	at := s.askedAt()
	if at.IsZero() {
		t.Fatal("the timer asked for no frame: it would wait for a wake")
	}

	time.Sleep(time.Until(at))
	log := s.doc.Frame(s.host).ByID("log")
	for s.frame(); log.Text() != "fired" && time.Since(at) < systemTick; {
		s.frame()
	}

	assert.Equal(t, "fired", log.Text(), "the frame asked at the timer's time runs it")
}
