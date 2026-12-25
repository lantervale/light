//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/font/gofont/gobold"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/pkg/httpcache"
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

func TestAScriptReadsAnImportedSheetThatCameBeforeTheNextFrame(t *testing.T) {
	address, send := lateFile(t, func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "text/css")
		_, _ = w.Write([]byte(`#text { position: fixed }`))
	})
	s := run(t, `<style>@import "`+address+`/late.css";</style><span id="text">text</span>`)
	const position = `getComputedStyle(document.getElementById("text")).position`
	if got := s.eval(position); got != "static" {
		t.Fatalf("before the sheet came the text is %s", got)
	}

	send()
	deadline := time.Now().Add(5 * time.Second)
	for s.eval(position) != "fixed" && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	if got := s.eval(position); got != "fixed" {
		t.Errorf("the imported sheet is there and the text is %s", got)
	}
}

func TestTheNextPageMeasuresWithTheFontOfThePageBefore(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "max-age=3600")
		_, _ = w.Write(gobold.TTF)
	}))
	t.Cleanup(srv.Close)
	fonts := httpcache.New(1<<20, time.Now)
	page := `<style>
		@font-face { font-family: Kept; src: url(` + srv.URL + `/kept.ttf); }
		#text { font-family: Kept, monospace; }
		</style><span id="text">iiiiiiii</span><script>
		window.first = String(document.getElementById("text").getBoundingClientRect().width);
		</script>`

	open := func() *scripted {
		s := &scripted{t: t, fonts: fonts}
		s.start(page, dom.Host{})
		s.frames("the page's font", func() bool { return s.eval(`document.fonts.status`) == "loaded" })
		return s
	}
	const width = `String(document.getElementById("text").getBoundingClientRect().width)`

	one := open()
	if one.eval(`first`) == one.eval(width) {
		t.Fatal("the first page has its font at once, though nothing kept it")
	}
	two := open()
	if got, want := two.eval(`first`), two.eval(width); got != want {
		t.Errorf("the next page's script measures %s, and %s once drawn", got, want)
	}
}
