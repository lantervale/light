//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"testing"

	"github.com/lantervale/ember/input"
)

// stopped has elements that take the focus by their tabindex alone, and
// tells of the clicks and the focus it hears.
const stopped = `<title>Stops</title><main id="main" tabindex="-1"><p id="text">Some words to select</p>
	<a href="#there"><span id="onlink" tabindex="0">There</span></a>
	<label><span id="onlabel" tabindex="0">Tick</span><input type="checkbox" id="tick"></label></main>
	<ul class="menu"><li id="item" tabindex="-1">Open</li></ul>
	<div role="tablist"><div id="tab" role="tab" tabindex="0">First</div></div>
	<div id="box" tabindex="0">Box</div><div id="next" tabindex="0">Next</div>
	<script>const heard = [];
	for (const type of ["click", "focusin"]) addEventListener(type, (e) => heard.push(type + " " + e.target.id));
	const take = () => heard.splice(0).join();</script>`

func stops(t *testing.T) *shown {
	t.Helper()
	_, transport := framingOf(t, map[string]answer{
		"site.test/":    page(stopped + `<iframe id="kid" src="/kid"></iframe>`),
		"site.test/kid": page(stopped),
	})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.visit("https://site.test/")
	s.running("", "kid")

	return s
}

func TestATabindexTakesTheFocusFromAScript(t *testing.T) {
	s := stops(t)
	for _, inner := range []string{`document`, `document.getElementById("kid").contentDocument`} {
		got := s.within("", `(() => { const inner = `+inner+`; inner.getElementById("box").focus();
			return inner.activeElement.id + " " + inner.querySelector(":focus").id })()`)
		if got != "box box" {
			t.Errorf("in %s the focus went to %q", inner, got)
		}
	}
}

func TestAPagesOwnMenuAndTabsTakeTheFocus(t *testing.T) {
	s := stops(t)
	for _, id := range []string{"item", "tab"} {
		got := s.within("", `(() => { document.getElementById("`+id+`").focus(); return document.activeElement.id })()`)
		if got != id {
			t.Errorf("focusing %s gave the focus to %q", id, got)
		}
	}
}

func TestEnterAndSpaceAreKeysAndNoClickOnATabindex(t *testing.T) {
	s := stops(t)
	for _, id := range []string{"box", "item", "tab"} {
		s.clickAt(s.inPage(id))
		s.does("", `take(); addEventListener("keydown", (e) => heard.push(e.key + " " + e.target.id), {once: true})`)
		s.press(input.KeyEnter)
		if got, want := s.within("", `take()`), "Enter "+id; got != want {
			t.Errorf("Enter on %s was heard as %q, want %q", id, got, want)
		}

		s.does("", `addEventListener("keydown", (e) => heard.push(e.key + " " + e.target.id), {once: true})`)
		s.in.AddText(' ')
		s.press(input.KeySpace)
		if got, want := s.within("", `take()`), "  "+id; got != want {
			t.Errorf("Space on %s was heard as %q, want %q", id, got, want)
		}
	}
}

func TestATabindexTakesTheFocusFromAClickAndTheTabKey(t *testing.T) {
	s := stops(t)

	s.clickAt(s.inPage("box"))
	if got := s.within("", `take()`); got != "focusin box,click box" {
		t.Errorf("the click was heard as %q", got)
	}

	s.press(input.KeyTab)
	if got := s.within("", `document.activeElement.id`); got != "next" {
		t.Errorf("Tab went to %q", got)
	}
}

func TestATabindexLeavesTheRestAsItWas(t *testing.T) {
	s := stops(t)

	s.clickAt(s.inPage("onlink"))
	s.clickAt(s.inPage("onlabel"))
	if got := s.within("", `location.hash + " " + document.getElementById("tick").checked`); got != "#there true" {
		t.Errorf("the link and the label round one gave %q", got)
	}

	s.drags(input.MouseLeft, s.session().pages[s.browser.Tab().Current()].Doc, "text")
}
