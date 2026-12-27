//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

//nolint:lll // a script is one line of its table
func TestAnImportWithModifiersIsReadAsTheStandardHasIt(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{"in their order", `rules('url("/a.css" referrer-policy(no-referrer) cross-origin(anonymous))')`, `@import url("/a.css" cross-origin(anonymous) referrer-policy(no-referrer));`},
		{"the address of it", `sheetOf('url("/a.css" cross-origin(anonymous))').cssRules[0].href`, "/a.css"},
		{"one twice", `rules('url("/a.css" cross-origin(anonymous) cross-origin(anonymous))')`, ""},
		{"an address without quotes", `rules('url(/a.css cross-origin(anonymous))')`, ""},
		{"inserted", `(() => { try { sheetOf('"/a.css"').insertRule('@import url("/b.css" foo());', 0); return "taken"; } catch (error) { return error.name; } })()`, "SyntaxError"},
	} {
		s := run(t, `<script>
			const sheetOf = (what) => {
				const style = document.createElement("style");
				style.textContent = "@import " + what + ";";
				document.head.append(style);
				return style.sheet;
			};
			const rules = (what) => [...sheetOf(what).cssRules].map((rule) => rule.cssText).join();
		</script>`)
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
