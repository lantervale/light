//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the Caches tab is checked against the caches it lists and empties

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/internal/devtools"
	"github.com/lantervale/light/pkg/webdriver"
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
	for _, id := range []string{"letters", "sheets", "measured", "shaped", "ramps", "fonts", "pictures", "own"} {
		if !strings.Contains(" "+listed+" ", " dt-cache-"+id+" ") {
			t.Errorf("no line for %s: %s", id, listed)
		}
	}
	if lines, states := len(d.rowsOf(devtools.CachesTab)), len(d.cacheStates()); lines != states {
		t.Errorf("%d lines for %d caches", lines, states)
	}
	d.says("#dt-cache-sheets", "Stylesheets", "shared", "64 MB")
	d.says("#dt-cache-measured", "Measured text", "page", "16 MB")
	d.says("#dt-foot", "reused", "1 page open")
	d.clean()
}

func TestABinOfTheCachesTabEmptiesItsCacheAlone(t *testing.T) {
	d := cachesTab(t)
	if state := d.stateOf(cacheKey{name: sheetsKept, shared: true}); state.Entries == 0 {
		t.Fatal("no sheet is kept to begin with")
	}

	d.clickOn("#dt-cache-sheets-empty")

	if state := d.stateOf(cacheKey{name: sheetsKept, shared: true}); state.Entries != 0 {
		t.Errorf("%d sheets are still kept", state.Entries)
	}
	if state := d.stateOf(cacheKey{name: textKept}); state.Entries == 0 {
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
	if state := d.stateOf(cacheKey{name: textKept}); state.Entries == 0 {
		t.Error("the measured text, not listed, was emptied too")
	}
	d.clean()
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
	if _, at := d.win.TakeFrameRequest(); at.IsZero() || time.Until(at) > cacheLook {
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
	if _, at := d.win.TakeFrameRequest(); at.IsZero() || time.Until(at) > cacheLook {
		t.Errorf("the next sample is asked for at %v", at)
	}

	d.clickOn("#dt-caches-record")
	d.says("#dt-caches-live", "Stopped")
	d.clean()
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
