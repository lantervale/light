//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

//nolint:lll // a script is one line of its table
func TestAStyleIsIterableOverItsProperties(t *testing.T) {
	s := run(t, styledPage)
	for _, c := range []struct{ name, script, want string }{
		{"an element's style", `box.style.cssText = "color: red; margin: 1px"; [...box.style].join()`, "color,margin-top,margin-right,margin-bottom,margin-left"},
		{"a rule's style", `Array.from(own.sheet.cssRules[0].style).join()`, "width,height"},
		{"a computed style has every listed property", `(s => { const names = [...s]; return names.length === s.length && names.includes("color") })(getComputedStyle(box))`, "true"},
		{"revert on an unstyled element changes nothing", `((e, s) => { const names = ["color", "margin-top", "display", "font-size", "width"]; const before = names.map(n => s.getPropertyValue(n)); for (const n of names) e.style.setProperty(n, "revert"); return names.filter((n, i) => s.getPropertyValue(n) !== before[i]).join() })(...(e => [e, getComputedStyle(e)])(Object.assign(document.body.appendChild(document.createElement("p")), { textContent: "p" })))`, ""},
		{"the names pair with getPropertyValue", `(s => [...s].every(name => typeof s.getPropertyValue(name) === "string"))(getComputedStyle(box))`, "true"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}
