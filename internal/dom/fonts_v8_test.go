//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/font/gofont/gobold"
)

func TestDocumentFontsTellsScriptsOfThePagesFontsAsTheyLand(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
		if r.URL.Path == "/heavy.ttf" {
			_, _ = w.Write(gobold.TTF)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	s := run(t, `<style>
		@font-face { font-family: Heavy; src: url(`+srv.URL+`/heavy.ttf); }
		@font-face { font-family: Gone; src: url(`+srv.URL+`/gone.woff2); }
		p { font-family: Heavy, sans-serif; }</style><p><span id="text">text</span></p><script>
		window.log = [];
		document.fonts.addEventListener("loading", () => log.push("loading"));
		document.fonts.onloadingdone = () => log.push("done");
		document.fonts.ready.then((set) => log.push("ready " + set.status + " " + (set === document.fonts)));
		document.fonts.load("16px Heavy").then((faces) => log.push("loaded " + faces.length));
		document.fonts.load("bold 16px Gone", "abc").catch((e) => log.push("gone " + e.name));
	</script>`)
	if got := s.eval(`[document.fonts.status, document.fonts.check("16px Heavy"), document.fonts.check("16px serif"),
		document.fonts instanceof FontFaceSet].join()`); got != "loading,false,true,true" {
		t.Errorf("while the font is on its way: %s", got)
	}
	plain := s.page.Doc.BorderBox(s.byID("text")).W
	close(release)
	s.frames("the fonts' end", func() bool {
		told := s.eval(`log.join()`)
		return strings.Contains(told, "ready") && strings.Contains(told, "gone")
	})
	// Heavy's load() answers as Heavy lands, loadingdone once Gone failed
	// too: the two fonts land in either order, and so are these told.
	told := s.eval(`(() => {
		const told = log.filter((said) => said !== "gone NetworkError");
		return [told[0], ...told.slice(1).sort()].join();
	})()`)
	if told != "loading,done,loaded 1,ready loaded true" {
		t.Errorf("the page was told %s", told)
	}
	if got := s.eval(
		`[document.fonts.status, document.fonts.check("16px Heavy"), document.fonts.check("16px Gone")].join()`,
	); got != "loaded,true,false" {
		t.Errorf("once the fonts are there: %s", got)
	}
	if heavy := s.page.Doc.BorderBox(s.byID("text")).W; heavy <= plain {
		t.Errorf("the text is %v wide in the page's font, %v before", heavy, plain)
	}
	if got := s.eval(
		`let threw = ""; try { document.fonts.check("Heavy") } catch (e) { threw = e.name } threw`,
	); got != "SyntaxError" {
		t.Errorf("a font that is no font value throws %q", got)
	}
	if got := s.eval(`let later = "no"; document.fonts.ready.then(() => { later = "yes" }); later`); got != "no" {
		t.Errorf("ready answered within the script: %s", got)
	}
	s.frames("ready of a page whose fonts are there", func() bool { return s.eval(`later`) == "yes" })
}

func TestFontsReadyAskedWhileAFontCameBetweenTwoFramesIsAnswered(t *testing.T) {
	release, came := make(chan struct{}), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		defer close(came)
		<-release
		_, _ = w.Write(gobold.TTF)
	}))
	t.Cleanup(srv.Close)
	s := run(t, `<style>@font-face { font-family: Heavy; src: url(`+srv.URL+`/heavy.ttf); }
		p { font-family: Heavy; }</style><p>text</p>`)
	s.layout()
	asked := `window.ready = "no"; document.fonts.ready.then(() => { ready = "yes" }); document.fonts.status`
	if got := s.eval(asked); got != "loading" {
		t.Fatalf("the font is %s when ready is asked", got)
	}
	close(release)
	<-came
	for end := time.Now().Add(waitAtMost); s.eval(`document.fonts.status`) != "loaded" && time.Now().Before(end); {
		time.Sleep(time.Millisecond)
		s.layout()
	}
	s.frames("ready, the font landed before a frame saw it on its way", func() bool { return s.eval(`ready`) == "yes" })
}

func TestFontsReadyWaitsForTheFontsOfTextAScriptJustAdded(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		<-release
		_, _ = w.Write(gobold.TTF)
	}))
	t.Cleanup(srv.Close)
	s := run(t, `<style>@font-face { font-family: Heavy; src: url(`+srv.URL+`/heavy.ttf); }</style><p>plain</p>`)
	s.eval(`const p = document.createElement("p"); p.style.fontFamily = "Heavy"; p.textContent = "text";
		document.body.append(p); window.ready = "no"; document.fonts.ready.then(() => { ready = "yes" })`)
	s.frames("a frame after the script", func() bool { return true })
	if got := s.eval(`ready + " " + document.fonts.status`); got != "no loading" {
		t.Errorf("before the font came, ready and the status are %q", got)
	}
	close(release)
	s.frames("ready once the font came", func() bool { return s.eval(`ready`) == "yes" })
}

func TestALoadOfAFontNothingFetchesSettles(t *testing.T) {
	s := run(t, `<p>text</p><script>
		window.told = "no";
		document.fonts.load("20px Nowhere").then(() => document.fonts.ready).then(() => { told = "yes" });
	</script>`)

	s.frames("the load settled", func() bool { return s.eval(`told`) == "yes" })
}

func TestReadyAskedAfterAStyleStartsALoadWaitsForIt(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		<-release
		_, _ = w.Write(gobold.TTF)
	}))
	t.Cleanup(srv.Close)
	s := run(t, `<style>@font-face { font-family: Heavy; src: url(`+srv.URL+`/heavy.ttf); }</style>
		<p id="text">text</p><script>
		window.told = "none";
		document.fonts.ready.then(() => { told = "first" });
	</script>`)
	s.frames("the first ready", func() bool { return s.eval(`told`) == "first" })

	s.eval(`document.getElementById("text").style.fontFamily = "Heavy";
		document.fonts.ready.then(() => { told = "second " + document.fonts.check("16px Heavy") })`)
	s.layout()
	waiting := s.eval(`told`)
	close(release)
	s.frames("the second ready", func() bool { return strings.HasPrefix(s.eval(`told`), "second") })

	if waiting != "first" {
		t.Errorf("ready answered before the font came: %s", waiting)
	}
	if got := s.eval(`told`); got != "second true" {
		t.Errorf("ready answered with %s", got)
	}
}

func TestReadyWaitsForAnImportedSheetAndTheFontItBrings(t *testing.T) {
	release := make(chan struct{})
	var base string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/later.css" {
			<-release
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte("@font-face { font-family: Heavy; src: url(" + base + "/heavy.ttf); }"))
			return
		}
		_, _ = w.Write(gobold.TTF)
	}))
	t.Cleanup(srv.Close)
	base = srv.URL
	s := run(t, `<p>text</p><script>
		window.told = "none";
		const style = document.createElement("style");
		style.textContent = '@import "`+srv.URL+`/later.css"; p { font-family: Heavy; }';
		document.head.append(style);
		document.fonts.ready.then(() => { told = String(document.fonts.check("16px Heavy")); });
	</script>`)
	s.layout()
	early := s.eval(`told`)

	close(release)
	s.frames("the sheet and its font landed", func() bool { return s.eval(`told`) != "none" })

	if early != "none" {
		t.Errorf("ready answered while the imported sheet was on its way: %s", early)
	}
	if got := s.eval(`told`); got != "true" {
		t.Errorf("at ready, the imported sheet's font is there: %s", got)
	}
}
