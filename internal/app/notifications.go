package app

import (
	"slices"
	"strconv"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/pkg/config"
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
	// asks are the sites whose pages asked to notify and that the person
	// has not answered, the oldest first.
	asks []string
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

// pagePermission is the permission to notify of a page of origin: its
// site's answer, within the system's. A site the person allowed is
// granted once the system lets light notify, and default until it says;
// a site they blocked, or a light that may not notify (one run outside
// an app bundle), is denied; any other is default.
func (p *Profile) pagePermission(origin string) string {
	system := p.notifying.notes.Permission()
	rule := p.config.NotifyRule(origin)
	switch {
	case rule == config.NotifyBlocked:
		return "denied"
	case system == platform.NotifyDenied || system == platform.NotifyUnavailable:
		return "denied"
	case rule == config.NotifyAllowed && system == platform.NotifyAllowed:
		return "granted"
	}
	return "default"
}

// askNotifications is a page of origin asking to notify: a site never
// answered waits for the person (notifyAsks), and one they allowed has
// the system asked, once, whether light may.
func (p *Profile) askNotifications(origin string) {
	switch p.config.NotifyRule(origin) {
	case config.NotifyAsk:
		if !slices.Contains(p.notifying.asks, origin) {
			p.notifying.asks = append(p.notifying.asks, origin)
		}
	case config.NotifyAllowed:
		p.notifying.notes.Ask()
	case config.NotifyBlocked:
	}
}

// answerNotifications keeps the person's answer for the site of origin,
// and asks the system for a site they allowed.
func (p *Profile) answerNotifications(origin string, rule config.NotifyRule) {
	p.notifying.asks = slices.DeleteFunc(p.notifying.asks, func(asking string) bool { return asking == origin })
	p.configure(func(c *config.Config) { *c = c.WithNotifyRule(origin, rule) })
	if rule == config.NotifyAllowed {
		p.notifying.notes.Ask()
	}
}

// pageNotifications are the notifications the scripts live of a tab's
// page show through the system's, as its site may.
func (s *Screen) pageNotifications(tab *tabs.Tab, live *running) *dom.Notifications {
	p := s.Profile
	origin := originOf(live.page.Address)
	show := func(note int, title, body string) {
		p.notifying.made++
		id := "light-" + strconv.Itoa(p.notifying.made)
		p.notifying.shown[id] = pageNote{screen: s, tab: tab, live: live, note: note}
		notification := platform.Notification{ID: id, Title: title, Text: body}
		p.notifying.notes.Notify(notification)
	}

	return &dom.Notifications{
		Permission: func() string { return p.pagePermission(origin) },
		Ask:        func() { p.askNotifications(origin) },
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

// noteClicked shows the tab of a notification clicked, in its window
// raised in front of light's others, and tells its page.
func (s *Screen) noteClicked(shown pageNote) {
	at := slices.Index(s.browser.Tabs, shown.tab)
	if at < 0 || s.sessionOf(shown.tab).scripts != shown.live {
		return
	}
	s.selectTab(at)
	s.win.Raise()
	shown.live.rt.NotificationClicked(shown.note)
}
