//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"golang.org/x/image/font/gofont/gobold"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/pkg/fetch"
)

// heldFont serves a font that answers once release is closed: with the
// font at /late.ttf, with a 404 elsewhere.
func heldFont(t *testing.T) (string, chan struct{}) {
	t.Helper()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
		if r.URL.Path != "/late.ttf" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(gobold.TTF)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, release
}

// tellsLoad notes when the page is told load, and the width of #text then.
const tellsLoad = `<script>
	window.told = "no";
	addEventListener("load", () => {
		told = String(document.getElementById("text").getBoundingClientRect().width);
	});
</script>`

func TestLoadWaitsForTheFontsOfThePagesText(t *testing.T) {
	for name, file := range map[string]string{
		"a font that comes":   "/late.ttf",
		"a font that is gone": "/gone.ttf",
	} {
		address, release := heldFont(t)
		s := run(t, `<style>
			@font-face { font-family: Late; src: url(`+address+file+`); }
			#text { font-family: Late, monospace; }
			</style><span id="text">iiiiiiii</span>`+tellsLoad)

		for range 20 {
			s.rt.Frame()
			s.layout()
		}
		if got := s.eval(`told`); got != "no" {
			t.Errorf("%s: load was told while it was on its way", name)
		}
		now, at := s.rt.Next()
		if !now && at.IsZero() {
			t.Errorf("%s: no frame is asked for while load waits: a host drawing on demand may never tell it", name)
		}

		close(release)
		s.frames(name+", load", func() bool { return s.eval(`told`) != "no" })
		want := s.eval(`String(document.getElementById("text").getBoundingClientRect().width)`)
		if got := s.eval(`told`); got != want {
			t.Errorf("%s: at load the text is %s wide, and %s after", name, got, want)
		}
	}
}

func TestLoadDoesNotWaitForAFontNoTextUses(t *testing.T) {
	address, release := heldFont(t)
	defer close(release)
	s := run(t, `<style>
		@font-face { font-family: Late; src: url(`+address+`/late.ttf); }
		</style><span id="text">iiiiiiii</span>`+tellsLoad)

	s.frames("load", func() bool { return s.eval(`told`) != "no" })
}

func TestAPageThatIsLoadedAsksForNoFrame(t *testing.T) {
	s := run(t, `<span id="text">iiiiiiii</span>`+tellsLoad)
	s.frames("load", func() bool { return s.eval(`told`) != "no" })
	s.rt.Frame()

	if now, at := s.rt.Next(); now || time.Until(at) > 0 {
		t.Errorf("a page at rest asks for a frame: now %v, at %v", now, at)
	}
}

// TestALoadThatLostAFontTellsOnlyWhoAsked asks for two fonts at once: one is lost at once, and the other is still on
// its way then.
func TestALoadThatLostAFontTellsOnlyWhoAsked(t *testing.T) {
	address, release := heldFont(t)
	s := &scripted{t: t}
	s.start(`<style>@font-face { font-family: Late; src: url(`+address+`/late.ttf); }</style><script>
		const told = [];
		for (const type of ["unhandledrejection", "rejectionhandled"]) {
			addEventListener(type, () => told.push(type));
		}
		const lost = new FontFace("Lost", "url(https://fonts.test/gone.ttf)");
		document.fonts.add(lost);
		document.fonts.load("12px Lost, Late").catch((error) => told.push(error.name));
	</script>`, dom.Host{Fetch: func(q dom.Request, done func(dom.Response)) func() {
		go done(dom.Response{Status: http.StatusNotFound, Address: q.Address, Kind: string(fetch.Shared)})

		return func() {}
	}})

	s.until(`lost.status === "error"`)
	for range 20 {
		s.rt.Frame()
		s.layout()
	}
	assert.Empty(t, s.eval(`told.join(" ")`), "the other font is on its way")

	close(release)
	s.until(`told.length > 0`)
	for range 20 {
		s.rt.Frame()
	}
	assert.Equal(t, "NetworkError", s.eval(`told.join(" ")`))
}
