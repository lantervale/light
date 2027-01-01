//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"crypto/sha256"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/pkg/fetch"
)

func hashOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
}

const ranScript, redSheet = `say('ran')`, `p{color:red}`

// TestAScriptIsHeldToItsIntegrity has what Chrome 159 runs of a script with an integrity, written in the
// page, as a module, and added by a script.
func TestAScriptIsHeldToItsIntegrity(t *testing.T) {
	wrong := hashOf("another")
	for name, c := range map[string]struct{ integrity, want string }{
		"right":               {hashOf(ranScript), "ran, load"},
		"wrong":               {wrong, "error"},
		"one of two":          {wrong + " " + hashOf(ranScript), "ran, load"},
		"none":                {"", "ran, load"},
		"of no kind it knows": {"md5-abc", "ran, load"},
	} {
		t.Run(name, func(t *testing.T) {
			const heard = ` onload="say('load')" onerror="say('error')"></script>`
			src := ` src="data:text/javascript,` + ranScript + `" integrity="` + c.integrity + `"`
			for how, markup := range map[string]string{
				"written":  `<script` + src + heard,
				"a module": `<script type="module"` + src + heard,
				"added": `<script>adds("script", { src: "data:text/javascript," + ` + "`" + ranScript + "`" + `,
					integrity: "` + c.integrity + `" })</script>`,
			} {
				s := run(t, heardPage+markup)
				s.frames("the end", func() bool { return s.eval(`/load|error/.test(told())`) == "true" })
				assert.Equal(t, c.want, s.eval(`told()`), how)
			}
		})
	}
}

func TestASheetIsHeldToItsIntegrity(t *testing.T) {
	const colour = `getComputedStyle(document.getElementById("p")).color`
	for name, c := range map[string]struct{ integrity, colour, heard string }{
		"right": {hashOf(redSheet), "rgb(255, 0, 0)", "load"},
		"wrong": {hashOf("another"), "rgb(0, 0, 0)", "error"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<link rel="stylesheet" href="data:text/css,`+redSheet+`" integrity="`+c.integrity+`"><p id="p">x`)
			assert.Equal(t, c.colour, s.eval(colour), "written")

			s = run(t, heardPage+`<p id="p">x`)
			s.eval(`adds("link", { rel: "stylesheet", href: "data:text/css,` + redSheet + `",
				integrity: "` + c.integrity + `" }), 0`)
			s.frames("the end", func() bool { return s.eval(`told()`) == c.heard })
			assert.Equal(t, c.colour, s.eval(colour), "added")
		})
	}
}

// TestAnElementWithAnIntegrityAsksToReadWhatItNames has a script without crossorigin keep to the page's
// origin once it names a hash: a hash would else tell of what the page may not read.
func TestAnElementWithAnIntegrityAsksToReadWhatItNames(t *testing.T) {
	right := hashOf(ranScript)
	for name, c := range map[string]struct {
		set               string
		mode, credentials string
	}{
		"no integrity":     {`crossOrigin: ""`, "", ""},
		"no crossorigin":   {`integrity: "` + right + `"`, "same-origin", "same-origin"},
		"crossorigin":      {`integrity: "` + right + `", crossOrigin: ""`, "cors", "same-origin"},
		"with credentials": {`integrity: "` + right + `", crossOrigin: "use-credentials"`, "cors", "include"},
	} {
		t.Run(name, func(t *testing.T) {
			s := &scripted{t: t, answers: map[string]dom.Response{
				"https://cdn.test/a.js": {Status: 200, Text: ranScript, Body: []byte(ranScript)},
			}}
			s.start(heardPage+`<script>adds("script", { src: "https://cdn.test/a.js", `+c.set+` })</script>`, dom.Host{})

			s.frames("the end", func() bool { return s.eval(`told()`) == "ran, load" })

			q := s.fetched[0]
			assert.Equal(t, c.mode, q.Mode)
			assert.Equal(t, c.credentials, q.Credentials)
		})
	}
}

func TestAnImportMapHoldsModulesToTheirIntegrity(t *testing.T) {
	for name, c := range map[string]struct{ integrity, want string }{
		"right": {hashOf(ranScript), "ran, done"},
		"wrong": {hashOf("another"), "TypeError"},
	} {
		t.Run(name, func(t *testing.T) {
			s := &scripted{t: t, answers: map[string]dom.Response{"https://site.test/dir/m.js": {
				Status: 200, Body: []byte(ranScript), Header: map[string]string{"Content-Type": "text/javascript"}, Kind: "basic",
			}}}
			s.start(heardPage+`<script type="importmap">{ "integrity": { "./m.js": "`+c.integrity+`" } }</script>
				<script>import("./m.js").then(() => say("done"), (e) => say(e.name))</script>`, dom.Host{})

			s.frames("the end", func() bool { return s.eval(`told()`) == c.want })
		})
	}
}

func TestAFetchIsHeldToItsIntegrity(t *testing.T) {
	const refused = "TypeError: Failed to fetch"
	right, wrong := hashOf("text"), hashOf("another")
	for name, c := range map[string]struct {
		integrity string
		kind      fetch.Kind
		want      string
	}{
		"right":                         {right, fetch.Basic, "text"},
		"wrong":                         {wrong, fetch.Basic, refused},
		"of no kind it knows":           {"md5-abc", fetch.Basic, "text"},
		"what the page may not read":    {right, fetch.Opaque, refused},
		"that, of no kind it knows too": {"md5-abc", fetch.Opaque, refused},
	} {
		t.Run(name, func(t *testing.T) {
			s := &scripted{t: t, answers: map[string]dom.Response{
				"https://site.test/a": {Status: 200, Body: []byte("text"), Kind: string(c.kind)},
			}}
			s.start(heardPage+`<script>
				const request = new Request("/a", { integrity: "`+c.integrity+`" });
				fetch(request).then((r) => r.text()).then(say, (e) => say(e.name + ": " + e.message));
			</script>`, dom.Host{})

			s.frames("the answer", func() bool { return s.eval(`said.length`) == "1" })

			assert.Equal(t, c.want, s.eval(`told()`))
			assert.Equal(t, c.integrity, s.eval(`new Request(request).integrity`))
		})
	}
}
