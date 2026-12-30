//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAScriptPutsInARuleOfEachNameThatChromeKnows: such a rule styles little or nothing in light, and
// a script that puts it in goes on, as in Chrome 159.
func TestAScriptPutsInARuleOfEachNameThatChromeKnows(t *testing.T) {
	names := strings.Fields(`:fullscreen :defined ::file-selector-button ::details-content :picture-in-picture :playing
		:muted :active-view-transition :paused :seeking :buffering :stalled :volume-locked :current :past :future
		:target-current :target-before :target-after :interest-source :interest-target :xr-overlay
		:-webkit-full-screen :-webkit-full-screen-ancestor :-webkit-full-page-media :-webkit-drag :-webkit-autofill
		:active-view-transition-type(a) ::slotted(img)::before ::file-selector-button:hover`)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			script := `
				const selector = "` + name + `";
				const put = (holder) => said(() => {
					const at = holder.insertRule(selector + " { color: red }", 0);

					return holder.cssRules[at].selectorText === selector;
				});

				return [put(sheet), put(rules[1])].join();`

			assert.Equal(t, "true,true", askedOfASheet(t, "@media all { p {} }", script))
		})
	}
}
