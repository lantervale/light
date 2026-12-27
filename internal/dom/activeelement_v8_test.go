//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestTheActiveElementIsTheOneOfThePageWithTheFocus(t *testing.T) {
	s := run(t, `<div id="box"><input id="field"></div><button id="other">x</button>
		<script>const active = () => document.activeElement.id || document.activeElement.tagName;</script>`)
	draw := s.window()
	draw()
	for _, c := range []struct{ name, does, want string }{
		{"none", `0`, "BODY"},
		{"a field", `field.focus()`, "field"},
		{"another", `other.focus()`, "other"},
		{"taken off", `other.blur()`, "BODY"},
		{"what left the page with it", `field.focus(); box.remove()`, "BODY"},
	} {
		s.eval(c.does)
		draw()
		if got := s.eval(`active()`); got != c.want {
			t.Errorf("%s: the active element is %q, want %q", c.name, got, c.want)
		}
	}
}
