//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"
)

func TestAPagesModulesAreReadFromItsBase(t *testing.T) {
	s := serve(t, map[string]file{
		"/": page(said + `<base href="/skin/"><script type="importmap">{ "imports": { "lib": "./lib.js" } }</script>
			<script type="module">import "./m.js"; import "lib"; say("own", import.meta.url)</script>`),
		"/skin/m.js":   js(`say("m", import.meta.url)`),
		"/skin/lib.js": js(`say("lib", import.meta.url)`),
	})
	p := visit(t, s)
	p.order(strings.ReplaceAll("m:AT/m.js lib:AT/lib.js own:AT/", "AT", s.URL+"/skin"))
}

func TestABaseThatHoldsDataIsNone(t *testing.T) {
	s := run(t, `<!DOCTYPE html><base href="data:text/css,"><p>`)
	if got := s.eval(`document.baseURI`); got != address {
		t.Errorf("the base is %q", got)
	}
}
