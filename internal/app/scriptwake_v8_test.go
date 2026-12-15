//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // reaches the screen's window

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPageWithScriptWorkLeftAsksForTheNextFrame(t *testing.T) {
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<title>Timer</title><p id="log">none</p>
			<script>setTimeout(() => { document.getElementById("log").textContent = "fired" }, 150)</script>`),
	})
	s := show(t)
	s.visit(srv.URL + "/")
	s.win.TakeFrameRequest()

	s.frame()
	now, _ := s.win.TakeFrameRequest()

	assert.True(t, now, "a timer is due later: the frame asks for the next one, or the timer waits for a wake")

	s.until("the timer fired", func() bool {
		log := s.doc.Frame(s.host).ByID("log")
		return log != nil && log.Text() == "fired"
	})
}
