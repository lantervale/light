//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// builtSheet is written as the tools that build the sheets of large sites leave theirs, GitHub's
// first: rules whose whole selector is an empty :is(), names of another browser's parts, and names
// that no browser knows, among those that count.
const builtSheet = `
	@charset "utf-8";
	:root, [data-color-mode="light"] { --size: 16px; }
	* { box-sizing: border-box; }
	:is() { content: ""; position: absolute; top: 50%; left: 50%; width: 100%; height: 100%; }
	:where() { display: none; }
	@media all {
		:is() { position: absolute; width: 100%; min-height: 48px; transform: translate(-50%, -50%); }
		.none:is(), .none:where(,) { position: fixed; }
	}
	@layer base {
		:is(:where(), :-moz-focusring) { position: fixed; }
		.octicon { display: inline-block; overflow: visible !important; }
	}
	.button { position: relative; padding: 4px; }
	.button::-moz-focus-inner { border: 0; }
	.button:is(.primary, :nope) { z-index: 3; }
	.button:not(:is()) { opacity: 0.5; }
	.list > li:nth-child(1 of :is()) { position: sticky; }
	@supports selector(:is()) { .list { display: none; } }
`

// TestASheetAsLargeSitesBuildThemLeavesThePageInPlace looks at what applies, and not only at what is read.
func TestASheetAsLargeSitesBuildThemLeavesThePageInPlace(t *testing.T) {
	s := run(t, `<style>`+builtSheet+`</style>
		<main><ul class="list"><li><a class="button primary none">
			<svg class="octicon" viewBox="0 0 16 16" width="16" height="16"><path d="M0 0h16v16z"/></svg>
		</a></li></ul></main>`)

	got := s.eval(`(() => {
		const shown = (selector) => {
			const { position, display, zIndex, opacity } = getComputedStyle(document.querySelector(selector));
			return [selector, position, display, zIndex, opacity].join(" ");
		};
		const { width, height } = document.querySelector("svg").getBoundingClientRect();

		return [...["main", ".list", "li", ".button", "svg"].map(shown), width + "x" + height].join("; ");
	})()`)

	want := "main static block auto 1; .list static block auto 1; li static list-item auto 1; " +
		".button relative inline 3 0.5; svg static inline-block auto 1; 16x16"
	assert.Equal(t, want, got)
}
