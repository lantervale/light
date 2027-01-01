//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAScriptAddedIsNotAskedForWhereARedirectLeavesThePolicy is of a page, and of a frame, that add a script
// and a module whose address leads to another origin.
func TestAScriptAddedIsNotAskedForWhereARedirectLeavesThePolicy(t *testing.T) {
	var asked atomic.Int32
	far := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked.Add(1)
		w.Header().Set("Content-Type", "text/javascript")
		w.Header().Set("Access-Control-Allow-Origin", "*")
	}))
	t.Cleanup(far.Close)

	const adding = `<title>adding</title><body><script>
		const heard = [];
		for (const type of ["", "module"]) {
			const script = document.createElement("script");
			script.type = type;
			script.src = "/away.js?" + type;
			script.onload = () => heard.push("load");
			script.onerror = () => heard.push("error");
			document.body.append(script);
		}
	</script>`
	near := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/away.js":
			http.Redirect(w, r, far.URL+"/far.js", http.StatusFound)
		case "/framing":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<iframe id="in" src="/adding"></iframe>`))
		default:
			w.Header().Set("Content-Type", "text/html")
			w.Header().Set("Content-Security-Policy", "script-src 'self' 'unsafe-inline'")
			_, _ = w.Write([]byte(adding))
		}
	}))
	t.Cleanup(near.Close)

	for path, in := range map[string]string{"/adding": "", "/framing": "in"} {
		t.Run(path, func(t *testing.T) {
			s := showWith(t, Options{Downloads: t.TempDir()})

			s.visit(near.URL + path)
			s.running(in)
			s.becomes(in, `heard.join()`, "error,error")

			assert.Zero(t, asked.Load(), "the other origin was asked")
		})
	}
}
