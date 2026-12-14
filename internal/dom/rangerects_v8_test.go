//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

//nolint:lll // a script is one line of its table
func TestARangeOfTextHasTheRectanglesOfItsCharacters(t *testing.T) {
	s := run(t, `<div id="d" style="font-size: 20px; width: 40px">ab cd</div><p id="p">x</p>`)
	s.eval(`text = document.getElementById("d").firstChild; range = document.createRange();
	at = (from, to) => { range.setStart(text, from); range.setEnd(text, to); return range.getBoundingClientRect(); }`)
	for _, c := range []struct{ name, script, want string }{
		{"a character has its advance", `at(0, 1).width > 5`, "true"},
		{"the next starts where it ends", `Math.abs(at(1, 2).left - at(0, 1).right) < 0.01`, "true"},
		{"a character starts on its line", `at(0, 1).left === document.getElementById("d").getBoundingClientRect().left`, "true"},
		{"a part on each line", `at(1, 4); range.getClientRects().length`, "2"},
		{"bounds round both lines", `at(1, 4).height > at(0, 1).height`, "true"},
		{"no character, no rectangle", `at(2, 2); range.getClientRects().length`, "0"},
		{"across two text nodes", `range.setStart(text, 3); range.setEnd(document.getElementById("p").firstChild, 1); range.getClientRects().length`, "2"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}
