package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPageIsShownBeforeItsIconAndItsTabTakesItWhenItComes(t *testing.T) {
	icon := picture(t, 16, 16)
	came := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<p id="name">Ready</p>`))
		case "/favicon.ico":
			<-came
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(icon)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() {
		select {
		case <-came:
		default:
			close(came)
		}
	})
	address := server.URL + "/"
	s := show(t)

	s.enter(address)
	s.until("the page is shown without its icon", func() bool { return s.showing() == "Ready" && !s.loading() })
	s.click("all-tabs")
	if got := src(s.strip[0].icon); got != "" {
		t.Errorf("the tab shows %q before the icon came", got)
	}

	close(came)

	s.until("the tab shows the icon", func() bool { return src(s.strip[0].icon) == faviconOf(address) })
	if !s.list.HasClass("shown") {
		t.Error("the icon that came closed the list of the tabs")
	}
}
