//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// notifier stands for the system's notifications: a permission, what
// was asked and what was shown.
type notifier struct {
	permission string
	asked      int
	shown      []string
}

func (n *notifier) host() dom.Host {
	return dom.Host{Notifications: &dom.Notifications{
		Permission: func() string { return n.permission },
		Ask:        func() { n.asked++ },
		Show: func(note int, title, body string) {
			n.shown = append(n.shown, fmt.Sprintf("%d %s: %s", note, title, body))
		},
	}}
}

// noted is a page that keeps what its notifications tell in seen.
const noted = `<script>var seen = [];
	const told = (note) => {
		for (const type of ["show", "error", "click", "close"]) note.addEventListener(type, () => seen.push(type));
		return note;
	};
</script>`

func TestAPageWithoutNotificationsIsDenied(t *testing.T) {
	s := run(t, noted)
	s.eval(`Notification.requestPermission().then((said) => seen.push("asked " + said)); told(new Notification("hi"))`)
	s.frames("the answer and the error", func() bool { return strings.Count(s.eval(`seen.join()`), ",") == 1 })
	got := s.eval(`[Notification.permission, ...seen.sort()].join()`)
	if got != "denied,asked denied,error" {
		t.Errorf("a page that may show no notification: %s", got)
	}
}

func TestRequestPermissionWaitsForThePersonsAnswer(t *testing.T) {
	n := &notifier{permission: "default"}
	s := &scripted{t: t}
	s.start(noted, n.host())
	s.eval(`Notification.requestPermission((said) => seen.push("callback " + said)).then((said) => seen.push(said))`)
	s.rt.Frame()
	if got := s.eval(`seen.join()`); got != "" || n.asked != 1 {
		t.Fatalf("before the person answered, the page was told %q and the system asked %d times", got, n.asked)
	}
	n.permission = "granted"
	s.frames("the answer", func() bool { return s.eval(`seen.length`) == "2" })
	if got := s.eval(`[Notification.permission, ...seen].join()`); got != "granted,callback granted,granted" {
		t.Errorf("once the person answered: %s", got)
	}
	s.quiet()
}

func TestAGrantedNotificationIsShownAndToldOfItsClick(t *testing.T) {
	n := &notifier{permission: "granted"}
	s := &scripted{t: t}
	s.start(noted, n.host())
	s.eval(`var note = told(new Notification("Mail", { body: "One new", tag: "inbox" }))`)
	s.frames("show", func() bool { return s.eval(`seen.join()`) == "show" })
	if len(n.shown) != 1 || n.shown[0] != "1 Mail: One new" {
		t.Fatalf("the system was given %q", n.shown)
	}
	if got := s.eval(`[note.title, note.body, note.tag, note.dir].join()`); got != "Mail,One new,inbox,auto" {
		t.Errorf("the notification reads %s", got)
	}
	s.rt.NotificationClicked(1)
	s.rt.Frame()
	s.eval(`note.close()`)
	s.rt.NotificationClicked(1)
	s.frames("close", func() bool { return s.eval(`seen.join()`) == "show,click,close" })
	s.quiet()
}
