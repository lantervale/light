package app //nolint:testpackage // the menus are read off the screen's window and run on its tabs

import (
	"runtime"
	"slices"
	"testing"

	"github.com/lantervale/ember/input"
	barmenu "github.com/lantervale/ember/platform/menu"
)

// titles are the titles of a menu's items, a separator as "-".
func titles(m *barmenu.Menu) []string {
	var out []string
	for _, it := range m.Items() {
		if it.Separator() {
			out = append(out, "-")
			continue
		}
		out = append(out, it.Title())
	}
	return out
}

// barItem is the item titled title in the menu titled under of the
// window's menus.
func barItem(t *testing.T, s *shown, under, title string) *barmenu.Item {
	t.Helper()
	bar := s.win.Menus()
	if bar == nil {
		t.Fatal("the window has no menus")
	}
	for _, top := range bar.Items() {
		if top.Title() != under {
			continue
		}
		for _, it := range top.Submenu().Items() {
			if it.Title() == title {
				return it
			}
		}
	}
	t.Fatalf("no %q in the menu %q", title, under)
	return nil
}

func TestTheWindowCarriesLightsMenusForTheTopBar(t *testing.T) {
	s := show(t)
	bar := s.win.Menus()
	if bar == nil {
		t.Fatal("the window has no menus")
	}
	if got := titles(bar); !slices.Equal(got, []string{"File", "Edit", "View", "History", "Help"}) {
		t.Fatalf("the bar holds %v", got)
	}
	want := map[string][]string{
		"File": {
			"New tab",
			"New window",
			openFileName,
			"-",
			"Address",
			"-",
			savePageName,
			"-",
			"Close tab",
			"-",
			settings,
		},
		"Edit":    {findName, "Find next", "Find previous"},
		"View":    {reloads, "-", "Zoom in", "Zoom out", "Actual size", "-", "View page source", "Developer tools"},
		"History": {"Back", "Forward", "-", visited, saves, "-", "Bookmark this page", bookmarked},
		"Help":    {"About light"},
	}
	for _, top := range bar.Items() {
		if got := titles(top.Submenu()); !slices.Equal(got, want[top.Title()]) {
			t.Errorf("%s holds %v, want %v", top.Title(), got, want[top.Title()])
		}
	}
}

func TestAMenuItemOwnsTheShortcutOfItsCommand(t *testing.T) {
	s := show(t)
	keys := chordsOf(runtime.GOOS)
	tools, _ := chordOf(keys.tools, runtime.GOOS)
	for _, c := range []struct {
		under, title string
		want         barmenu.Chord
	}{
		{"File", "New tab", barmenu.Chord{Key: input.KeyT, Mods: barmenu.Primary}},
		{"File", "Close tab", barmenu.Chord{Key: input.KeyW, Mods: barmenu.Primary}},
		{"History", "Back", barmenu.Chord{Key: input.KeyLeftBracket, Mods: barmenu.Primary}},
		{"View", "Zoom in", barmenu.Chord{Key: input.KeyEqual, Mods: barmenu.Primary}},
		{"View", "Developer tools", tools},
	} {
		got, ok := barItem(t, s, c.under, c.title).Shortcut()
		if !ok || got != c.want {
			t.Errorf("%s → %s: shortcut %v (%v), want %v", c.under, c.title, got, ok, c.want)
		}
	}
	if _, ok := barItem(t, s, "History", bookmarked).Shortcut(); ok {
		t.Error("Bookmarks has a shortcut, light gives it none")
	}
}

func TestChoosingAMenuItemDoesWhatItsKeysDo(t *testing.T) {
	s := show(t)
	if !barItem(t, s, "File", "New tab").Activate() {
		t.Fatal("New tab ran nothing")
	}
	s.frame()
	if len(s.browser.Tabs) != 2 || s.browser.Active != 1 {
		t.Fatalf("New tab: %d tabs, tab %d shown", len(s.browser.Tabs), s.browser.Active)
	}
	barItem(t, s, "History", visited).Activate()
	s.frame()
	s.at(historyPage)
	barItem(t, s, "History", "Back").Activate()
	s.frame()
	if got := s.doc.Value(s.address); got == historyPage {
		t.Fatal("Back left the tab on the history")
	}
}

func TestAShortcutReadsAsAChord(t *testing.T) {
	for _, c := range []struct {
		keys, system string
		want         barmenu.Chord
		ok           bool
	}{
		{"Cmd+T", "darwin", barmenu.Chord{Key: input.KeyT, Mods: barmenu.Primary}, true},
		{"Cmd+Shift+J", "darwin", barmenu.Chord{Key: input.KeyJ, Mods: barmenu.Primary | barmenu.Shift}, true},
		{"Cmd+Alt+I F12", "darwin", barmenu.Chord{Key: input.KeyI, Mods: barmenu.Primary | barmenu.Alt}, true},
		{"Ctrl+H", "linux", barmenu.Chord{Key: input.KeyH, Mods: barmenu.Primary}, true},
		{"Ctrl+H", "darwin", barmenu.Chord{Key: input.KeyH, Mods: barmenu.Control}, true},
		{"Cmd+Plus", "darwin", barmenu.Chord{Key: input.KeyEqual, Mods: barmenu.Primary}, true},
		{"Cmd+,", "darwin", barmenu.Chord{Key: input.KeyComma, Mods: barmenu.Primary}, true},
		{"Cmd+[ Alt+ArrowLeft", "darwin", barmenu.Chord{Key: input.KeyLeftBracket, Mods: barmenu.Primary}, true},
		{"", "darwin", barmenu.Chord{}, false},
		{"Cmd+Nothing", "darwin", barmenu.Chord{}, false},
	} {
		got, ok := chordOf(c.keys, c.system)
		if got != c.want || ok != c.ok {
			t.Errorf("%q on %s reads as %v (%v), want %v (%v)", c.keys, c.system, got, ok, c.want, c.ok)
		}
	}
}

func TestFindFollowsTheStandardItemsOfTheEditMenu(t *testing.T) {
	s := show(t)
	var edit *barmenu.Item
	for _, top := range barmenu.Bar(s.win.Menus()) {
		if top.Title() == barmenu.EditTitle {
			edit = top
		}
	}
	if edit == nil {
		t.Fatal("the bar has no Edit menu")
	}
	want := []string{"Undo", "Redo", "-", "Cut", "Copy", "Paste", "Select All"}
	want = append(want, "-", findName, "Find next", "Find previous")
	if got := titles(edit.Submenu()); !slices.Equal(got, want) {
		t.Fatalf("Edit holds %v, want %v", got, want)
	}
}
