//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// TestAPagesStylesCountTheElementsThatDrawNothing has one of each before, after and in what is
// styled: Chrome 158 counts them all.
func TestAPagesStylesCountTheElementsThatDrawNothing(t *testing.T) {
	const sheet = `i { color: black }
		#before:nth-child(2) { color: lime } #before:first-child { color: red } KIND + #before { background: lime }
		#after:nth-last-child(2) { color: lime } #after:last-child { color: red }
		#round:empty { color: red } head + body { margin: 7px }`
	const said = `[
		...["before", "after", "round"].map((id) => getComputedStyle(document.getElementById(id)).color),
		getComputedStyle(before).backgroundColor, getComputedStyle(document.body).marginTop].join(" ")`
	const want = "rgb(0, 255, 0) rgb(0, 255, 0) rgb(0, 0, 0) rgb(0, 255, 0) 7px"

	for kind, markup := range map[string]string{
		"script": "<script></script>", "style": "<style></style>", "link": "<link>", "meta": "<meta>",
		"title": "<title></title>", "base": "<base>", "template": "<template></template>",
		"noscript": "<noscript></noscript>", "object": "<object></object>", "embed": "<embed>",
		"video": "<video></video>", "audio": "<audio></audio>",
	} {
		t.Run(kind, func(t *testing.T) {
			page := `<style>` + strings.ReplaceAll(sheet, "KIND", kind) + `</style><p>` + markup +
				`<i id="before">a</i></p><p><i id="after">b</i>` + markup + `</p><p id="round">` + markup + `</p>`
			s := &scripted{t: t}
			s.start(page, dom.Host{Budget: waitAtMost})

			if got := s.eval(said); got != want {
				t.Errorf("its page is styled %s, want %s", got, want)
			}
		})
	}
}
