//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // drives the Screen through its unexported parts

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// focusIn is what has the focus in the page and in its frame, as Chrome 159 was asked it.
type focusIn struct{ page, frame string }

func TestAFieldInAFrameOfThePagesOriginIsGivenTheFocus(t *testing.T) {
	const field = `<input id="inner" autofocus><script></script>`
	const own = `<iframe id="f" src="/field"></iframe>`
	for name, c := range map[string]struct {
		body, at string
		want     focusIn
	}{
		"of the page's own origin": {
			body: own,
			want: focusIn{"f", "inner"},
		},
		"written in the page": {
			body: `<iframe id="f" srcdoc='` + field + `'></iframe>`,
			want: focusIn{"f", "inner"},
		},
		"of another": {
			body: `<iframe id="f" src="https://other.test/field"></iframe>`,
			want: focusIn{"BODY", "BODY"},
		},
		"in a sandbox": {
			body: `<iframe id="f" sandbox="allow-scripts" src="/field"></iframe>`,
			want: focusIn{"BODY", "BODY"},
		},
		"beside a field of the page": {
			body: own + `<input id="outer" autofocus>`,
			want: focusIn{"outer", "BODY"},
		},
		"beside one a script gave it to": {
			body: own + `<input id="typed"><script>typed.focus()</script>`,
			want: focusIn{"typed", "BODY"},
		},
		"of a page opened at a place": {
			body: own + `<p id="place">place</p>`,
			at:   "#place",
			want: focusIn{"BODY", "BODY"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, transport := framingOf(t, map[string]answer{
				"site.test/":       {body: c.body + `<script></script>`},
				"site.test/field":  {body: field},
				"other.test/field": {body: field},
			})
			s := showWith(t, Options{Transport: transport, Downloads: t.TempDir(), ScriptBudget: waitAtMost})
			s.visit("https://site.test/" + c.at)
			s.running("", "f")
			for range 4 {
				s.frame()
			}

			const at = `document.activeElement.id || document.activeElement.nodeName`
			assert.Equal(t, c.want, focusIn{s.within("", at), s.within("f", at)})
		})
	}
}

// TestAFrameWithNothingToFocusTakesNoFocus has what cannot take the focus ask for it, in a frame of
// a frame: the page hears of no focus then.
func TestAFrameWithNothingToFocusTakesNoFocus(t *testing.T) {
	type held struct{ page, middle, told string }
	for field, want := range map[string]held{
		`<input id="inner" autofocus>`:                                                                 {"f", "g", "in"},
		`<input id="inner" autofocus disabled>`:                                                        {"BODY", "BODY", ""},
		`<div id="inner" autofocus>no</div>`:                                                           {"BODY", "BODY", ""},
		`<details><summary id="inner" autofocus>s</summary>t</details>`:                                {"f", "g", "in"},
		`<summary id="inner" autofocus>s</summary>`:                                                    {"BODY", "BODY", ""},
		`<details><summary>a</summary><summary id="inner" autofocus>s</summary></details>`:             {"BODY", "BODY", ""},
		`<input id="inner" autofocus style="visibility:hidden">`:                                       {"BODY", "BODY", ""},
		`<div style="visibility:hidden"><input id="inner" autofocus></div>`:                            {"BODY", "BODY", ""},
		`<div style="visibility:hidden"><input id="inner" autofocus style="visibility:visible"></div>`: {"f", "g", "in"},
		`<div inert><input id="inner" autofocus></div>`:                                                {"BODY", "BODY", ""},
		`<p id="inner" autofocus tabindex="-1">t</p>`:                                                  {"f", "g", "in"},
		`<p id="inner" autofocus tabindex="no">t</p>`:                                                  {"BODY", "BODY", ""},
		`<a id="inner" autofocus href="/">l</a>`:                                                       {"f", "g", "in"},
		`<a id="inner" autofocus>l</a>`:                                                                {"BODY", "BODY", ""},
		`<input id="inner" autofocus style="display:none">`:                                            {"BODY", "BODY", ""},
		`<input autofocus disabled><input id="inner" autofocus>`:                                       {"f", "g", "in"},
	} {
		t.Run(field, func(t *testing.T) {
			_, transport := framingOf(t, map[string]answer{
				"site.test/": {body: `<iframe id="f" src="/middle"></iframe><script>
					const told = [];
					addEventListener("focus", () => told.push("in"), true);
					addEventListener("blur", () => told.push("out"), true);
					</script>`},
				"site.test/middle": {body: `<iframe id="g" src="/field"></iframe><script></script>`},
				"site.test/field":  {body: field + `<script></script>`},
			})
			s := showWith(t, Options{Transport: transport, Downloads: t.TempDir(), ScriptBudget: waitAtMost})
			s.visit("https://site.test/")
			s.running("", "f")
			s.until("the inner frame ran", func() bool {
				return s.within("f", `document.getElementById("g").contentDocument.readyState`) == "complete"
			})
			for range 6 {
				s.frame()
			}

			const at = `document.activeElement.id || document.activeElement.nodeName`
			assert.Equal(t, want, held{s.within("", at), s.within("f", at), s.within("", `told.join()`)})
		})
	}
}

// TestAFrameTakesNoFocusFromItsReader has the frame's document come while the address is typed in,
// and after a press in the page.
func TestAFrameTakesNoFocusFromItsReader(t *testing.T) {
	for name, does := range map[string]func(s *shown){
		"who types an address":    func(s *shown) { s.doc.Focus(s.address) },
		"who pressed in the page": func(s *shown) { s.clickAt(s.inPage("text")) },
	} {
		t.Run(name, func(t *testing.T) {
			_, transport := framingOf(t, map[string]answer{
				"site.test/":      {body: `<p id="text">text</p><div id="holder"></div><script></script>`},
				"site.test/field": {body: `<input id="inner" autofocus><script></script>`},
			})
			s := showWith(t, Options{Transport: transport, Downloads: t.TempDir(), ScriptBudget: waitAtMost})
			s.visit("https://site.test/")
			s.running("")
			does(s)
			s.frame()
			before := s.doc.FocusedElement()

			s.does("", `holder.innerHTML = '<iframe id="f" src="/field"></iframe>'`)
			s.running("", "f")
			for range 4 {
				s.frame()
			}

			assert.Same(t, before, s.doc.FocusedElement())
			assert.Equal(t, "BODY", s.within("f", `document.activeElement.nodeName`))
		})
	}
}
