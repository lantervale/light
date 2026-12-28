//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAScriptReadsWhatItMade(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"fetch": {
			"const r = await fetch(made('text', 'text/plain')); " +
				"return [r.status, r.type, r.headers.get('content-type'), r.headers.get('content-length'), await r.text()]",
			"200,basic,text/plain,4,text",
		},
		"with a fragment":  {"return await (await fetch(made('text') + '#there')).text()", "text"},
		"no type it knows": {"return [(await fetch(made('text', 'odd'))).headers.get('content-type')]", ""},
		"revoked while it is read": {
			"const url = made('text'), got = fetch(url); URL.revokeObjectURL(url); return (await got).text()",
			"text",
		},
		"XMLHttpRequest": {
			"const x = new XMLHttpRequest(); x.open('GET', made('text')); " +
				"await new Promise((done) => { x.onload = done; x.send(); }); return [x.status, x.responseText]",
			"200,text",
		},
		"by POST": {"return (await fetch(made('text'), { method: 'POST' })).status", "TypeError"},
		"revoked": {"const url = made('text'); URL.revokeObjectURL(url); return (await fetch(url)).status", "TypeError"},
		"unknown": {
			"return (await fetch('blob:https://site.test/6b9f0f0e-0000-4000-8000-000000000000')).status",
			"TypeError",
		},
		"another's":   {"return (await fetch(others)).status", "TypeError"},
		"a sandbox's": {"return (await fetch(boxed)).status", "TypeError"},
	} {
		t.Run(name, func(t *testing.T) {
			s := making(t)
			others, boxed := s.within("other", "made(`theirs`)"), s.within("boxed", "made(`theirs`)")

			s.scriptGives("var got, others = '" + others + "', boxed = '" + boxed + "'; " +
				"(async () => {" + c.script + "})().then((v) => { got = String(v); }, (e) => { got = e.name; }); 0")
			s.until("the script was answered", func() bool { return s.scriptGives("typeof got") == `"string"` })

			assert.Equal(t, `"`+c.want+`"`, s.scriptGives("got"))
		})
	}
}
