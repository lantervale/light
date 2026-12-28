//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the Tuning page is checked against the caches it shows and empties

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/pkg/httpcache"
)

// caching drives light on the Tuning page, a page with a sheet, a word
// and a frame open in another tab.
func caching(t *testing.T) *driven {
	t.Helper()
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<title>Styled</title><link rel="stylesheet" href="/s.css">
			<p>Some words to measure.</p><iframe src="/framed"></iframe>`),
		"/framed": typed("text/html", `<title>Framed</title><p>Other words.</p>`),
		"/s.css":  typed("text/css", `p { color: teal; }`),
	})
	d := drive(t)
	d.begin("{}")
	d.open(srv.URL + "/")
	d.ok("POST", "/{s}/window/new", `{"type":"tab"}`)
	d.ok("POST", "/{s}/window", `{"handle":"`+d.handles()[1]+`"}`)
	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	return d
}

func (d *driven) says(selector string, words ...string) {
	d.t.Helper()
	said := d.shownText(selector)
	for _, word := range words {
		if !strings.Contains(said, word) {
			d.t.Errorf("%s does not say %q: %q", selector, word, said)
		}
	}
}

func TestTheTuningPageShowsWhatEachCacheHolds(t *testing.T) {
	d := caching(t)

	d.says("#tune-sheet-cache-state", "Holds ", ", of at most 64 MB. ", " hit", " miss", " drop")
	d.says("#tune-font-cache-state", "Holds 0 entries, of at most 32 MB. ")
	d.says("#tune-measured-text-state", " documents: holds ", ", of at most 16 MB each. ")
	for _, state := range d.cacheStates() {
		if d.cacheLines[state.cacheKey] == nil {
			t.Errorf("the page has no line for %+v", state.cacheKey)
		}
	}
	d.says("#cache-glyph-atlas-row", "Glyph atlas of light's fonts", " faces: holds ")
	d.says("#cache-glyph-atlases-row", "Glyph atlases of the pages' fonts", " documents: holds ")
	if held := len(d.documents()); held < 3 {
		t.Errorf("%d documents are counted: the window, the page and its frame at least", held)
	}
	d.clean()
}

func TestEachCacheIsEmptiedByItsButton(t *testing.T) {
	d := caching(t)
	if state := d.stateOf(cacheKey{name: sheetsKept, shared: true}); state.Entries == 0 {
		t.Fatal("no sheet is kept to begin with")
	}

	d.clickOn("#tune-sheet-cache-empty")

	d.says("#tune-sheet-cache-state", "Holds 0 entries, of at most 64 MB. ")
	if state := d.stateOf(cacheKey{name: textKept}); state.Entries == 0 {
		t.Error("emptying the sheets emptied the measured text too")
	}

	d.clickOn("#cache-shaped-runs-empty")

	if state := d.stateOf(cacheKey{name: "shaped runs"}); state.Hits > 0 {
		t.Errorf("the shaped runs of every document, emptied, still count %d hits", state.Hits)
	}
	d.clean()
}

func TestEmptyAllEmptiesEveryCache(t *testing.T) {
	d := caching(t)
	d.keepsAFont()
	behind := d.stateOf(cacheKey{name: textKept})

	d.clickOn("#caches-empty-all")

	d.says("#tune-sheet-cache-state", "Holds 0 entries, ")
	d.says("#tune-font-cache-state", "Holds 0 entries, ")
	if state := d.stateOf(cacheKey{name: textKept}); state.Misses >= behind.Misses {
		t.Errorf("the measured text counts %d misses, %d before it was emptied", state.Misses, behind.Misses)
	}
	d.clean()
}

func TestTheTuningPageSaysAgainWhatTheCachesHoldWhileItShows(t *testing.T) {
	d := caching(t)
	d.says("#tune-font-cache-state", "Holds 0 entries, ")

	d.keepsAFont()
	d.win.TakeFrameRequest()
	d.frame()

	_, at := d.win.TakeFrameRequest()
	if at.IsZero() || time.Until(at) > cacheLook {
		t.Fatalf("the page asks for its next frame at %v, not within %v", at, cacheLook)
	}
	time.Sleep(time.Until(at))
	d.frame()
	d.says("#tune-font-cache-state", "Holds 4 bytes, 1 entry, ")

	d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
	d.open("light://config")
	if d.cacheLines != nil {
		t.Error("the caches are still watched on another page")
	}
	d.clean()
}

// keepsAFont has the cache of fonts hold one of four bytes.
func (d *driven) keepsAFont() {
	d.fonts.Put(
		httpcache.Key{Address: "https://site.test/f.woff2"},
		http.Header{"Cache-Control": {"max-age=3600"}},
		[]byte("font"),
	)
}

func (d *driven) stateOf(key cacheKey) cacheState {
	d.t.Helper()
	for _, state := range d.cacheStates() {
		if state.cacheKey == key {
			return *state
		}
	}
	d.t.Fatalf("no cache is named %+v", key)
	return cacheState{}
}
