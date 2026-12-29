package app

import (
	"runtime"
	"slices"
	"strings"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/tabs"
)

// What reloading, the history, the downloads and the bookmarks are
// called, in the menus, the buttons and the pages.
const (
	reloads    = "Reload"
	visited    = "History"
	saves      = "Downloads"
	bookmarked = "Bookmarks"
)

// What the commands found in several places of light are called: the
// menus, the buttons and the shortcuts.
const (
	newTabName   = "New tab"
	closeTabName = "Close tab"
	backName     = "Back"
	forwardName  = "Forward"
	bookmarkName = "Bookmark this page"
	sourceName   = "View page source"
	toolsName    = "Developer tools"
	openFileName = "Open file…"
	savePageName = "Save page as…"
)

// doing is one thing light does: its name, the shortcuts that do it,
// "" for none, and what it does.
type doing struct {
	name, keys string
	do         func()
	// kept is whether its keys are light's alone, as Chrome's are: the page hears nothing of
	// them. It hears any other first, and may prevent what they do.
	kept bool
}

// commands is what light does by its keys and its menus, each named once
// with its shortcuts: Command on macOS and Control elsewhere with T (a new
// tab), W (close the tab), L (the address), R (reload or stop), D
// (bookmark the page) and [ or ] (back, forward), and as Chrome has them
// on each system, the history, the downloads, the page's source, the
// developer tools (F12 too, on every system), the settings (,) and the
// tab's zoom (+, - and 0). Off macOS, where they move no caret, Alt with
// the left or right arrow goes back and forward too.
func (s *Screen) commands() []doing {
	keys := chordsOf(runtime.GOOS)

	return []doing{
		{name: newTabName, keys: newTabKeys, do: s.newTab, kept: true},
		{name: "New window", keys: newWindowKeys, do: func() { s.newWindow(s.config.StartPage) }, kept: true},
		{name: openFileName, keys: openFileKeys, do: s.openFile},
		{name: closeTabName, keys: "Cmd+W", do: func() { s.closeTab(s.browser.Active) }, kept: true},
		{name: savePageName, keys: savePageKeys, do: s.savePage},
		{name: "Address", keys: "Cmd+L", do: func() { s.doc.Focus(s.address) }},
		{name: reloads, keys: "Cmd+R", do: s.reloadOrStop},
		{name: backName, keys: keys.back, do: func() { s.move((*tabs.Tab).Back) }},
		{name: forwardName, keys: keys.forward, do: func() { s.move((*tabs.Tab).Forward) }},
		{name: bookmarkName, keys: bookmarkKeys, do: s.bookmark},
		{name: bookmarked, keys: "", do: func() { s.Open(bookmarksPage) }},
		{name: findName, keys: findKeys, do: s.openFind},
		{name: "Find next", keys: findNextKeys, do: func() { s.stepFind(1) }},
		{name: "Find previous", keys: findPreviousKeys, do: func() { s.stepFind(-1) }},
		{name: visited, keys: keys.visited, do: func() { s.Open(historyPage) }},
		{name: saves, keys: keys.saves, do: func() { s.Open(downloadsPage) }},
		{name: sourceName, keys: keys.source, do: s.viewSource},
		{name: toolsName, keys: keys.tools, do: s.toggleTools},
		{name: settings, keys: settingsKeys, do: func() { s.Open(configPage) }},
		{name: "Zoom in", keys: zoomInKeys, do: func() { s.zoom(1) }},
		{name: "Zoom out", keys: zoomOutKeys, do: func() { s.zoom(-1) }},
		{name: "Actual size", keys: "Cmd+0", do: func() { s.zoom(0) }},
		{name: "Quit", keys: quitKeys, do: func() { s.quitting = true }, kept: true},
	}
}

// shortcuts is light's shortcuts as a menu never shown, which ui chooses
// from by its items' keys, a text field focused or not. A focused text
// field keeps the keys it edits with: on macOS, Command with Y is its
// redo.
func (s *Screen) shortcuts() *ui.Node {
	menu := html.Div(ui.ID("keys"), ui.Attr("role", "menu"), ui.Attr("aria-label", "Shortcuts"))
	for _, c := range s.commands() {
		if c.keys == "" {
			continue
		}
		item := html.Div(
			ui.Attr("role", "menuitem"),
			ui.Attr("aria-keyshortcuts", c.keys),
			ui.Text(c.name),
			ui.OnClick(func() { s.byKeys(c) }),
		)
		menu.Append(item)
	}

	return menu
}

// byKeys does what a command's keys do: at once for those light keeps, else once the page that has
// the keyboard heard them and prevented nothing (heeded).
func (s *Screen) byKeys(c doing) {
	if c.kept || s.listener() == nil {
		c.do()
		return
	}

	s.wanted = append(s.wanted, c)
}

// heeded does what the keys pressed in the last frame ask of light, unless the page prevented it.
func (s *Screen) heeded() {
	wanted := s.wanted
	s.wanted = nil
	live := s.listener()
	for _, c := range wanted {
		if live == nil || !slices.ContainsFunc(keysNamed(c.keys), live.rt.KeyPrevented) {
			c.do()
		}
	}
}

// keysNamed are the keys of the shortcuts that keys names, without their modifiers.
func keysNamed(keys string) []input.Key {
	var named []input.Key
	for one := range strings.FieldsSeq(keys) {
		if chord, ok := chordOf(one, runtime.GOOS); ok {
			named = append(named, chord.Key)
		}
	}

	return named
}

// listener are the scripts of the document that hears the keys, nil for none.
func (s *Screen) listener() *running {
	if !s.hearing() || s.host == nil || !s.doc.Focused(s.host) {
		return nil
	}
	set := s.session().frames[s.shownWeb()]
	for _, live := range s.scripted(set) {
		if live.keyboard && !live.rt.Closed() {
			return live
		}
	}

	return nil
}

// ownKey reports whether the key pressed is one of a command that light keeps from pages.
func (s *Screen) ownKey(e ui.Event) bool {
	for _, c := range s.commands() {
		if !c.kept {
			continue
		}
		chord, ok := chordOf(c.keys, runtime.GOOS)
		if ok && chord.Key == e.Key && e.Command && !e.Shift && !e.Alt {
			return true
		}
	}

	return false
}

// The shortcuts every system has, as ui reads them: Cmd is Command on
// macOS and Control elsewhere.
const (
	newTabKeys    = "Cmd+T"
	newWindowKeys = "Cmd+N"
	bookmarkKeys  = "Cmd+D"
	settingsKeys  = "Cmd+,"
	zoomInKeys    = "Cmd+Plus"
	zoomOutKeys   = "Cmd+-"
	quitKeys      = "Cmd+Q"
	openFileKeys  = "Cmd+O"
	savePageKeys  = "Cmd+S"
)

// macOS is the system whose shortcuts are Command's, as runtime.GOOS
// names it.
const macOS = "darwin"

// chords are the shortcuts that differ from a system to another.
type chords struct {
	back, forward, visited, saves, source, tools string
}

// chordsOf is the shortcuts of system, as runtime.GOOS names it.
func chordsOf(system string) chords {
	if system == macOS {
		return chords{back: "Cmd+[", forward: "Cmd+]", visited: "Cmd+Y", saves: "Cmd+Shift+J", source: "Cmd+Alt+U",
			tools: "Cmd+Alt+I F12"}
	}
	return chords{back: "Cmd+[ Alt+ArrowLeft", forward: "Cmd+] Alt+ArrowRight", visited: "Ctrl+H", saves: "Ctrl+J",
		source: "Ctrl+U", tools: "Ctrl+Shift+I F12"}
}

// keysShown is the first of the shortcuts keys names as a menu shows it
// on system, in words, the faces light draws with having no sign for
// Command, Shift or Option: Cmd and Option on macOS, Ctrl and Alt
// elsewhere.
func keysShown(keys, system string) string {
	first, _, _ := strings.Cut(keys, " ")
	parts := strings.Split(first, "+")
	for i, part := range parts {
		switch {
		case part == "Cmd" && system != macOS:
			parts[i] = "Ctrl"
		case part == "Alt" && system == macOS:
			parts[i] = "Option"
		case part == "Plus":
			parts[i] = "+"
		}
	}
	return strings.Join(parts, "+")
}

// viewSource shows the source of the shown tab's page in a new tab,
// which takes the page as it was fetched.
func (s *Screen) viewSource() {
	address := shownBy(s.browser.Tab().Current())
	page := s.session().pages[address]
	s.browser.Open(tabs.SourceOf(address))
	if page != nil {
		s.session().pages[address] = page
	}
	s.show()
}

func (s *Screen) toggleTools() {
	tools := &s.session().tools
	tools.Open = !tools.Open
	s.show()
}
