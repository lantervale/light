package app

import (
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/script"
	"github.com/lantervale/light/pkg/tabs"
)

// Where light's issues and its licence are.
const (
	issues  = project + "/issues"
	licence = project + "/blob/main/LICENSE"
)

// emberModule is the module the version of ember is read from.
const emberModule = "github.com/lantervale/ember"

// fact is a row of the About page: what it is about, and what it says.
type fact struct{ name, says string }

// aboutPage says which light this is, where its files and its code are, then how it is used and what it
// changes in a page.
func aboutPage(s *Screen) []*ui.Node {
	return []*ui.Node{
		s.aboutHead(),
		s.buildCard(),
		html.P(
			ui.ID("about-links"),
			s.link("Code", project),
			s.link("Report a problem", issues),
			s.link("MIT licence", licence),
		),
		html.H2(ui.Text("Using it")),
		s.uses(),
		html.H2(ui.Text("Where its files are")),
		s.kept(),
		html.H2(ui.Text("Its own pages")),
		s.ownPages(),
		html.H2(ui.Text("What it changes in a page")),
		html.P(ui.Text("A site is written for a browser, so light adapts its page before ui has it.")),
		adapted(),
	}
}

// aboutHead is the logo with light's name, its version and what it is.
func (s *Screen) aboutHead() *ui.Node {
	picture := html.Img(
		ui.ID("about-logo"),
		ui.Attr("src", s.logo()),
		ui.Attr("alt", "light's logo"),
	)
	s.fields = append(s.fields, func() { picture.SetAttr("src", s.logo()) })

	words := html.Div(
		html.H1(ui.Text("light")),
		html.P(ui.ID("about-version"), ui.Text(s.version())),
		html.P(ui.Text("A small web browser made as a demo of ember, in Go.")),
	)

	return html.Div(ui.ID("about-head"), picture, words)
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

// builtOf is what this light is made of and runs on.
func (p *Profile) builtOf() []fact {
	facts := []fact{{"light", p.version()}}
	if p.stamped() && p.opts.Commit != "" {
		facts = append(facts, fact{"Commit", p.opts.Commit})
	}

	return append(facts,
		fact{"ember", p.ember()},
		fact{"JavaScript", engineName()},
		fact{"System", systemName(runtime.GOOS) + ", " + runtime.GOARCH},
	)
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

// emberOf is the ember among the modules of a build: its commit where its version names one. One built from
// a folder has neither.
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

	return "The one of the folder it was built in"
}

func engineName() string {
	if !script.Available() {
		return "None: the scripts of pages do not run"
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

// buildCard shows what this light is made of, with a button that copies it.
func (s *Screen) buildCard() *ui.Node {
	facts := s.builtOf()
	copied := html.Button(ui.ID("about-copy"), ui.Text("Copy"))
	ui.On(copied, ui.EventClick, func() {
		s.win.SetClipboard(linesOf(facts))
		copied.SetText("Copied")
	})

	head := html.Div(
		ui.ID("about-build-head"),
		html.H2(ui.Text("This build")),
		copied,
	)

	return html.Div(ui.ID("about-build"), head, factList("about-facts", facts))
}

// linesOf are facts as text, one a line.
func linesOf(facts []fact) string {
	lines := make([]string, 0, len(facts))
	for _, each := range facts {
		lines = append(lines, each.name+": "+each.says)
	}

	return strings.Join(lines, "\n")
}

func factList(id string, facts []fact) *ui.Node {
	list := html.Div(ui.ID(id), ui.Class("facts"))
	for _, each := range facts {
		list.Append(factRow(html.Strong(ui.Text(each.name)), ui.Text(each.says)))
	}

	return list
}

// factRow is a row of a list of facts: its name, then what it says.
func factRow(name *ui.Node, says ...ui.Arg) *ui.Node {
	return html.Div(name, html.Div(says...))
}

// uses says in a few rows how light is used.
func (s *Screen) uses() *ui.Node {
	named := func(name string) *ui.Node { return html.Strong(ui.Text(name)) }

	return html.Div(
		ui.ID("uses"),
		ui.Class("facts"),
		factRow(
			named("Addresses"),
			ui.Text("A page of the web is fetched with its stylesheets and pictures. A picture or a text is shown, and "+
				"another file is saved. Try "),
			s.link("https://example.com", "https://example.com"),
			ui.Text("."),
		),
		factRow(
			named("Tabs"),
			ui.Text("They are the window's title bar: drag its empty part to move the window, and double-click it to zoom. "+
				"The address of the link under the pointer shows at the bottom left."),
		),
		factRow(
			named("Right click"),
			ui.Text("A menu for what is under the pointer, with the page's source, the "),
			s.link("history", historyPage),
			ui.Text(" and the developer tools, whose Network tab lists every request of the tab."),
		),
		factRow(
			named("Styles and scripts"),
			ui.Text("The CSS is the subset that ember's ui knows. Scripts run in a build with an engine, as far as "),
			s.link(scriptsPage, scriptsPage),
			ui.Text(" shows."),
		),
	)
}

// kept lists the files light keeps between runs, and the folder they are in.
func (s *Screen) kept() *ui.Node {
	if s.opts.Dir == "" {
		return html.P(ui.ID("kept"), ui.Text("Nothing is kept: this run was given no folder."))
	}

	facts := []fact{{"Folder", s.opts.Dir}}
	for _, file := range []struct {
		what  string
		store *store
	}{{visited, s.history}, {bookmarked, s.markFile}, {saves + " list", s.saved}, {settings, s.settings}} {
		facts = append(facts, fact{file.what, filepath.Base(file.store.path(s.opts.Dir))})
	}

	return factList("kept", facts)
}

// ownPages lists light's own pages, each a link.
func (s *Screen) ownPages() *ui.Node {
	list := html.Div(ui.ID("own-pages"), ui.Class("facts"))
	for _, page := range s.lists() {
		address := tabs.Page(page.name)
		list.Append(factRow(s.link(address, address), ui.Text(page.summary)))
	}

	return list
}

// adapted lists the adaptations of a site's page.
func adapted() *ui.Node {
	facts := make([]fact, 0, len(web.Adaptations()))
	for _, each := range web.Adaptations() {
		facts = append(facts, fact{each.Name, each.What})
	}

	return factList("adaptations", facts)
}
