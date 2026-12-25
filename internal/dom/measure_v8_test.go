//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gobold"
)

// lateFile serves what write writes, once send is called: send returns
// when the answer is written.
func lateFile(t *testing.T, write func(http.ResponseWriter)) (string, func()) {
	t.Helper()
	release := make(chan struct{})
	sent := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		<-release
		write(w)
		close(sent)
	}))
	t.Cleanup(srv.Close)

	send := func() {
		close(release)
		<-sent
	}
	return srv.URL, send
}

// widths is a script that measures #measured again and again for 300 ms,
// changing nothing, and says each width it saw.
const widths = `(() => {
	const measured = document.getElementById("measured");
	const seen = new Set();
	const end = performance.now() + 300;
	while (performance.now() < end) {
		seen.add(measured.getBoundingClientRect().width);
	}
	return [...seen].join();
})()`

// measuresOnce checks that a script sees one width of #measured while a
// file it waits for comes, and that a frame then shows the file.
func measuresOnce(t *testing.T, s *scripted, send func()) {
	t.Helper()
	s.layout()
	before := s.eval(`String(document.getElementById("measured").getBoundingClientRect().width)`)

	send()
	during := s.eval(widths)
	if during != before {
		t.Errorf("one script measured %s, and %s before the file came", during, before)
	}

	s.frames("the file in a frame", func() bool { return s.eval(widths) != before })
	after := s.eval(widths)
	if strings.Contains(after, ",") {
		t.Errorf("once the file is there, one script measured %s", after)
	}
}

func TestAScriptMeasuresOneFontWhileAnotherComes(t *testing.T) {
	address, send := lateFile(t, func(w http.ResponseWriter) { _, _ = w.Write(gobold.TTF) })
	s := run(t, `<style>
		@font-face { font-family: Late; src: url(`+address+`/late.ttf); }
		#measured { font-family: Late, monospace; }
		</style><span id="measured">iiiiiiii</span>`)

	measuresOnce(t, s, send)
}

func TestAScriptMeasuresAnImageAsTheLastFrameHadIt(t *testing.T) {
	picture := image.NewGray(image.Rect(0, 0, 90, 40))
	address, send := lateFile(t, func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "image/png")
		_ = png.Encode(w, picture)
	})
	s := run(t, `<img id="measured" src="`+address+`/late.png">`)

	measuresOnce(t, s, send)
}
