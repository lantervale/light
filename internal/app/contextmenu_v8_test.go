//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the driver is checked against the screen whose menus it opens

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lantervale/light/pkg/webdriver"
)

// rightClickOver right-clicks over WebDriver the middle of the element
// selector finds, in the context the session is in.
func (d *driven) rightClickOver(selector string) {
	d.t.Helper()
	element := d.find(selector)
	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"pointer","id":"mouse","actions":[
		{"type":"pointerMove","origin":{"element-6066-11e4-a52e-4f735466cecf":"`+element+`"},"x":0,"y":0},
		{"type":"pointerDown","button":2},{"type":"pause","duration":20},{"type":"pointerUp","button":2}]}]}`)
	d.ok("DELETE", "/{s}/actions", "")
	d.world.RunFrames(2)
}

// menuItems are the items of light's open menu, read over WebDriver in
// light's own window: a separator "-", a disabled item "(off)".
func (d *driven) menuItems() string {
	d.t.Helper()
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	defer d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
	var found []map[string]string
	_ = json.Unmarshal([]byte(d.ok("POST", "/{s}/elements",
		`{"using":"css selector","value":".menu[open] > [role]"}`)), &found)
	var items []string
	for _, f := range found {
		element := "/{s}/element/" + f[webdriver.ElementKey]
		label := d.text(element + "/text")
		if role := d.text(element + "/attribute/role"); role == "separator" {
			label = "-"
		}
		if off := d.text(element + "/attribute/aria-disabled"); off == "true" {
			label += " (off)"
		}
		items = append(items, label)
	}
	return labels(items)
}

func TestEachTargetsMenuOverWebDriver(t *testing.T) {
	srv, _ := crypt(t)
	d := drive(t)
	d.begin("{}")
	d.open(srv.URL + "/")
	escape := `{"actions":[{"type":"key","id":"keys","actions":[{"type":"keyDown","value":""},` +
		`{"type":"keyUp","value":""}]}]}`
	for _, c := range []struct {
		target, selector, want string
		chrome                 bool
	}{
		{"the page", "#space", "[Back Forward (off) Reload - Save page as… " + tools + "]", false},
		{"a link", "#vault", "[Open link in new tab Open link in new window Save link as… Copy link address - " +
			"Inspect element]", false},
		{"a picture", "#map", "[Open image in new tab Save image as… Copy image address - Inspect element]", false},
		{"a tab", "#tab-0", "[New tab Reload Duplicate - Close tab Close other tabs (off)]", true},
		{"the address field", "#address", "[Cut (off) Copy (off) Paste (off) - Select all]", true},
	} {
		if c.chrome {
			d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
		}
		d.rightClickOver(c.selector)
		if c.chrome {
			d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
		}
		if got := d.menuItems(); got != c.want {
			t.Errorf("%s: the menu holds %s, want %s", c.target, got, c.want)
		}
		d.ok("POST", "/{s}/actions", escape)
		d.ok("DELETE", "/{s}/actions", "")
		d.world.RunFrames(2)
	}
	if got := d.menuItems(); !strings.Contains(got, "[]") {
		t.Errorf("Escape leaves a menu open: %s", got)
	}
	d.clean()
}
