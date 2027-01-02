//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the Caches tab is checked against the caches it lists and empties

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/ember/caches"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/pkg/httpcache"
	"github.com/lantervale/light/pkg/webdriver"
)

const (
	// These are ember's names of two caches: one that all pages share, and one that each has.
	sheetsKept = "parsed sheets"
	textKept   = "measured text"
	// tabLook is how often the tab reads the caches.
	tabLook = 500 * time.Millisecond
)

// cachesTab drives light with the Caches tab of the developer tools
// open under a page with a sheet, words and a frame.
func cachesTab(t *testing.T) *driven {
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
	d.ok("POST", "/{s}/light/devtools", `{"open":true}`)
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	d.clickOn("#dt-tab-" + devtools.CachesTab)

	return d
}

func TestTheCachesTabListsEveryCacheLightHolds(t *testing.T) {
	d := cachesTab(t)

	listed := strings.Join(d.rowsOf(devtools.CachesTab), " ")
	for _, id := range []string{"letters", "sheets", "measured", "shaped", "ramps", "fonts", "pictures", "masks",
		"shadows", "left", "own", "layout", "images", "read", "machine"} {
		if !strings.Contains(" "+listed+" ", " dt-cache-"+id+" ") {
			t.Errorf("no line for %s: %s", id, listed)
		}
	}
	if lines, states := len(d.rowsOf(devtools.CachesTab)), len(d.cachesHeld().List); lines != states {
		t.Errorf("%d lines for %d caches", lines, states)
	}
	d.says("#dt-cache-sheets", "Stylesheets", "shared", "64 MB")
	d.says("#dt-cache-measured", "Measured text", "page", "16 MB")
	d.says("#dt-foot", "reused", "1 page open")
	d.clean()
}

func TestABinOfTheCachesTabEmptiesItsCacheAlone(t *testing.T) {
	d := cachesTab(t)
	if d.entriesOf(sheetsKept, true) == 0 {
		t.Fatal("no sheet is kept to begin with")
	}

	d.clickOn("#dt-cache-sheets-empty")

	if sheets := d.entriesOf(sheetsKept, true); sheets != 0 {
		t.Errorf("%d sheets are still kept", sheets)
	}
	if d.entriesOf(textKept, false) == 0 {
		t.Error("the measured text was emptied too")
	}
	d.clean()
}

func TestTheBinOfTheBarEmptiesTheCachesListed(t *testing.T) {
	d := cachesTab(t)
	d.keepsAFont()

	d.clickOn("#dt-caches-scope-shared")
	d.clickOn("#dt-caches-empty")

	d.says("#dt-cache-fonts", "Fonts", "–", "32 MB")
	if d.entriesOf(textKept, false) == 0 {
		t.Error("the measured text, not listed, was emptied too")
	}
	d.clean()
}

func TestTheBinOfTheFontsEmptiesThem(t *testing.T) {
	d := cachesTab(t)
	d.keepsAFont()
	d.until("the tab lists the font", func() bool {
		return strings.Contains(d.shownText("#dt-cache-fonts"), "4 B")
	})
	d.says("#dt-cache-fonts", "Fonts", "shared", "32 MB")

	d.clickOn("#dt-cache-fonts-empty")

	if kept := d.fonts.Stats().Entries; kept != 0 {
		t.Errorf("%d fonts are still kept", kept)
	}
	d.says("#dt-cache-fonts", "Fonts", "–")
	d.clean()
}

func TestTheCachesTabListsThePagesLeftAndItsBinLetsGoOfThem(t *testing.T) {
	srv, seen := heavySite(t)
	d := drive(t)
	d.begin("{}")
	for _, path := range []string{"/a", "/b", "/c", "/d"} {
		d.open(srv.URL + path)
	}
	d.ok("POST", "/{s}/back", `{}`)
	d.ok("POST", "/{s}/light/devtools", `{"open":true}`)
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	d.clickOn("#dt-tab-" + devtools.CachesTab)
	d.says("#dt-cache-left", "Pages you left", "shared", "256 MB", "100%")
	if left := d.left.Stats(); left.Entries != 2 || left.Hits != 1 || left.Misses != 0 || left.Drops != 1 {
		t.Errorf("one was let go of, two are left and one was gone back to: %+v", left)
	}

	d.clickOn("#dt-cache-left-empty")

	if left := d.left.Stats(); left.Entries != 0 || left.Bytes != 0 || left.Hits != 0 || left.Drops != 0 {
		t.Errorf("after the bin: %+v", left)
	}
	d.says("#dt-cache-left", "Pages you left", "–")
	d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
	d.ok("POST", "/{s}/back", `{}`)
	d.until("the page is fetched again", func() bool { return seen.count("/b") == 2 })
	if misses := d.left.Stats().Misses; misses != 1 {
		t.Errorf("%d steps to a page that was gone", misses)
	}
	d.clean()
}

func TestTheBinOfThePagesLeftSparesWhatTheReaderFilledIn(t *testing.T) {
	srv, seen := heavySite(t)
	s := show(t)
	s.handing.give = func() {}
	s.visit(srv.URL + "/form")
	s.clickAt(s.inPage("field"))
	s.types("cats")
	s.visit(srv.URL + "/a")

	s.emptyCache(cacheKey{name: leftKept, shared: true})
	if s.handing.wait != nil {
		t.Error("memory is handed back, and no page was let go of")
	}

	s.visit(srv.URL + "/short")
	s.emptyCache(cacheKey{name: leftKept, shared: true})
	if s.handing.wait == nil {
		t.Error("the memory of the page let go of is not handed back")
	}

	if s.session().pages[srv.URL+"/a"] != nil {
		t.Error("the page nobody filled in is still there")
	}
	s.goesBack()
	s.goesBack()
	doc := s.shownPage().Doc
	if typed := doc.Value(doc.ByID("field")); typed != "cats" || seen.count("/form") != 1 {
		t.Errorf("the field reads %q, the page fetched %d times", typed, seen.count("/form"))
	}
}

func TestLightsOwnCachesLeaveTheListAsItEnds(t *testing.T) {
	listed := len(caches.Shared.List())
	s := show(t)
	if held := len(caches.Shared.List()); held <= listed {
		t.Fatalf("%d caches are shared, %d before light began", held, listed)
	}

	held := caches.Shared.List()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	const own = 3 // the fonts, the pages left and the network logs
	if left := len(caches.Shared.List()); left != len(held)-own {
		t.Errorf("%d of %d caches are left", left, len(held))
	}
}

func TestTheCachesTabReadsThemAgainWhileItShows(t *testing.T) {
	d := cachesTab(t)
	d.says("#dt-cache-fonts", "Fonts", "–")

	d.keepsAFont()
	d.until("the tab lists the font", func() bool {
		return strings.Contains(d.shownText("#dt-cache-fonts"), "4 B")
	})

	d.win.TakeFrameRequest()
	d.frame()
	if _, at := d.win.TakeFrameRequest(); at.IsZero() || time.Until(at) > tabLook {
		t.Errorf("the next frame is asked for at %v", at)
	}
	d.clean()
}

func TestTheCachesTabLeadsToTheirLimits(t *testing.T) {
	d := cachesTab(t)

	d.clickOn("#dt-caches-limits")

	if at := d.browser.Tab().Current(); at != own+tuningName {
		t.Errorf("the limits are at %s", at)
	}
	if tabs := len(d.browser.Tabs); tabs != 2 {
		t.Errorf("the page looked at was left: %d tabs", tabs)
	}
	d.clean()
}

func TestTheCachesOfAPageGoByItsName(t *testing.T) {
	d := cachesTab(t)

	pages := map[string]bool{}
	for _, cache := range d.cachesHeld().List {
		if cache.Name != textKept {
			continue
		}
		for _, part := range cache.Parts {
			pages[part.Page] = true
		}
	}

	if !pages["Styled"] || !pages[windowsOwn] {
		t.Errorf("the measured text is of %v, not of the page and of light's window", pages)
	}
	if pages["Framed"] {
		t.Error("a frame does not go by the name of the page it is in")
	}
	d.clean()
}

func TestThePaneOfACacheSplitsItByPage(t *testing.T) {
	d := cachesTab(t)

	d.clickOn("#dt-cache-measured")

	d.says("#dt-caches-detail", "Measured text", "the width of each word", "Entries", "By page", "Styled", windowsOwn)
	if said := d.shownText("#dt-caches-pages"); strings.Contains(said, "Framed") {
		t.Errorf("a frame has a line of its own: %q", said)
	}
	d.clean()
}

func TestARecordingOfTheCachesDrawsWhatWasHeld(t *testing.T) {
	d := cachesTab(t)
	d.clickOn("#dt-cache-measured")
	d.says("#dt-caches-live", "Stopped")

	d.clickOn("#dt-caches-record")

	d.says("#dt-caches-live", "Recording, every 0.5 s")
	d.says("#dt-caches-detail", "Last minute", "Stop")
	d.win.TakeFrameRequest()
	d.frame()
	if _, at := d.win.TakeFrameRequest(); at.IsZero() || time.Until(at) > tabLook {
		t.Errorf("the next sample is asked for at %v", at)
	}

	d.clickOn("#dt-caches-record")
	d.says("#dt-caches-live", "Stopped")
	d.clean()
}

func TestTheTuningPageLeadsToTheCachesAndListsNone(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(own + tuningName)
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	for _, id := range []string{"tune-sheet-cache-state", "caches-empty-all"} {
		if d.doc.ByID(id) != nil {
			t.Errorf("the page still has %s", id)
		}
	}

	d.clickOn("#tuning-caches")

	d.says("#dt-cache-sheets", "Stylesheets", "shared")
	if at := d.browser.Tab().Current(); at != own+tuningName {
		t.Errorf("the page was left for %s", at)
	}
	d.clean()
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

// keepsAFont has the cache of fonts hold one of four bytes.
func (d *driven) keepsAFont() {
	d.fonts.Put(
		httpcache.Key{Address: "https://site.test/f.woff2"},
		http.Header{"Cache-Control": {"max-age=3600"}},
		[]byte("font"),
	)
}

// entriesOf is how many entries the caches of a name hold together.
func (d *driven) entriesOf(name string, shared bool) int {
	d.t.Helper()
	for _, cache := range d.cachesHeld().List {
		if cache.Name != name || cache.Shared != shared {
			continue
		}
		entries := 0
		for _, part := range cache.Parts {
			entries += part.Entries
		}

		return entries
	}
	d.t.Fatalf("no cache is named %s", name)

	return 0
}

func TestThePointerOverARecordingReadsWhatWasHeld(t *testing.T) {
	d := cachesTab(t)
	d.keepsAFont()
	d.ok("POST", "/{s}/light/devtools", `{"open":true,"height":420}`)
	d.clickOn("#dt-cache-fonts")
	d.clickOn("#dt-caches-record")
	d.clickOn("#dt-caches-record")

	lane := d.find("#dt-caches-lane")
	width := int(d.doc.BorderBox(d.doc.ByID("dt-caches-lane")).W)
	d.ok("POST", "/{s}/actions", fmt.Sprintf(`{"actions":[{"type":"pointer","id":"mouse","actions":[
		{"type":"pointerMove","origin":{%q:%q},"x":%d,"y":0}]}]}`, webdriver.ElementKey, lane, width/2-1))
	d.world.RunFrames(2)

	d.says("#dt-caches-tip", "now · 4 B")
	d.clean()
}
