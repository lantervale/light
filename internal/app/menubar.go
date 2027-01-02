package app

import (
	"runtime"
	"strings"

	"github.com/lantervale/ember/input"
	barmenu "github.com/lantervale/ember/platform/menu"
)

// separated stands for a separator among a menu's commands.
const separated = "-"

// barMenus are the menus light puts in the system's top bar and the
// commands each lists by name. ember's own Edit items come first in the
// Edit menu, pressing their keys into the focused text field, then
// light's; Quit is the program's menu's.
//
//nolint:gochecknoglobals // a constant table
var barMenus = []struct {
	title string
	names []string
}{
	{"File", []string{
		newTabName,
		"New window",
		openFileName,
		separated,
		"Address",
		separated,
		savePageName,
		separated,
		closeTabName,
		separated,
		settings,
	}},
	{barmenu.EditTitle, []string{
		findName,
		"Find next",
		"Find previous",
	}},
	{"View", []string{
		reloads,
		separated,
		"Zoom in",
		"Zoom out",
		"Actual size",
		separated,
		sourceName,
		toolsName,
	}},
	{"History", []string{
		backName,
		forwardName,
		separated,
		visited,
		saves,
		separated,
		bookmarkName,
		bookmarked,
	}},
}

// menus is light's menus for the top bar, made of its commands: an item
// runs what its command's keys run, and owns the first of them.
func (s *Screen) menus() *barmenu.Menu {
	byName := map[string]doing{}
	for _, c := range s.commands() {
		byName[c.name] = c
	}

	bar := barmenu.New("light")
	for _, m := range barMenus {
		items := make([]*barmenu.Item, 0, len(m.names))
		for _, name := range m.names {
			items = append(items, itemOf(name, byName[name]))
		}
		bar.Append(barmenu.Submenu(m.title, items...))
	}
	bar.Append(barmenu.Submenu("Help", s.aboutItem()))

	return bar
}

// aboutItem opens the About window. On macOS it is the first of the
// program's own menu, and the menu it comes in does not show.
func (p *Profile) aboutItem() *barmenu.Item {
	return barmenu.NewItem(
		"About light",
		barmenu.WithRole(barmenu.About),
		barmenu.Action(p.openAbout),
	)
}

// itemOf is the menu item of the command named name, a separator for
// separated.
func itemOf(name string, c doing) *barmenu.Item {
	if name == separated {
		return barmenu.Separator()
	}

	opts := []barmenu.Option{barmenu.Action(c.do)}
	if chord, ok := chordOf(c.keys, runtime.GOOS); ok {
		shortcut := barmenu.Shortcut(chord.Key, chord.Mods)
		opts = append(opts, shortcut)
	}

	return barmenu.NewItem(name, opts...)
}

// keyNames are the keys a shortcut names, as ui reads aria-keyshortcuts.
//
//nolint:gochecknoglobals // a read-only table, built once
var keyNames = func() map[string]input.Key {
	names := map[string]input.Key{
		"Plus":       input.KeyEqual,
		"ArrowLeft":  input.KeyLeft,
		"ArrowRight": input.KeyRight,
	}
	for k := input.KeySpace; k <= input.KeyF25; k++ {
		name := k.String()
		if strings.HasPrefix(name, "Key(") {
			continue
		}
		names[name] = k
	}

	return names
}()

// chordOf is the first of the shortcuts keys names as a menu's chord on
// system, as runtime.GOOS names it: Cmd is the system's own modifier,
// and so is Ctrl off macOS, where Cmd is Control. False for no shortcut
// or one naming a key it doesn't know.
func chordOf(keys, system string) (barmenu.Chord, bool) {
	first, _, _ := strings.Cut(keys, " ")
	if first == "" {
		return barmenu.Chord{}, false
	}

	var chord barmenu.Chord
	known := false
	for _, part := range strings.Split(first, "+") {
		switch part {
		case "Cmd":
			chord.Mods |= barmenu.Primary
		case "Ctrl":
			chord.Mods |= controlOn(system)
		case "Shift":
			chord.Mods |= barmenu.Shift
		case "Alt":
			chord.Mods |= barmenu.Alt
		default:
			chord.Key, known = keyNames[part]
		}
	}
	if !known {
		return barmenu.Chord{}, false
	}

	return chord, true
}

// controlOn is the modifier the Control key is on system: Control itself
// on macOS, the system's own elsewhere.
func controlOn(system string) barmenu.Mods {
	if system == macOS {
		return barmenu.Control
	}
	return barmenu.Primary
}
