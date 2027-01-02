package app //nolint:testpackage // the About window is opened as its menu item does, and read by its elements

import (
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	barmenu "github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/align"

	"github.com/lantervale/light/pkg/config"
	"github.com/lantervale/light/pkg/script"
)

// released are the options of a build a release stamped.
func released(t *testing.T) Options {
	t.Helper()

	return Options{
		Downloads: t.TempDir(),
		Version:   "0.2.20",
		Commit:    "6ffdf25e636e8872de27e9aabc50a321a3aedfbc",
		Date:      "2026-12-30T05:12:00Z",
		Ember:     "2de3944f2186",
	}
}

// aboutShown opens the About window of a light and lets it show.
func aboutShown(t *testing.T, opts Options) (*shown, *about) {
	t.Helper()
	s := showWith(t, opts)
	barItem(t, s, "Help", "About light").Activate()
	s.frame()
	s.frame()
	require.NotNil(t, s.about)

	return s, s.about
}

func (a *about) node(t *testing.T, id string) *ui.Node {
	t.Helper()
	n := a.doc.ByID(id)
	require.NotNil(t, n, id)

	return n
}

// says is what the About window lists under name, "" for nothing.
func (a *about) says(t *testing.T, name string) string {
	t.Helper()
	cells := a.node(t, "about-facts").Children()
	for i := 0; i+1 < len(cells); i += 2 {
		if cells[i].Text() == name {
			return cells[i+1].Text()
		}
	}

	return ""
}

func (a *about) click(t *testing.T, s *shown, n *ui.Node) {
	t.Helper()
	r, laid := a.doc.BoxOf(n)
	require.True(t, laid)
	in := a.win.Input()
	in.SetMouse(r.Center())
	s.frame()
	in.SetMouseButton(input.MouseLeft, true)
	s.frame()
	in.SetMouseButton(input.MouseLeft, false)
	s.frame()
	s.frame()
}

func (a *about) press(s *shown, k input.Key) {
	in := a.win.Input()
	in.SetKey(k, true)
	s.frame()
	in.SetKey(k, false)
	s.frame()
	s.frame()
}

func TestTheAboutWindowSaysWhichLightThisIs(t *testing.T) {
	_, a := aboutShown(t, released(t))

	assert.Equal(t, "Version 0.2.20, 30 December 2026", a.node(t, "about-version").Text())
	assert.Equal(t, "2de3944f2186", a.says(t, "ember"))
	assert.Equal(t, engineName(), a.says(t, "JavaScript"))
	assert.NotEmpty(t, a.says(t, "System"))
	assert.Equal(t, "6ffdf25e", a.says(t, "Commit"))
	assert.Empty(t, align.Check(a.doc))
	assert.Empty(t, a.doc.Warnings())
}

func TestTheAboutWindowSaysABuildWithoutAVersionHasNone(t *testing.T) {
	_, a := aboutShown(t, Options{Downloads: t.TempDir(), Version: "dev", Commit: "none", Date: "unknown"})

	assert.Equal(t, "Built by hand, without a version", a.node(t, "about-version").Text())
	assert.Empty(t, a.says(t, "Commit"))
	assert.Empty(t, align.Check(a.doc))
}

func TestABuildWithoutScriptsSaysItHasNoEngine(t *testing.T) {
	if script.Available() {
		t.Skip("this build has an engine")
	}
	_, a := aboutShown(t, released(t))

	assert.Equal(t, "None, scripts do not run", a.says(t, "JavaScript"))
	assert.Empty(t, align.Check(a.doc))
}

func TestTheAboutWindowIsSmallFixedAndInTheMiddleOfTheWindowInFront(t *testing.T) {
	s := showWith(t, released(t))
	s.win.SetPosition(geom.V2(100, 80))
	s.win.SetSize(geom.V2(1000, 600))
	s.openAbout()
	s.frame()
	win := s.about.win

	assert.Equal(t, geom.V2(aboutWidth, aboutHeight), win.Size())
	assert.Equal(t, geom.V2(430, 171), win.Position())
	assert.False(t, win.Resizable())
	assert.Equal(t, platform.CloseOnly, win.Closing())
	assert.True(t, win.FramesOnDemand())
}

func TestTheMenusAboutItemTakesTheSystemsPlace(t *testing.T) {
	s, a := aboutShown(t, released(t))

	assert.Equal(t, barmenu.About, barItem(t, s, "Help", "About light").Role())
	assert.Equal(t, barmenu.About, a.win.Menus().Items()[1].Submenu().Items()[0].Role(),
		"chosen over the About window too")
}

func TestThereIsOneAboutWindowAtATime(t *testing.T) {
	s, a := aboutShown(t, released(t))
	a.win.Minimize()

	s.openAbout()
	s.frame()

	assert.Same(t, a, s.about)
	assert.False(t, a.win.Minimized(), "asked for again, it comes forward")
}

func TestEscapeClosesTheAboutWindowAloneAndItOpensAgain(t *testing.T) {
	s, a := aboutShown(t, released(t))

	a.press(s, input.KeyEscape)
	require.Nil(t, s.about)
	assert.Len(t, s.screens, 1)
	assert.False(t, s.quitting)

	s.openAbout()
	s.frame()
	assert.NotNil(t, s.about)
}

func TestItsMenusCloseTheAboutWindowAndNoTab(t *testing.T) {
	s, a := aboutShown(t, released(t))
	files := a.win.Menus().Items()[0].Submenu().Items()
	require.Len(t, files, 1)

	files[0].Activate()
	s.frame()
	s.frame()

	assert.Nil(t, s.about)
	assert.Len(t, s.browser.Tabs, 1)
}

func TestLightEndsWithItsLastWindowWhileTheAboutWindowIsOpen(t *testing.T) {
	s, _ := aboutShown(t, released(t))

	s.win.RequestClose()
	s.frame()
	s.frame()

	assert.True(t, s.quitting)
}

func TestCopyGivesTheWholeBuild(t *testing.T) {
	s, a := aboutShown(t, released(t))
	button := a.node(t, "about-copy")
	before, _ := a.doc.BoxOf(button)

	a.click(t, s, button)

	want := strings.Join([]string{
		"light: Version 0.2.20, 30 December 2026",
		"ember: 2de3944f2186",
		"JavaScript: " + engineName(),
		"System: " + a.says(t, "System"),
		"Commit: 6ffdf25e636e8872de27e9aabc50a321a3aedfbc",
	}, "\n")
	assert.Equal(t, want, a.win.Clipboard())
	assert.Equal(t, "Copied", button.Text())
	after, _ := a.doc.BoxOf(button)
	assert.Equal(t, before, after, "the button keeps its size")
}

func TestTheButtonSaysItCopiedForTwoSecondsInAWindowThatSleeps(t *testing.T) {
	now := time.Date(2027, time.January, 2, 12, 0, 0, 0, time.UTC)
	opts := released(t)
	opts.Now = func() time.Time { return now }
	s, a := aboutShown(t, opts)
	button := a.node(t, "about-copy")
	a.click(t, s, button)

	now = now.Add(1900 * time.Millisecond)
	s.world.Frame(1.9)
	assert.Equal(t, "Copied", button.Text())

	now = now.Add(100 * time.Millisecond)
	s.world.Frame(0.1)
	assert.Equal(t, "Copy", button.Text())
}

func TestTheAboutWindowsLinksOpenInATabOfTheBrowser(t *testing.T) {
	for _, each := range []struct{ name, address string }{
		{"Code", "https://github.com/lantervale/light"},
		{"Report a problem", "https://github.com/lantervale/light/issues"},
		{"MIT licence", "https://github.com/lantervale/light/blob/main/LICENSE"},
	} {
		t.Run(each.name, func(t *testing.T) {
			s, a := aboutShown(t, released(t))
			for _, link := range a.node(t, "about-links").Children() {
				if link.Text() == each.name {
					a.click(t, s, link)
				}
			}

			require.Len(t, s.browser.Tabs, 2)
			assert.Equal(t, each.address, s.browser.Tab().Current())
		})
	}
}

func TestTheKeyboardWalksTheAboutWindow(t *testing.T) {
	s, a := aboutShown(t, released(t))

	a.press(s, input.KeyTab)
	assert.True(t, a.doc.Focused(a.node(t, "about-copy")))
	a.press(s, input.KeyEnter)
	assert.NotEmpty(t, a.win.Clipboard())

	a.press(s, input.KeyTab)
	a.press(s, input.KeyEnter)
	assert.Equal(t, project, s.browser.Tab().Current())
}

func TestTheAboutWindowFollowsLightsAppearance(t *testing.T) {
	s, a := aboutShown(t, released(t))
	light := a.win.Background()
	assert.Equal(t, logo, src(a.node(t, "about-logo")))

	s.configure(func(c *config.Config) { c.Appearance = config.AppearanceDark })
	s.frame()

	assert.Equal(t, darkLogo, src(a.node(t, "about-logo")))
	assert.True(t, a.doc.Body().HasClass("dark"))
	assert.NotEqual(t, light, a.win.Background())
}

func TestTheEmberOfABuildIsReadOffItsModules(t *testing.T) {
	module := func(version string, replaced *debug.Module) []*debug.Module {
		return []*debug.Module{{Path: emberModule, Version: version, Replace: replaced}}
	}
	folder := "Built from its folder"

	assert.Equal(t, "768ab0c325f0", emberOf(module("v0.2.11-0.20270102095525-768ab0c325f0", nil)))
	assert.Equal(t, "v0.2.10", emberOf(module("v0.2.10", nil)))
	assert.Equal(t, folder, emberOf(module("v0.2.10", &debug.Module{Path: "../ember"})))
	assert.Equal(t, folder, emberOf(module("(devel)", nil)))
	assert.Equal(t, folder, emberOf(nil))
}
