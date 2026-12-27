//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// importing is a page whose script reads what a sheet two imports away
// says, and what lets that sheet come.
func importing(t *testing.T) (*scripted, func()) {
	t.Helper()
	held := make(chan struct{})
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		if r.URL.Path == "/first.css" {
			_, _ = w.Write([]byte(`@import "` + srv.URL + `/deep.css";`))
			return
		}
		select {
		case <-held:
			_, _ = w.Write([]byte(`#box { width: 120px }`))
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(srv.CloseClientConnections)

	s := run(t, `<style>@import "`+srv.URL+`/first.css";</style>
		<div id="box" style="height: 1px"></div>
		<script>
			window.read = getComputedStyle(box).width;
			addEventListener("load", () => { window.loaded = true; });
		</script>`)

	return s, func() { close(held) }
}

func (s *scripted) widthRead() string { return s.eval(`String(window.read)`) }

func TestAScriptWaitsForTheSheetsAnImportNames(t *testing.T) {
	s, come := importing(t)

	for range 20 {
		s.rt.Frame()
		s.layout()
		time.Sleep(5 * time.Millisecond)
	}
	if got := s.widthRead(); got != "undefined" {
		t.Fatalf("the script ran before the imported sheet, and read %s", got)
	}
	if now, at := s.rt.Next(); !now && at.IsZero() {
		t.Error("the page asks for no frame while its scripts wait")
	}

	come()
	s.frames("the script ran", func() bool { return s.widthRead() != "undefined" })
	if got := s.widthRead(); got != "120px" {
		t.Errorf("the script read a width of %s, want 120px", got)
	}
	s.frames("the page told it is loaded", func() bool { return s.eval(`String(window.loaded)`) == "true" })
}

func TestASheetThatNeverComesHoldsThePageForATimeOnly(t *testing.T) {
	s, _ := importing(t)
	if got := s.widthRead(); got != "undefined" {
		t.Fatalf("the script ran before the imported sheet, and read %s", got)
	}

	s.rt.StopWaitingForImports()
	s.rt.Frame()
	if got := s.widthRead(); got != "800px" && got != "784px" {
		t.Errorf("the script read a width of %s, want the page's own", got)
	}
}
