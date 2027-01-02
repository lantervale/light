//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/image/font/gofont/gobold"
)

// As Chrome 159: a frame that is not on screen loads all the same, and one without a box does not wait for its
// font.
func TestAPageLoadsWhoseFrameIsNotOnScreen(t *testing.T) {
	const outer = `<p id="out"></p><script>
		const heard = [], out = document.getElementById("out");
		addEventListener("message", (e) => heard.push(e.data));
		addEventListener("load", () => { heard.push("loaded"); });
		setInterval(() => { if (heard.includes("loaded")) out.textContent = heard.join(", "); }, 10);
		</script>`
	const inner = `<style>@font-face { font-family: Own; src: url(FONT); } p { font-family: Own; }</style><p>text</p>
		<script>
		addEventListener("load", () => top.postMessage("frame loaded", "*"));
		document.fonts.ready.then(() => top.postMessage("fonts " + document.fonts.status, "*"));
		</script>`
	const frame = `<iframe src="/inner"></iframe>`

	for name, c := range map[string]struct {
		body, font string
		fonts      bool
	}{
		"on screen":            {frame, "/own.ttf", true},
		"below the fold":       {`<div style="height: 9000px"></div>` + frame, "/own.ttf", true},
		"beside the page":      {`<div style="position: absolute; left: -9999px">` + frame + `</div>`, "/own.ttf", true},
		"invisible":            {`<div style="visibility: hidden">` + frame + `</div>`, "/own.ttf", true},
		"of no size":           {`<iframe src="/inner" width="0" height="0" style="border: 0"></iframe>`, "/own.ttf", true},
		"without a box":        {`<div style="display: none">` + frame + `</div>`, "/own.ttf", false},
		"with a lost font":     {`<div style="height: 9000px"></div>` + frame, "/lost.ttf", true},
		"never, without a box": {`<div style="display: none">` + frame + `</div>`, "/never.ttf", false},
		"never, in one without a box": {
			`<div style="display: none"><iframe src="/between"></iframe></div>`, "/never.ttf", false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			over := make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/":
					w.Header().Set("Content-Type", "text/html")
					_, _ = w.Write([]byte(outer + c.body))
				case "/between":
					w.Header().Set("Content-Type", "text/html")
					_, _ = w.Write([]byte(frame + `<script>let waits = true</script>`))
				case "/inner":
					w.Header().Set("Content-Type", "text/html")
					_, _ = w.Write([]byte(strings.Replace(inner, "FONT", c.font, 1)))
				case "/own.ttf":
					_, _ = w.Write(gobold.TTF)
				case "/never.ttf":
					<-over
				default:
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(server.Close)
			t.Cleanup(func() { close(over) })

			s := showWith(t, Options{Downloads: t.TempDir()})
			s.visit(server.URL + "/")
			s.until("the page loaded", func() bool { return s.pageText("out") != "" })

			if heard := s.pageText("out"); !strings.Contains(heard, "frame loaded, ") {
				t.Errorf("the page heard %q, want its frame loaded before it", heard)
			}
			if !c.fonts {
				return
			}
			s.until("the frame's fonts are ready", func() bool { return strings.Contains(s.pageText("out"), "fonts loaded") })
		})
	}
}
