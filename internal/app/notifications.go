package app

import (
	"slices"
	"strconv"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/pkg/tabs"
)

// notifying is what the windows share of the system's notifications:
// ember's notifier, the clicks it tells of, and the notifications the
// pages showed, by the ID the system knows each by.
type notifying struct {
	notes   *platform.Notifier
	clicked world.Reader[platform.NotificationClicked]
	shown   map[string]pageNote
	made    int
}

// pageNote is a notification a page showed: the screen and the tab it is
// in, the scripts that showed it and the number they know it by.
type pageNote struct {
	screen *Screen
	tab    *tabs.Tab
	live   *running
	note   int
}

// Notifier is light's notifier, for the World: the platform shows the
// pages' notifications once it is there.
func (p *Profile) Notifier() *platform.Notifier { return p.notifying.notes }

// pagePermission is a page's permission to notify, as the system says:
// default until the person answers, denied for a light that may not
// notify, as one run outside an app bundle.
func (p *Profile) pagePermission() string {
	switch p.notifying.notes.Permission() {
	case platform.NotifyAllowed:
		return "granted"
	case platform.NotifyDenied, platform.NotifyUnavailable:
		return "denied"
	case platform.NotifyUnknown:
	}
	return "default"
}

// pageNotifications are the notifications the scripts live of a tab's
// page show through the system's.
func (s *Screen) pageNotifications(tab *tabs.Tab, live *running) *dom.Notifications {
	p := s.Profile
	show := func(note int, title, body string) {
		p.notifying.made++
		id := "light-" + strconv.Itoa(p.notifying.made)
		p.notifying.shown[id] = pageNote{screen: s, tab: tab, live: live, note: note}
		notification := platform.Notification{ID: id, Title: title, Text: body}
		p.notifying.notes.Notify(notification)
	}

	return &dom.Notifications{
		Permission: p.pagePermission,
		Ask:        p.notifying.notes.Ask,
		Show:       show,
	}
}

// readClicks brings the tab of each notification clicked forward and
// tells its page, when the scripts that showed it still run there.
func (p *Profile) readClicks(w *world.World) {
	for click := range p.notifying.clicked.Read(w) {
		shown, ok := p.notifying.shown[click.ID]
		if !ok {
			continue
		}
		delete(p.notifying.shown, click.ID)
		shown.screen.noteClicked(shown)
	}
}

// noteClicked shows the tab of a notification clicked and tells its page.
func (s *Screen) noteClicked(shown pageNote) {
	at := slices.Index(s.browser.Tabs, shown.tab)
	if at < 0 || s.sessionOf(shown.tab).scripts != shown.live {
		return
	}
	s.selectTab(at)
	shown.live.rt.NotificationClicked(shown.note)
}
