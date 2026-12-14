package app //nolint:testpackage // what the system opens is checked against the screen's tabs

import (
	"testing"

	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/world"

	"github.com/lantervale/light/pkg/files"
)

func TestAFileTheSystemHandsOpensInATabOfItsOwnAsChosen(t *testing.T) {
	page, below, _ := localSite(t)
	s := show(t)
	s.win.Minimize()
	world.Emit(s.world, platform.FilesOpened{Paths: []string{page, below}})
	address := files.Address(page)
	s.until("the files' tabs", func() bool { return len(s.browser.Tabs) == 3 })
	s.until("the file's page", func() bool {
		shown := s.sessionOf(s.browser.Tabs[1]).pages[address]
		return shown != nil && shown.Doc != nil
	})
	if got := s.sessionOf(s.browser.Tabs[1]).pages[address].Err; got != nil {
		t.Fatalf("the file the Finder handed failed: %v", got)
	}
	if s.browser.Tabs[2].Current() != files.Address(below) {
		t.Fatalf("the second file opened at %s", s.browser.Tabs[2].Current())
	}
	if s.win.Minimized() {
		t.Error("the files opened in a window left in the Dock")
	}
}

func TestALinkTheSystemHandsOpensOnlyWhenItIsOfTheWeb(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", "<title>Linked</title>")})
	s := show(t)
	s.win.Minimize()
	world.Emit(s.world, platform.LinkOpened{URL: "javascript:alert(1)"})
	world.Emit(s.world, platform.LinkOpened{URL: "file:///etc/hosts"})
	world.Emit(s.world, platform.LinkOpened{URL: srv.URL + "/"})
	s.until("the link's tab", func() bool { return len(s.browser.Tabs) > 1 })
	s.frame()
	if len(s.browser.Tabs) != 2 || s.browser.Tab().Current() != srv.URL+"/" {
		t.Fatalf("%d tabs, the shown one at %s", len(s.browser.Tabs), s.browser.Tab().Current())
	}
	if s.win.Minimized() {
		t.Error("the link opened in a window left in the Dock")
	}
}
