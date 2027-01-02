//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The order is Chrome 159's, where a script follows the link, but for the error: Chrome waits for the sheet longer
// than light gives a page.
func TestAPageAndAFrameGoOnWithoutASheetThatNeverAnswers(t *testing.T) {
	const late = `<title>Late</title><script>
		const heard = [];
		addEventListener("DOMContentLoaded", () => heard.push("ready"));
		addEventListener("load", () => {
			heard.push("load");
			top.postMessage(heard.join(", "), "*");
		});
		</script>
		<link rel="stylesheet" href="/late.css" onload="heard.push('sheet')" onerror="heard.push('no sheet')">
		<script>heard.push("script")</script>`
	const told = `<p id="out"></p><script>
		addEventListener("message", (e) => { document.getElementById("out").textContent = e.data; });
		</script>`

	over := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		switch r.URL.Path {
		case "/late.css":
			<-over
		case "/page":
			_, _ = w.Write([]byte(told + late))
		case "/late":
			_, _ = w.Write([]byte(late))
		case "/framed":
			_, _ = w.Write([]byte(told + `<iframe src="/late"></iframe>`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(over) })

	for _, path := range []string{"/page", "/framed"} {
		t.Run(path, func(t *testing.T) {
			s := showWith(t, Options{Downloads: t.TempDir()})
			s.config.Timeout = 1

			s.visit(server.URL + path)
			s.until("the page told", func() bool { return s.pageText("out") != "" })

			heard := strings.Split(s.pageText("out"), ", ")
			equal(t, "the page heard", heard, []string{"script", "no sheet", "ready", "load"})
		})
	}
}
