//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Read, change, read again, all in one script: what light keeps of a computed
// style is let go of when a sheet changes. A custom property shows it, as
// light checks no value for it.
func TestAComputedStyleIsReadAgainAfterAScriptChangedASheet(t *testing.T) {
	for change, want := range map[string]string{
		`rule.style.setProperty("--v", "blue")`:   "blue",
		`rule.style.removeProperty("--v")`:        "",
		`rule.style.cssText = "--v: blue"`:        "blue",
		`sheet.insertRule("#a { --v: blue }", 1)`: "blue",
		`sheet.deleteRule(0)`:                     "",
		`sheet.disabled = true`:                   "",
		`sheet.media.mediaText = "print"`:         "",
		`made.replaceSync("#a { --v: blue }")`:    "blue",
	} {
		t.Run(change, func(t *testing.T) {
			s := run(t, `<style>#a { --v: red }</style><div id="a"><i id="in">x</i></div><script>
				const sheet = document.styleSheets[0], rule = sheet.cssRules[0], made = new CSSStyleSheet();
				document.adoptedStyleSheets = [made];
				const read = () => getComputedStyle(document.getElementById("in")).getPropertyValue("--v");
			</script>`)

			got := s.eval(`{ const was = read(); ` + change + `; was + " then " + read() }`)

			assert.Equal(t, "red then "+want, got)
		})
	}
}
