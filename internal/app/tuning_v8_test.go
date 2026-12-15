//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the Tuning page is checked against the settings it writes and what it applies

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/config"
)

func TestTheStylesheetCacheIsTunedOnItsPageAndKept(t *testing.T) {
	dir := t.TempDir()
	d := driveWith(t, Options{Dir: dir, Downloads: t.TempDir()})
	d.begin("{}")
	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	if limit, _ := ui.KeptSheets(); limit != 16<<20 {
		t.Fatalf("light keeps %d bytes of sheets parsed at first, not 16 MB", limit)
	}

	row := d.text("/{s}/element/" + d.find("#tune-sheet-cache-row") + "/text")
	for _, said := range []string{"Stylesheet cache", "Higher:", "Lower:", "0 keeps none"} {
		if !strings.Contains(row, said) {
			t.Errorf("the row does not say %q: %q", said, row)
		}
	}

	field := d.find("#tune-sheet-cache")
	d.ok("POST", "/{s}/element/"+field+"/click", "{}")
	d.ok("POST", "/{s}/actions", keys("\uE003", "\uE003", "4", "\uE007"))
	if d.config.SheetCache != 4 {
		t.Fatalf("the setting is %d MB after 4 was typed", d.config.SheetCache)
	}
	if limit, _ := ui.KeptSheets(); limit != 4<<20 {
		t.Fatalf("ember keeps %d bytes of sheets parsed, not 4 MB", limit)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	kept, err := config.Load(filepath.Join(dir, configFile))
	if err != nil || kept.SheetCache != 4 {
		t.Fatalf("the file holds %d MB, %v", kept.SheetCache, err)
	}
	ui.KeepParsedSheets(16 << 20)
}

// keys are Perform Actions pressing and letting go of each key in turn,
// as light's own window hears them.
func keys(pressed ...string) string {
	var steps []string
	for _, key := range pressed {
		steps = append(steps, `{"type":"keyDown","value":"`+key+`"}`, `{"type":"keyUp","value":"`+key+`"}`)
	}
	return `{"actions":[{"type":"key","id":"k","actions":[` + strings.Join(steps, ",") + `]}]}`
}

// styledSite serves a page with a sheet and some words, for the caches
// a page fills.
func styledSite(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/s.css" {
			w.Header().Set("Content-Type", "text/css")
			_, _ = w.Write([]byte("p { color: teal; }"))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<title>styled</title><link rel="stylesheet" href="/s.css"><p>Some words to measure.`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestTheMeasuredTextIsTunedForThePagesLoadedFromNowOn(t *testing.T) {
	srv := styledSite(t)
	dir := t.TempDir()
	d := driveWith(t, Options{Dir: dir, Downloads: t.TempDir()})
	d.begin("{}")
	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)

	row := d.text("/{s}/element/" + d.find("#tune-measured-text-row") + "/text")
	for _, said := range []string{"Measured text", "from now on", "Higher:", "Lower:", "0 keeps none", " a page)"} {
		if !strings.Contains(row, said) {
			t.Errorf("the row does not say %q: %q", said, row)
		}
	}

	field := d.find("#tune-measured-text")
	d.ok("POST", "/{s}/element/"+field+"/click", "{}")
	d.ok("POST", "/{s}/actions", keys("\uE003", "\uE003", "4", "\uE007"))
	if d.config.MeasuredText != 4 {
		t.Fatalf("the setting is %d MB after 4 was typed", d.config.MeasuredText)
	}

	d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
	d.open(srv.URL + "/")
	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	if limits := measuredTextLimits(d.documents()); !limits[4<<20] || !limits[16<<20] {
		t.Fatalf("the pages keep %v: the one loaded after the change should keep 4 MB, those before 16 MB", limits)
	}
	if line := d.text("/{s}/element/" + d.find("#tune-measured-text-state") + "/text"); strings.Contains(line,
		" a page)") {
		t.Fatalf("pages with limits of their own are said to share one: %q", line)
	}

	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	kept, err := config.Load(filepath.Join(dir, configFile))
	if err != nil || kept.MeasuredText != 4 {
		t.Fatalf("the file holds %d MB, %v", kept.MeasuredText, err)
	}
	ui.KeepMeasuredText(16 << 20)
}

// measuredTextLimits are the limits of measured text the documents keep,
// each once.
func measuredTextLimits(docs []*ui.Document) map[int]bool {
	limits := map[int]bool{}
	for _, doc := range docs {
		for _, st := range doc.Caches().Stats() {
			if st.Name == "measured text" {
				limits[st.Limit] = true
			}
		}
	}
	return limits
}

func TestTheTuningPageShowsWhatEachCacheHoldsAndEmptiesThem(t *testing.T) {
	srv := styledSite(t)
	d := drive(t)
	d.begin("{}")
	d.open(srv.URL + "/")
	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)

	sheets := d.text("/{s}/element/" + d.find("#tune-sheet-cache-state") + "/text")
	if !strings.Contains(sheets, " of 16 MB.") || strings.Contains(sheets, "Holds 0 entries") {
		t.Fatalf("the stylesheet cache, a page with a sheet loaded, says %q", sheets)
	}
	measured := d.text("/{s}/element/" + d.find("#tune-measured-text-state") + "/text")
	if !strings.HasPrefix(measured, "In ") || !strings.Contains(measured, " a page)") {
		t.Fatalf("the measured text, one cache a page, says %q", measured)
	}
	for _, said := range []string{"hits", "misses", "drops"} {
		if !strings.Contains(measured, said) {
			t.Errorf("the measured text does not tell its %s: %q", said, measured)
		}
	}

	d.ok("POST", "/{s}/element/"+d.find("#tune-sheet-cache-empty")+"/click", "{}")
	if got := d.text("/{s}/element/" + d.find("#tune-sheet-cache-state") + "/text"); !strings.Contains(got,
		"Holds 0 entries of 16 MB.") {
		t.Fatalf("the stylesheet cache emptied says %q", got)
	}

	d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
	d.open(srv.URL + "/again")
	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	d.ok("POST", "/{s}/element/"+d.find("#caches-empty-all")+"/click", "{}")
	if got := d.text("/{s}/element/" + d.find("#tune-sheet-cache-state") + "/text"); !strings.Contains(got,
		"Holds 0 entries of 16 MB.") {
		t.Fatalf("after Empty all the stylesheet cache says %q", got)
	}
	d.clean()
}
