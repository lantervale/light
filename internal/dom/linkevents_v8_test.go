//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
)

const toldPage = `<head><script>
	const said = [];
	const say = (word) => { said.push(word); };
	document.addEventListener("DOMContentLoaded", () => say("ready"));
	addEventListener("load", () => say("window"));
</script>`

// TestALinkWrittenInThePageHearsOfItsSheet has the order of Chrome 159: a link hears once the script
// after it ran, and before the page is loaded.
func TestALinkWrittenInThePageHearsOfItsSheet(t *testing.T) {
	const sheet, bad = "data:text/css,p{color:red}", "data:text/css"
	link := func(name, href, more string) string {
		return `<link rel="stylesheet" id="` + name + `" href="` + href + `" ` + more +
			` onload="say('load ` + name + `')" onerror="say('error ` + name + `')">`
	}
	script := func(what string) string { return `<script>` + what + `</script>` }
	for name, c := range map[string]struct{ page, want string }{
		"between scripts": {
			script(`say(1)`) + link("a", sheet, "") + script(`say(2)`) + link("b", sheet, "") + script(`say(3)`),
			"1, 2, load a, 3, load b, ready, window",
		},
		"two before one script": {
			link("a", sheet, "") + link("b", bad, "") + script(`say(1)`), "1, load a, error b, ready, window",
		},
		"after the last script":   {script(`say(1)`) + link("a", sheet, ""), "1, load a, ready, window"},
		"listened to by the next": {link("a", sheet, "") + script(`a.onload = () => say("heard")`), "heard, ready, window"},
		"before a deferred script": {
			link("a", sheet, "") + `<script defer src="data:,say(1)"></script>`, "load a, 1, ready, window",
		},
		"refused by its integrity": {link("a", sheet, `integrity="sha256-AAAA"`), "error a, ready, window"},
		"disabled":                 {link("a", sheet, "disabled"), "ready, window"},
		"taken out by the next":    {link("a", sheet, "") + script(`a.remove()`), "load a, ready, window"},
		"led elsewhere by the next": {
			link("a", bad, "") + script(`a.href = "`+sheet+`"`), "error a, ready, load a, window",
		},
		"added by a script": {
			script(`const l = document.createElement("link"); l.rel = "stylesheet"; l.href = "` + sheet + `";
				l.onload = () => say("load"); document.head.append(l)`),
			"ready, load, window",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, toldPage+c.page)

			s.frames("the page's load", func() bool { return strings.Contains(s.eval(`said.join(", ")`), "window") })

			assert.Equal(t, c.want, s.eval(`said.join(", ")`))
		})
	}
}

func TestASheetOfAnotherMediumIsLoadedBeforeThePageIs(t *testing.T) {
	const at = "https://site.test/dir/print.css"
	s := &scripted{t: t, answers: map[string]dom.Response{at: {Status: pending}}}
	s.start(toldPage+`<link rel="stylesheet" href="print.css" media="print" onload="say('load')">`, dom.Host{})
	for range 5 {
		s.rt.Frame()
		s.layout()
	}
	assert.Equal(t, "ready", s.eval(`said.join(", ")`), "the page waits for it")

	s.eval(`document.querySelector("link").remove(), 0`)
	s.frames("the page's load", func() bool { return s.eval(`said.join(", ")`) == "ready, window" })
}
