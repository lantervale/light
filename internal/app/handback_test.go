package app //nolint:testpackage // the memory handed back is counted in place of the system's

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestMemoryIsHandedBackOnceForTabsClosedTogether(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var given atomic.Int32
		back := handBack{give: func() { given.Add(1) }}
		after := func(wait time.Duration, want int32) {
			t.Helper()
			time.Sleep(wait)
			synctest.Wait()
			if got := given.Load(); got != want {
				t.Fatalf("handed back %d times, want %d", got, want)
			}
		}

		for range 5 {
			back.soon()
			after(handBackAfter/2, 0)
		}
		after(handBackAfter, 1)
		after(time.Hour, 1)

		back.soon()
		after(2*handBackAfter, 2)

		back.soon()
		back.stop()
		after(time.Hour, 2)
	})
}

func TestClosingATabWithAPageHandsItsMemoryBack(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<title>A page</title>"))
	}))
	defer srv.Close()
	s := show(t)
	s.handing.give = func() {}

	s.click("new-tab")
	s.closeTab(1)
	s.frame()
	if s.handing.wait != nil {
		t.Fatal("asked for a tab that never had a page")
	}

	s.enter(srv.URL + "/")
	s.until("the page is there", func() bool { return s.shownPage() != nil })
	s.click("new-tab")
	s.closeTab(0)
	s.frame()
	if s.handing.wait == nil {
		t.Error("not asked for a tab with a page")
	}
}

// TestAClosedTabsNetworkLogIsEmptied is for the connections still being made for a closed tab's page: Go
// keeps the context of their request, and with it the log, until they are made or given up.
func TestAClosedTabsNetworkLogIsEmptied(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", "<title>A page</title>")})
	s := show(t)
	s.visit(srv.URL + "/")
	log := s.session().log
	if rows, _ := log.Weight(); rows == 0 {
		t.Fatal("the page's request is not in its log")
	}

	s.click("new-tab")
	s.closeTab(0)
	s.frame()

	if rows, bytes := log.Weight(); rows != 0 || bytes != 0 {
		t.Errorf("%d requests of %d bytes stay in the log of a closed tab", rows, bytes)
	}
}
