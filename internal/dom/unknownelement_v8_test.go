//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test //nolint:lll // a page and its scripts are each one line

import "testing"

// An element of a tag ui has none for, a page's unknown or custom
// element, is matched by a type selector of its name and is inline by
// default, as in a browser.
func TestAnUnknownOrCustomElementIsMatchedByItsNameAndInline(t *testing.T) {
	s := run(t, `<head><style>final, x-a, foo, b { color: rgb(1, 2, 3) }
		main:has(span + final) .subject { color: rgb(4, 5, 6) }</style></head>
		<body><main><span id="subject" class="subject">s</span><span></span><final id="fin">fin</final></main>
		<x-a id="xa">x</x-a><FOO id="foo">f</FOO><b id="b">b</b><div id="div">d</div>`)
	for _, c := range []struct{ name, script, want string }{
		{"an unknown element by its name", `getComputedStyle(fin).color`, "rgb(1, 2, 3)"},
		{"a custom element", `getComputedStyle(xa).color`, "rgb(1, 2, 3)"},
		{"whatever the case", `getComputedStyle(foo).color`, "rgb(1, 2, 3)"},
		{"a known one still", `getComputedStyle(b).color`, "rgb(1, 2, 3)"},
		{"a div is none of them", `getComputedStyle(div).color`, "rgb(0, 0, 0)"},
		{":has() finds it", `getComputedStyle(subject).color`, "rgb(4, 5, 6)"},
		{"inline by default", `getComputedStyle(fin).display + " " + getComputedStyle(xa).display`, "inline inline"},
		{"one a script makes too", `(e => { e.textContent = "made"; document.body.appendChild(e);
			return getComputedStyle(e).color })(document.createElement("final"))`, "rgb(1, 2, 3)"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}
