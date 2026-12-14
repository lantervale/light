package app //nolint:testpackage // the driver is checked against the screens it drives

import (
	"encoding/json"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/light/pkg/webdriver"
)

// chromeElement is the element a find in the chrome context answers.
func (d *driven) chromeElement(selector string) string {
	d.t.Helper()
	var found map[string]string
	value := d.ok("POST", "/{s}/element", `{"using":"css selector","value":`+literal(selector)+`}`)
	if err := json.Unmarshal([]byte(value), &found); err != nil || found[webdriver.ElementKey] == "" {
		d.t.Fatalf("%s is found as %s", selector, value)
	}
	return found[webdriver.ElementKey]
}

// pressF12 presses and lets go of F12 through the window's input, which
// opens and closes the developer tools.
func (d *driven) pressF12() {
	d.t.Helper()
	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"key","id":"keys","actions":[`+
		`{"type":"keyDown","value":""},{"type":"keyUp","value":""}]}]}`)
}

func TestASessionIsInThePagesContextUntilItSwitchesToLightsOwn(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	if got := d.text("/{s}/light/context"); got != webdriver.ContextContent {
		t.Fatalf("a new session's context is %q", got)
	}
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	if got := d.text("/{s}/light/context"); got != webdriver.ContextChrome {
		t.Fatalf("the context after a switch is %q", got)
	}
	d.ok("DELETE", "/{s}", "")
	d.begin("{}")
	if got := d.text("/{s}/light/context"); got != webdriver.ContextContent {
		t.Fatalf("a new session after one in chrome is in %q", got)
	}
}

// In light's own window the element commands find, read and click its
// elements: the developer tools, opened by their key, their Performance
// tab and its choice of detail, which a pick draws anew: what was found
// before it is stale.
func TestInTheChromeContextTheElementsAreLightsOwnWindow(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open("light://about")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)

	tabs := d.chromeElement("#tabs")
	if tag := d.text("/{s}/element/" + tabs + "/name"); tag != "nav" {
		t.Errorf("the tabs are a %q", tag)
	}
	if shown := d.ok("GET", "/{s}/element/"+tabs+"/displayed", ""); shown != "true" {
		t.Errorf("the tabs are displayed: %s", shown)
	}
	tools := d.chromeElement("#devtools")
	if shown := d.ok("GET", "/{s}/element/"+tools+"/displayed", ""); shown != "false" {
		t.Errorf("the closed developer tools are displayed: %s", shown)
	}

	d.pressF12()
	if shown := d.ok("GET", "/{s}/element/"+tools+"/displayed", ""); shown != "true" {
		t.Errorf("F12 does not show the developer tools: %s", shown)
	}
	if label := d.text("/{s}/element/" + tools + "/attribute/aria-label"); label != "Developer tools" {
		t.Errorf("the developer tools are labelled %q", label)
	}
	d.ok("POST", "/{s}/element/"+d.chromeElement("#dt-tab-performance")+"/click", "{}")
	levels := d.text("/{s}/element/" + d.chromeElement("#dt-perf-levels") + "/text")
	if !strings.Contains(levels, "Frames and what they touched\nand the subtrees") ||
		!strings.Contains(levels, "heaviest: scripts a little slower") {
		t.Fatalf("the Performance tab's levels read %q: a name, its line, its cost, each a line", levels)
	}
	third := d.chromeElement("#dt-perf-level-2")
	d.ok("POST", "/{s}/element/"+third+"/click", "{}")
	d.fails(webdriver.StaleElementReference, "GET", "/{s}/element/"+third+"/attribute/class", "")
	third = d.chromeElement("#dt-perf-level-2")
	if class := d.text("/{s}/element/" + third + "/attribute/class"); !strings.Contains(class, "dt-chosen") {
		t.Errorf("a click does not pick the level: its class is %q", class)
	}

	var rect webdriver.Rect
	if err := json.Unmarshal([]byte(d.ok("GET", "/{s}/element/"+third+"/rect", "")), &rect); err != nil {
		t.Fatal(err)
	}
	outer := d.win.Size()
	if rect.Width <= 0 || rect.Height <= 0 || rect.X < 0 || rect.Y < 0 || rect.X+rect.Width > float64(outer.X) {
		t.Errorf("the level's rect %+v is not in the window, %v", rect, outer)
	}
	all := d.ok("POST", "/{s}/elements", `{"using":"css selector","value":".dt-perf-level"}`)
	if n := strings.Count(all, webdriver.ElementKey); n != 3 {
		t.Errorf("the levels are found %d times: %s", n, all)
	}
	within := d.ok("POST", "/{s}/element/"+tools+"/elements", `{"using":"tag name","value":"button"}`)
	if strings.Count(within, webdriver.ElementKey) < 3 {
		t.Errorf("the buttons within the tools are %s", within)
	}
}

// A picture in the chrome context is of light's own window: an element's
// is its box, a pixel a CSS pixel, scrolled to first as a click is.
func TestAPictureInTheChromeContextIsOfLightsOwnWindow(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open("light://about")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	d.driver.capture = painted(func() geom.Rect {
		size := d.win.Size()
		return geom.Rect{W: size.X, H: size.Y}
	}, color.RGBA{R: 30, G: 144, B: 255, A: 255})
	whole := decoded(t, d.ok("GET", "/{s}/screenshot", ""))
	outer := d.win.Size()
	if whole.Bounds().Size() != image.Pt(int(outer.X), int(outer.Y)) {
		t.Errorf("the window's picture is %v, the window %v", whole.Bounds().Size(), outer)
	}
	tabs := d.chromeElement("#tabs")
	var rect webdriver.Rect
	if err := json.Unmarshal([]byte(d.ok("GET", "/{s}/element/"+tabs+"/rect", "")), &rect); err != nil {
		t.Fatal(err)
	}
	part := decoded(t, d.ok("GET", "/{s}/element/"+tabs+"/screenshot", ""))
	if got, want := part.Bounds().Size(), image.Pt(int(rect.Width+0.5), int(rect.Height+0.5)); got != want {
		t.Errorf("the tabs' picture is %v, their rect %+v", got, rect)
	}

	d.pressF12()
	d.ok("POST", "/{s}/element/"+d.chromeElement("#dt-tab-performance")+"/click", "{}")
	last := d.chromeElement("#dt-perf-level-2")
	part = decoded(t, d.ok("GET", "/{s}/element/"+last+"/screenshot", ""))
	if err := json.Unmarshal([]byte(d.ok("GET", "/{s}/element/"+last+"/rect", "")), &rect); err != nil {
		t.Fatal(err)
	}
	if got, want := part.Bounds().Size(), image.Pt(int(rect.Width+0.5), int(rect.Height+0.5)); got != want {
		t.Errorf("a level below the panel's fold is pictured %v, its rect once scrolled to %+v", got, rect)
	}
}

// What light's own window does not have, a command in the chrome context
// says: no script runs there, and its finds are by CSS selector or tag.
func TestTheChromeContextRefusesWhatLightsWindowHasNot(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open("light://about")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	d.fails(webdriver.UnsupportedOperation, "POST", "/{s}/execute/sync", `{"script":"return 1","args":[]}`)
	d.fails(webdriver.InvalidArgument, "POST", "/{s}/element", `{"using":"xpath","value":"//nav"}`)
	d.fails(webdriver.InvalidSelector, "POST", "/{s}/element", `{"using":"css selector","value":"#("}`)
	d.fails(webdriver.NoSuchElement, "GET", "/{s}/element/e-1/text", "")
}
