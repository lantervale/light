//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

// TestAScriptAsksWhetherAnElementIsVisible holds the answers Chrome 159 gives.
func TestAScriptAsksWhetherAnElementIsVisible(t *testing.T) {
	s := run(t, `<body>
		<div id="shown">shown</div>
		<div id="empty"></div>
		<div id="gone" style="display: none"><p id="ingone">in it</p></div>
		<div id="contents" style="display: contents"><p id="incontents">in it</p></div>
		<div id="unseen" style="visibility: hidden">unseen<p id="seenagain" style="visibility: visible">seen</p></div>
		<div id="clear" style="opacity: 0"><p id="inclear">in it</p></div>
		<div id="skipped" style="content-visibility: hidden"><p id="inskipped">in it</p></div>
		<details><summary>more</summary><p id="folded">folded</p></details>`)
	for _, c := range []struct{ name, script, want string }{
		{"one shown", `shown.checkVisibility()`, "true"},
		{"one without content", `empty.checkVisibility()`, "true"},
		{"not displayed", `gone.checkVisibility()`, "false"},
		{"in one not displayed", `ingone.checkVisibility()`, "false"},
		{"without a box of its own", `contents.checkVisibility()`, "false"},
		{"in one without a box", `incontents.checkVisibility()`, "true"},
		{"out of the page", `document.createElement("p").checkVisibility()`, "false"},
		{"visibility is not asked for", `unseen.checkVisibility()`, "true"},
		{"visibility asked for", `unseen.checkVisibility({ visibilityProperty: true })`, "false"},
		{"visibility by its older name", `unseen.checkVisibility({ checkVisibilityCSS: true })`, "false"},
		{"visible in a hidden one", `seenagain.checkVisibility({ visibilityProperty: true })`, "true"},
		{"opacity is not asked for", `clear.checkVisibility()`, "true"},
		{"opacity asked for", `clear.checkVisibility({ opacityProperty: true })`, "false"},
		{"opacity by its older name", `clear.checkVisibility({ checkOpacity: true })`, "false"},
		{"opacity of one above", `inclear.checkVisibility({ opacityProperty: true })`, "false"},
		{"one whose content is skipped", `skipped.checkVisibility()`, "true"},
		{"in skipped content", `inskipped.checkVisibility()`, "false"},
		{"in closed details", `folded.checkVisibility()`, "false"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}
