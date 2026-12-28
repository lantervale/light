//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // drives the Screen through its unexported parts

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"
)

// tabKey is Tab as WebDriver writes it.
const tabKey = `\ue004`

// siteOfOne is the address of a site of one page, whose body is that.
func siteOfOne(t *testing.T, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!DOCTYPE html><title>One</title><body>` + body))
	}))
	t.Cleanup(srv.Close)

	return srv.URL
}

// twoLinks is a site whose page has a link at its top and one far below.
func twoLinks(t *testing.T) string {
	t.Helper()

	return siteOfOne(t, `<a id="first" href="#a">first</a><div style="height: 3000px"></div>`+
		`<a id="last" href="#b">last</a>`)
}

// hasKeys is the element of the page that has the focus, by its id or its
// name.
func (d *driven) hasKeys() string {
	d.t.Helper()

	return d.ok("POST", "/{s}/execute/sync",
		`{"script":"const at = document.activeElement; return at.id || at.nodeName","args":[]}`)
}

func TestAPageJustOpenedHasTheKeyboard(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(twoLinks(t))
	if got := d.hasKeys(); got != `"BODY"` {
		t.Fatalf("on a page just opened %s has the focus", got)
	}

	d.ok("POST", "/{s}/actions", keys(tabKey))

	if got := d.hasKeys(); got != `"first"` {
		t.Errorf("after one Tab %s has the focus, want the first link", got)
	}
}

func TestThePageThatHasTheKeyboardHasNoRingRoundIt(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(twoLinks(t))
	d.frame()

	if !d.doc.Focused(d.host) {
		t.Fatal("the page just opened does not have the keyboard")
	}
	if style, _ := css.ComputedValue(d.doc, d.host, "outline-style"); style != "none" {
		t.Errorf("the page that has the keyboard has an outline that is %s", style)
	}
}

func TestAPageThatComesLeavesTheKeyboardToTheAddress(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(twoLinks(t))
	d.command(input.KeyL)
	if !d.doc.Focused(d.address) {
		t.Fatal("the address does not take the keyboard")
	}

	d.open(twoLinks(t))
	d.frame()

	if !d.doc.Focused(d.address) {
		t.Error("the page that came took the keyboard from the address")
	}
}

func TestAnAddressEnteredGivesTheKeyboardToItsPage(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(twoLinks(t))
	there := twoLinks(t)
	d.command(input.KeyL)
	d.doc.SetValue(d.address, there)

	d.press(input.KeyEnter)
	d.until("the page entered is shown", func() bool { return !d.loading() && d.host != nil && d.doc.Focused(d.host) })
	d.press(input.KeyTab)

	if got := d.hasKeys(); got != `"first"` {
		t.Errorf("after an address entered and one Tab %s has the focus, want the first link", got)
	}
}

func TestAFieldThatTookTheFocusAsItsPageOpenedKeepsIt(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(siteOfOne(t, `<a href="#a">first</a><input id="field">`+
		`<script>document.getElementById("field").focus()</script>`))
	for range 5 {
		d.frame()
	}
	if got := d.hasKeys(); got != `"field"` {
		t.Fatalf("on a page whose script gives a field the focus %s has it", got)
	}

	d.ok("POST", "/{s}/actions", keys("a", "b"))

	const typed = `{"script":"return document.getElementById('field').value","args":[]}`
	if got := d.ok("POST", "/{s}/execute/sync", typed); got != `"ab"` {
		t.Errorf("typed on a page just opened, the field holds %s", got)
	}
}

func TestTextSelectedInAPageIsCopiedAfterAClickOnLightsBar(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(siteOfOne(t, `<p id="words">selected words</p>`))
	page := d.doc.Frame(d.host)
	text := page.ByID("words").Children()[0]
	page.Select(ui.Position{Node: text, Offset: 0}, ui.Position{Node: text, Offset: 8})
	bar := d.box("bar")
	empty := geom.V2(bar.X+1, bar.Y+1)
	if on := d.doc.ElementAt(empty); on == nil || on.ID() != "bar" {
		t.Fatal("the corner of the bar is not the bar's own")
	}

	d.clickAt(empty)
	d.command(input.KeyC)

	if got := d.win.Clipboard(); got != "selected" {
		t.Errorf("after a click on light's bar the page's selection is copied as %q", got)
	}
}
