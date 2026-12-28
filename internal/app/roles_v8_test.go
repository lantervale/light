//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"testing"

	"github.com/lantervale/ember/input"
)

// roled has widgets told by their roles, which no script works, and tells of the
// clicks and the keys it hears.
const roled = `<title>Roles</title>
	<ul role="menu" id="menu"><li role="none"><button role="menuitem" id="item">Open</button></li></ul>
	<div role="menubar"><button role="menuitem" id="file" aria-haspopup="menu" aria-controls="menu">File</button></div>
	<div role="tablist"><button role="tab" id="one" aria-selected="true">One</button>
	<button role="tab" id="two" aria-selected="false" aria-controls="panel">Two</button></div>
	<div role="tabpanel" id="panel">The panel</div>
	<div role="listbox"><button role="option" id="first" aria-selected="false">First</button>
	<button role="option" id="second">Second</button></div>
	<table role="grid"><tbody><tr id="row"><td><button id="cell">Cell</button></td></tr></tbody></table>
	<div role="radiogroup"><button role="radio" id="small" aria-checked="true">Small</button>
	<button role="radio" id="large" aria-checked="false">Large</button></div>
	<script>const heard = [];
	for (const type of ["click", "keydown"]) {
		addEventListener(type, (e) => heard.push(type + " " + e.target.id + (e.key ? " " + e.key : "")));
	}
	const told = () => heard.splice(0).join(", ");
	const written = () => [...document.querySelectorAll("[role], tr")].map((n) => n.cloneNode().outerHTML).join("\n");
	const heightOf = (id) => Math.round(document.getElementById(id).getBoundingClientRect().height);
	const before = written();</script>`

func roledPage(t *testing.T) *shown {
	t.Helper()
	_, transport := framingOf(t, map[string]answer{"site.test/": page(roled)})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.visit("https://site.test/")
	s.running("")

	return s
}

func TestAPagesMenuAndPanelsAreShown(t *testing.T) {
	s := roledPage(t)
	for _, id := range []string{"menu", "item", "panel"} {
		if got := s.within("", `String(heightOf("`+id+`") > 0)`); got != "true" {
			t.Errorf("%s has no height", id)
		}
	}
}

func TestClicksAndArrowsOnAPagesRolesAreItsScriptsAlone(t *testing.T) {
	s := roledPage(t)
	for _, id := range []string{"item", "file", "two", "second", "cell", "large"} {
		s.clickAt(s.inPage(id))
		s.press(input.KeyDown)
		s.press(input.KeyRight)

		want := "click " + id + ", keydown " + id + " ArrowDown, keydown " + id + " ArrowRight"
		if got := s.within("", `told()`); got != want {
			t.Errorf("on %s the page heard %q, want %q", id, got, want)
		}
		if got := s.within("", `document.activeElement.id`); got != id {
			t.Errorf("the arrows took the focus from %s to %s", id, got)
		}
		if got := s.within("", `written() === before ? "same" : written()`); got != "same" {
			t.Errorf("using %s changed the page's attributes:\n%s", id, got)
		}
	}
}
