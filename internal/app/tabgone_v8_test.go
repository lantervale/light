//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // a page is followed after its tab has gone

import (
	"runtime"
	"runtime/debug"
	"testing"
	"weak"

	"github.com/lantervale/ember/ui"
)

// TestNothingKeepsThePageOfAClosedTab closes a tab whose page has scripts and a frame, and looks for
// the page after one collection: what a finalizer still reached would take two.
func TestNothingKeepsThePageOfAClosedTab(t *testing.T) {
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<title>Closed</title><p id="p">Words</p><iframe src="/framed"></iframe><script>
			document.addEventListener("click", () => p.remove());
			setInterval(() => p.append("."), 10);
		</script>`),
		"/framed": typed("text/html", `<title>Framed</title><script>document.body.append("more")</script>`),
	})
	// A collection while the page lives would see to some finalizers before their time.
	percent := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(percent)
	s := show(t)
	page := func() weak.Pointer[ui.Document] {
		s.enter(srv.URL + "/")
		s.until("the page's scripts run", func() bool { return s.shownPage() != nil && s.session().scripts != nil })

		return weak.Make(s.shownPage().Doc)
	}()
	for range 5 {
		s.frame()
	}

	s.click("new-tab")
	s.closeTab(0)
	for range 5 {
		s.frame()
	}
	runtime.GC()

	if page.Value() != nil {
		t.Error("the page is still held after a collection")
	}
	runtime.KeepAlive(s)
}
