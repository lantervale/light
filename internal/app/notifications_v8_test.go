//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the notifications are checked against the screen's tabs and the profile's notifier

import (
	"testing"

	"github.com/lantervale/ember/platform"
)

// notifyingPage is a page that keeps in seen what its notification and
// requestPermission() tell.
const notifyingPage = `<title>Mail</title><script>var seen = [], note;
	window.notify = () => {
		note = new Notification("Mail", { body: "One new" });
		for (const type of ["show", "error", "click"]) note.addEventListener(type, () => seen.push(type));
	};
	window.ask = () => Notification.requestPermission().then((said) => seen.push("asked " + said));
</script>`

// pageSays is what the page of the shown tab says of its notifications.
func (s *shown) pageSays(script string) string {
	s.t.Helper()
	live := s.session().scripts
	if live == nil {
		s.t.Fatal("the page runs no scripts")
	}
	got, err := live.rt.Evaluate(script)
	if err != nil {
		s.t.Fatal(err)
	}
	return got
}

func TestALightThatMayNotNotifyDeniesThePage(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", notifyingPage)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
	if got := s.pageSays(`Notification.permission`); got != `"default"` {
		t.Fatalf("before the system said, the page's permission is %s", got)
	}
	s.Notifier().SyncPermission(platform.NotifyUnavailable)
	s.pageSays(`ask(); notify()`)
	s.until("the answer and the error", func() bool { return s.pageSays(`seen.length`) == "2" })
	if got := s.pageSays(`[Notification.permission, ...seen.sort()].join()`); got != `"denied,asked denied,error"` {
		t.Errorf("a light run outside an app bundle: %s", got)
	}
	if shown := s.Notifier().TakeNotifications(); len(shown) != 0 {
		t.Errorf("the system was given %v", shown)
	}
}

func TestAPagesNotificationIsTheSystemsAndItsClickBringsItsTabForward(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", notifyingPage)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
	s.Notifier().SyncPermission(platform.NotifyAllowed)
	s.pageSays(`notify()`)
	s.until("show", func() bool { return s.pageSays(`seen.join()`) == `"show"` })
	shown := s.Notifier().TakeNotifications()
	if len(shown) != 1 || shown[0].Title != "Mail" || shown[0].Text != "One new" || shown[0].ID == "" {
		t.Fatalf("the system was given %+v", shown)
	}
	s.newTab()
	s.frame()
	if s.browser.Active != 1 {
		t.Fatalf("tab %d shown after a new tab", s.browser.Active)
	}
	s.Notifier().SyncClicked(shown[0].ID)
	s.until("the page's tab forward", func() bool { return s.browser.Active == 0 })
	s.until("click", func() bool { return s.pageSays(`seen.join()`) == `"show,click"` })
}
