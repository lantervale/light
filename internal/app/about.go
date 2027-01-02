package app

import (
	_ "embed"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
	barmenu "github.com/lantervale/ember/platform/menu"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/world"

	"github.com/lantervale/light/internal/look"
	"github.com/lantervale/light/pkg/script"
)

//go:embed about.css
var aboutSheet string

// The About window's size, in points.
const (
	aboutWidth  = 340
	aboutHeight = 418
)

// The About window's ground, which shows before its Document does.
const (
	aboutGround     = "#ffffff"
	aboutDarkGround = "#1c1b22"
)

// Where light's issues and its licence are.
const (
	issues  = project + "/issues"
	licence = project + "/blob/main/LICENSE"
)

// ownName is light's name, as the About window and its menus say it.
const ownName = "light"

// emberModule is the module the version of ember is read from.
const emberModule = "github.com/lantervale/ember"

// commitShown is how much of its commit the About window shows; Copy
// gives the whole.
const commitShown = 8

// What the button that copies the build reads, and how long it says it
// did.
const (
	copyName   = "Copy"
	copiedName = "Copied"
	copiedFor  = 2 * time.Second
)

// fact is a line on the build: what it is about, and what it says.
type fact struct{ name, says string }

// about is the About window: which light this is, to read and to copy
// into a report. There is one at most.
type about struct {
	p       *Profile
	win     *platform.Window
	doc     *ui.Document
	picture *ui.Node
	copyIt  *ui.Node
	dark    bool
	// entered is whether Tab was pressed in the last frame with the focus
	// nowhere.
	entered bool
	// copiedUntil is when the button reads Copy again, zero while it does.
	copiedUntil time.Time
}

// openAbout asks for the About window, which the next frame opens, or
// brings forward when it is open.
func (p *Profile) openAbout() {
	p.aboutAsked = true
	p.wake()
}

// showAbout opens the About window asked for, and runs a frame of the
// one that is open.
func (p *Profile) showAbout(w *world.World) {
	if p.aboutAsked && p.about != nil {
		p.about.win.Raise()
	}
	if p.aboutAsked && p.about == nil && len(p.screens) > 0 {
		p.about = p.newAbout(p.front().win)
		w.AddEntity(p.about.win)
	}
	p.aboutAsked = false

	if p.about != nil {
		p.about.tick()
	}
}

// aboutWindow is the About window's window, in the middle of from.
func aboutWindow(from *platform.Window) *platform.Window {
	size, at := from.Size(), from.CurrentPosition()
	left := at.X + (size.X-aboutWidth)/2
	top := at.Y + (size.Y-aboutHeight)/2

	return platform.NewWindow(
		platform.Title("About light"),
		platform.Size(aboutWidth, aboutHeight),
		platform.Position(int(left), int(top)),
		platform.FixedSize(),
		platform.OwnTitleBar(),
		platform.Closing(platform.CloseOnly),
		platform.FramesOnDemand(),
	)
}

func (p *Profile) newAbout(from *platform.Window) *about {
	a := &about{p: p, win: aboutWindow(from)}
	a.doc = ui.NewDocument(
		look.Default(),
		css.CSS(aboutSheet),
		ui.Images(icons()),
	)
	a.build()
	a.shade(p.dark())
	a.win.SetMenus(a.menus())
	a.win.Add(a.doc)

	return a
}

func (a *about) build() {
	a.picture = html.Img(
		ui.ID("about-logo"),
		ui.Attr("alt", "light's logo"),
	)
	a.copyIt = html.Button(
		ui.ID("about-copy"),
		ui.Text(copyName),
		ui.OnClick(a.copyBuild),
	)
	links := html.Div(
		ui.ID("about-links"),
		a.link("Code", project),
		a.link("Report a problem", issues),
		a.link("MIT licence", licence),
	)

	a.doc.Body().Append(
		html.Div(ui.ID("about-bar")),
		html.Main(
			ui.ID("about"),
			a.picture,
			html.H1(ui.Text(ownName)),
			html.Div(ui.ID("about-version"), ui.Text(a.p.version())),
			factsShown(a.p.buildShown()),
			a.copyIt,
			links,
		),
	)
}

func factsShown(facts []fact) *ui.Node {
	list := html.Div(ui.ID("about-facts"))
	for _, each := range facts {
		list.Append(
			html.Div(ui.Class("name"), ui.Text(each.name)),
			html.Div(ui.Class("says"), ui.Text(each.says)),
		)
	}

	return list
}

// link opens address in a tab of the browser's window in front.
func (a *about) link(text, address string) *ui.Node {
	return html.A(
		ui.Attr("href", address),
		ui.Text(text),
		ui.OnClick(func() { a.p.openInFront(address) }),
	)
}

// openInFront opens address in a tab of its own, in the browser's window
// in front, which it raises.
func (p *Profile) openInFront(address string) {
	if len(p.screens) == 0 {
		return
	}

	s := p.front()
	s.openBeside(address, ahead)
	s.win.Raise()
}

// menus are the top bar's while the About window is in front: closing a
// tab is no command of its.
func (a *about) menus() *barmenu.Menu {
	closing := barmenu.NewItem(
		"Close window",
		barmenu.Shortcut(input.KeyW, barmenu.Primary),
		barmenu.Action(a.win.RequestClose),
	)

	bar := barmenu.New(ownName)
	bar.Append(
		barmenu.Submenu("File", closing),
		barmenu.Submenu("Help", a.p.aboutItem()),
	)

	return bar
}

// tick runs a frame of the window.
func (a *about) tick() {
	if dark := a.p.dark(); dark != a.dark {
		a.shade(dark)
	}
	a.readKeys()
	a.copyAgain()
}

// readKeys closes the window at Escape, and gives the button the focus
// at the first Tab, a frame later: ui walks on from an element that has
// it, in the frame of the key too, and none does as the window opens.
func (a *about) readKeys() {
	in := a.win.Input()
	if in.Pressed(input.KeyEscape) {
		a.win.RequestClose()
	}
	if a.entered {
		a.doc.Focus(a.copyIt)
	}
	a.entered = in.Pressed(input.KeyTab) && a.doc.FocusedElement() == nil
	if a.entered {
		a.win.RequestFrame()
	}
}

// copyAgain has the button read Copy once it said long enough that it
// did. It counts by the wall's clock: the World's hardly moves while the
// window sleeps.
func (a *about) copyAgain() {
	if a.copiedUntil.IsZero() {
		return
	}
	if a.p.opts.Now().Before(a.copiedUntil) {
		a.win.RequestFrameAt(a.copiedUntil)
		return
	}

	a.copiedUntil = time.Time{}
	a.copyIt.SetText(copyName)
}

func (a *about) shade(dark bool) {
	a.dark = dark
	picture, ground := logo, aboutGround
	if dark {
		picture, ground = darkLogo, aboutDarkGround
	}

	a.picture.SetAttr("src", picture)
	toggle(a.doc.Body(), "dark", dark)
	a.win.SetBackground(color.Hex(ground))
}

func (a *about) copyBuild() {
	a.win.SetClipboard(linesOf(a.p.buildCopied()))
	a.copyIt.SetText(copiedName)
	a.copiedUntil = a.p.opts.Now().Add(copiedFor)
}

// stamped reports whether the build was given a version.
func (p *Profile) stamped() bool { return p.opts.Version != "" && p.opts.Version != "dev" }

// version is light's version with the date of its code, or that it has none.
func (p *Profile) version() string {
	if !p.stamped() {
		return "Built by hand, without a version"
	}

	version := "Version " + p.opts.Version
	if day := dayOf(p.opts.Date); day != "" {
		version += ", " + day
	}

	return version
}

// dayOf is the day of a date stamped on a build, "" for a build with none.
func dayOf(date string) string {
	at, err := time.Parse(time.RFC3339, date)
	if err != nil {
		return ""
	}

	return at.Format("2 January 2006")
}

// buildShown is what the About window lists of the build.
func (p *Profile) buildShown() []fact {
	commit := p.opts.Commit

	return p.buildWith(commit[:min(len(commit), commitShown)])
}

// buildCopied is what Copy gives: light's version, then the list with
// the whole commit.
func (p *Profile) buildCopied() []fact {
	first := fact{ownName, p.version()}

	return append([]fact{first}, p.buildWith(p.opts.Commit)...)
}

// buildWith is what this light is made of and runs on, with commit where
// the build was given a version.
func (p *Profile) buildWith(commit string) []fact {
	facts := []fact{
		{"ember", p.ember()},
		{"JavaScript", engineName()},
		{"System", systemName(runtime.GOOS) + ", " + runtime.GOARCH},
	}
	if p.stamped() && commit != "" {
		facts = append(facts, fact{"Commit", commit})
	}

	return facts
}

// ember is the commit or the version of the ember in this build.
func (p *Profile) ember() string {
	if p.opts.Ember != "" {
		return p.opts.Ember
	}

	info, known := debug.ReadBuildInfo()
	if !known {
		return emberOf(nil)
	}

	return emberOf(info.Deps)
}

// emberOf is the ember among the modules of a build: its commit where its
// version names one. One built from a folder has neither.
func emberOf(modules []*debug.Module) string {
	for _, module := range modules {
		if module.Path != emberModule || module.Replace != nil || !strings.HasPrefix(module.Version, "v") {
			continue
		}
		if parts := strings.Split(module.Version, "-"); len(parts) > 2 {
			return parts[len(parts)-1]
		}

		return module.Version
	}

	return "Built from its folder"
}

func engineName() string {
	if !script.Available() {
		return "None, scripts do not run"
	}

	return script.Engine()
}

func systemName(system string) string {
	switch system {
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	}

	return system
}

// linesOf are facts as text, one a line.
func linesOf(facts []fact) string {
	lines := make([]string, 0, len(facts))
	for _, each := range facts {
		lines = append(lines, each.name+": "+each.says)
	}

	return strings.Join(lines, "\n")
}
