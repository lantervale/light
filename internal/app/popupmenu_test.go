package app //nolint:testpackage // the screen's menus are checked against the backend its window pops them up through

import (
	"slices"
	"testing"

	"github.com/lantervale/ember/platform"
	sysmenu "github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/netlog"
)

// popper is a backend that pops up the system's own menus, as macOS and
// Windows do, keeping each one asked for the test to close as the user
// would.
type popper struct {
	platform.Backend
	shown     []*platform.PopUp
	clipboard string
}

func (p *popper) PopUpMenu(m *platform.PopUp) bool {
	p.shown = append(p.shown, m)
	return true
}

// SetCursor shows nothing: the test has no screen.
func (p *popper) SetCursor(platform.Cursor) {}

// Clipboard and SetClipboard keep the clipboard's text, as the system's.
func (p *popper) Clipboard() string        { return p.clipboard }
func (p *popper) SetClipboard(text string) { p.clipboard = text }

// nativeLabels are a system menu's items as entries reads light's own.
func nativeLabels(items []*sysmenu.Item) string {
	out := make([]string, len(items))
	for i, item := range items {
		label := item.Title()
		if item.Separator() {
			label = "-"
		}
		if item.Disabled() {
			label += " (off)"
		}
		out[i] = label
	}
	return labels(out)
}

// popsUp right-clicks as click does, on a window whose backend pops up
// the system's menus, and is the menu the window asked for: light draws
// none of its own.
func (s *shown) popsUp(p *popper, click func()) *platform.PopUp {
	s.t.Helper()
	asked := len(p.shown)
	click()
	if len(p.shown) != asked+1 {
		s.t.Fatalf("a right click popped up %d menus of the system's", len(p.shown)-asked)
	}
	if s.menu.IsOpen() {
		s.t.Fatal("light draws its own menu over the system's")
	}
	return p.shown[len(p.shown)-1]
}

// sameMenuBothWays checks that a right click as click does pops up, on
// a window that has the system's menus, the items light draws on one
// that has none; native, when given, is the click on the first window.
func (s *shown) sameMenuBothWays(target string, click func(), native ...func()) {
	s.t.Helper()
	click()
	drawn := labels(s.entries())
	s.menu.Close()
	backend := &popper{}
	s.win.Attach(backend)
	defer s.win.Attach(nil)
	if len(native) > 0 {
		click = native[0]
	}
	menu := s.popsUp(backend, click)
	if got := nativeLabels(menu.Items()); got != drawn {
		s.t.Errorf("%s: the system's menu holds %s, light's own %s", target, got, drawn)
	}
	if at := s.win.Input().Mouse(); menu.At() != at {
		s.t.Errorf("%s: the system's menu is at %v, the pointer at %v", target, menu.At(), at)
	}
	menu.Close(nil)
	s.frame()
}

func TestEachTargetsMenuIsTheSystemsOwnWhereTheSystemHasOne(t *testing.T) {
	srv, _ := crypt(t)
	s := show(t)
	s.sameMenuBothWays("a new tab's page", func() { s.rightClick("page") })
	doc := s.visit(srv.URL + "/")
	s.sameMenuBothWays("the page", func() { s.rightClickAt(s.inPage("space")) })
	s.sameMenuBothWays("a link", func() { s.rightClickAt(s.inPage("vault")) })
	s.sameMenuBothWays("a picture", func() { s.rightClickAt(s.inPicture("map")) })
	s.sameMenuBothWays("a picture in a link", func() { s.rightClickAt(s.inPicture("door")) })
	words := doc.ByID("words").Children()[0]
	doc.Select(ui.Position{Node: words, Offset: 4}, ui.Position{Node: words, Offset: 16})
	s.sameMenuBothWays("selected text", func() { s.rightClickAt(s.inPage("words")) })
	s.sameMenuBothWays("a tab", func() { s.rightClick("tab-0") })
	s.sameMenuBothWays("a field", func() {
		s.click("address")
		s.doc.SetSelectionRange(s.address, 0, 4)
		s.rightClick("address")
	})

	s.toggleTools()
	s.visit(srv.URL + "/")
	s.until("every request of the page ended", func() bool {
		rows := s.session().log.Rows()
		return len(rows) >= 3 && !slices.ContainsFunc(rows, func(r netlog.Row) bool { return !r.Done })
	})
	s.frame()
	s.sameMenuBothWays("a request", func() { s.rightClickUntilMenu(s.requestRow("/site.css")) },
		func() { s.rightClick(s.requestRow("/site.css")) })
}

func TestAnItemChosenInTheSystemsMenuActsOnceAndADismissedMenuNothing(t *testing.T) {
	srv, _ := crypt(t)
	s := show(t)
	s.visit(srv.URL + "/vaults")
	backend := &popper{}
	s.win.Attach(backend)
	defer s.win.Attach(nil)

	menu := s.popsUp(backend, func() { s.rightClick("tab-0") })
	var duplicate *sysmenu.Item
	for _, item := range menu.Items() {
		if item.Title() == "Duplicate" {
			duplicate = item
		}
	}
	if duplicate == nil {
		t.Fatalf("the tab's menu has no Duplicate: %s", nativeLabels(menu.Items()))
	}
	menu.Close(duplicate)
	for range 4 {
		s.frame()
	}
	if len(s.browser.Tabs) != 2 {
		t.Fatalf("Duplicate chosen once leaves %d tabs", len(s.browser.Tabs))
	}

	dismissed := s.popsUp(backend, func() { s.rightClick("tab-0") })
	dismissed.Close(nil)
	for range 4 {
		s.frame()
	}
	if len(s.browser.Tabs) != 2 || s.menu.IsOpen() {
		t.Fatalf("a dismissed menu leaves %d tabs, light's own menu open %v", len(s.browser.Tabs), s.menu.IsOpen())
	}
}

func TestTheSystemsMenuHasTheTextSelectedInThePageAlone(t *testing.T) {
	srv, _ := crypt(t)
	s := show(t)
	doc := s.visit(srv.URL + "/")
	backend := &popper{}
	s.win.Attach(backend)
	defer s.win.Attach(nil)
	over := func(target, want string, click func()) {
		t.Helper()
		menu := s.popsUp(backend, click)
		if got := menu.SelectedText(); got != want {
			t.Errorf("the menu of %s has the text %q, want %q", target, got, want)
		}
		menu.Close(nil)
		s.frame()
	}
	page := func() { s.rightClickAt(s.inPage("words")) }
	over("a page with nothing selected", "", page)

	words := doc.ByID("words").Children()[0]
	doc.Select(ui.Position{Node: words, Offset: 4}, ui.Position{Node: words, Offset: 16})
	selected := doc.Selection().Text
	if selected == "" {
		t.Fatal("nothing is selected")
	}
	over("selected text", selected, page)
	over("a tab", "", func() { s.rightClick("tab-0") })
	over("a field", "", func() {
		s.click("address")
		s.doc.SetSelectionRange(s.address, 0, 4)
		s.rightClick("address")
	})
}
