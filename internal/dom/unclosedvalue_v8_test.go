//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestAValueSetUnclosedIsClosedWhereItEnds(t *testing.T) {
	const page = `<div id="box" data-foo="#ff0099aa"></div>`
	s := run(t, page)
	const tools = `const box = document.getElementById("box");
const set = (property, value) => {
  box.removeAttribute("style");
  box.style.setProperty(property, value);
  return box.getAttribute("style");
};
const computed = (property) => getComputedStyle(box).getPropertyValue(property);`
	for _, c := range []struct{ name, script, want string }{
		{"a calc() left open is closed in the style attribute",
			`set("width", "calc(1px + 2px")`, "width: calc(1px + 2px);"},
		{"and computes whole", `set("width", "calc(1px + 2px"); computed("width")`, "3px"},
		{"two functions left open", `set("background-color", "attr(data-foo type(<color>"); computed("background-color")`,
			"rgba(255, 0, 153, 0.667)"},
		{"a string left open", `set("content", "'a"); box.style.getPropertyValue("content")`, `"a"`},
		{"a closed value stays as written", `set("width", "calc( 1px + 2px )")`, "width: calc( 1px + 2px );"},
		{"a parenthesis inside a string is no opening", `set("content", "'('")`, "content: '(';"},
	} {
		if got := s.eval(tools + c.script); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	s.quiet()
}
