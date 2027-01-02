package app

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/config"
	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/identity"
	"github.com/lantervale/light/pkg/script"
	"github.com/lantervale/light/pkg/search"
	"github.com/lantervale/light/pkg/tabs"
)

const (
	// configPage is where the settings are shown and changed.
	configPage = own + configName
	// configFile is the settings' file in the folder light is given.
	configFile = "config.json"
	// settings is what the settings are called.
	settings = "Settings"
	// zoomStep is how far a tab's zoom keys move it, in percent.
	zoomStep = 10
)

// keepMeasuredText hands ember how much text each page loaded from now
// on keeps measured; a test sees what light hands it, as ember says
// nothing of it back.
//
//nolint:gochecknoglobals // the seam between light's setting and ember's
var keepMeasuredText = ui.KeepMeasuredText

// current is the loader of the settings as they stand; a load keeps the
// one it began with.
func (s *Screen) current() *web.Loader { return s.loader.Load() }

// opener is a function as the downloads' fetch.
type opener func(ctx context.Context, address, accept string) (*fetch.Stream, error)

func (o opener) Open(ctx context.Context, address, accept string) (*fetch.Stream, error) {
	return o(ctx, address, accept)
}

// configure changes the settings: what is out of bounds falls back to
// its default, and what changed is applied at once, in every window,
// and written.
func (p *Profile) configure(change func(c *config.Config)) {
	c := p.config
	change(&c)
	if c = c.Valid(); c != p.config {
		p.config = c
		p.settings.touch()
		p.settle()
	}
	p.reshow()
}

// settle has the settings, and what of the system they follow, hold
// from now on, in every window.
func (p *Profile) settle() {
	p.hold()
	for _, s := range p.screens {
		s.apply()
		s.shade()
	}
}

// reshow shows again what the shown pages show of the settings.
func (p *Profile) reshow() {
	for _, s := range p.screens {
		for _, refresh := range s.fields {
			refresh()
		}
	}
}

// viewport is the size of the view pages show in as the last frame saw
// it, in the pixels of a page at the zoom they are built at: read by
// the loader off the frame. It is nothing before the view shows.
func (s *Screen) viewport() (float32, float32) {
	size := s.viewed.Load()
	return float32(size >> 32), float32(size & 0xffffffff)
}

// measure keeps the size viewport answers.
func (s *Screen) measure() {
	if s.host == nil {
		return
	}
	box, _ := s.doc.BoxOf(s.host)
	zoom := max(float32(s.config.Zoom)/100, 0.01)
	s.viewed.Store(uint64(max(box.W/zoom, 0))<<32 | uint64(uint32(max(box.H/zoom, 0))))
}

// apply has the settings hold in the screen's window: the pages loaded
// from now on, those already loaded where they can, the page a new tab
// starts on, the requests' cap, and what the wheel scrolls, which the
// screen's Document says for the pages it shows too.
func (s *Screen) apply() {
	c := s.config
	s.loader.Store(&web.Loader{
		Client:     s.client.Load(),
		NoPictures: !c.Pictures, NoRefresh: !c.MetaRefresh, Zoom: float32(c.Zoom) / 100, Scripts: s.scripting(),
		Exact: s.opts.ExactText, Fonts: s.fonts, Elements: c.PageElements,
		Text: c.PageText << 20,
	})
	s.browser.Start = c.StartPage
	css.KeepParsedSheets(c.SheetCache << 20)
	keepMeasuredText(c.MeasuredText << 20)
	ui.KeepShadows(c.KeptShadows)
	if s.doc != nil {
		s.drawAsSet()
	}
	for _, session := range s.sessions {
		session.log.SetLimit(c.Requests)
		s.zoomPages(session)
	}
	s.boundLeft()
}

// drawAsSet has the screen's Document, and the pages it shows, scroll,
// draw and play their pictures as the settings say.
func (s *Screen) drawAsSet() {
	s.doc.SetWheelScroll(s.config.ScrollFactor())
	s.doc.SetInstantScrolls(s.config.InstantScrolls)
	s.doc.SetRenderScale(float32(s.config.RenderScale) / 100)
	s.doc.SetAnimatedPictures(picturePlay(s.config))
}

func picturePlay(c config.Config) ui.PicturePlay {
	switch c.AnimatedPictures {
	case config.PlayOnce:
		return ui.PlayOnce
	case config.PlayNever:
		return ui.PlayNever
	default:
		return ui.PlayNormally
	}
}

// shade draws the shown page dark when the settings say so, or the
// system they follow. A page of the web is left as its site made it.
func (s *Screen) shade() {
	_, _, lights := tabs.Own(s.browser.Tab().Current())
	dark := s.dark()
	toggle(s.view, "dark", dark && (s.host == nil || lights))
	if page := s.session().pages[scriptsPage]; page != nil && page.Doc != nil {
		toggle(page.Doc.Body(), "dark", dark)
	}
	s.tools.SetDark(dark)
}

// logo is the logo the start page shows, by the appearance.
func (s *Screen) logo() string {
	if s.dark() && s.noted {
		return notebookLogo
	}
	if s.dark() {
		return darkLogo
	}
	return logo
}

// downloadsDir is the folder downloads are saved to: the one the run was
// given, else the settings', else the system's.
func (p *Profile) downloadsDir() string {
	switch {
	case p.opts.Downloads != "":
		return p.opts.Downloads
	case p.config.Downloads != "":
		return p.config.Downloads
	}
	return p.opts.DefaultDownloads
}

// timeout is how long a page and its sheets may take.
func (s *Screen) timeout() time.Duration { return time.Duration(s.config.Timeout) * time.Second }

// zoomOf is the zoom of a tab's pages, in percent: its own once its keys
// set one, else the settings'.
func (s *Screen) zoomOf(session *session) int {
	if session.zoom != 0 {
		return session.zoom
	}
	return s.config.Zoom
}

// zoomPages shows the pages a tab holds at its zoom.
func (s *Screen) zoomPages(session *session) {
	for _, page := range session.pages {
		if page.Doc != nil {
			page.Doc.SetZoom(float32(s.zoomOf(session)) / 100)
		}
	}
}

// zoom moves the shown tab's own zoom by steps of zoomStep, within the
// settings' bounds; no step is back to the settings' zoom.
func (s *Screen) zoom(steps int) {
	session := s.session()
	if steps == 0 {
		session.zoom = 0
	} else {
		session.zoom = min(max(s.zoomOf(session)+steps*zoomStep, config.MinZoom), config.MaxZoom)
	}
	s.zoomPages(session)
	session.note = percent(s.zoomOf(session), "Zoom ")
	s.say()
}

func percent(value int, before string) string { return fmt.Sprintf("%s%d %%", before, value) }

// configBody is the settings' page: each setting a field that applies
// as it changes, and a button back to the defaults.
func configBody(s *Screen) []*ui.Node {
	s.fields = nil
	body := []*ui.Node{html.Div(ui.ID("config-head"), html.H1(ui.Text(settings)),
		html.Button(ui.ID("set-reset"), ui.Text("Reset to defaults"), ui.OnClick(func() {
			s.configure(func(c *config.Config) { *c = config.Default() })
		})))}
	if s.misread != nil {
		body = append(body, html.P(ui.ID("config-problem"), ui.Text("The settings' file is not in use: "+
			s.misread.Error()+". It is written again when a setting changes.")))
	}
	body = append(body,
		html.H2(ui.Text("Start")),
		s.textSetting("set-start-page", "Start page", "What a new tab and the home button show: "+tabs.Home+
			" or an address.", func(c *config.Config) *string { return &c.StartPage }, address),
		html.H2(ui.Text("Search")),
		s.engineSetting(),
		html.H2(ui.Text("Appearance")),
		s.appearanceSetting(),
		html.H2(ui.Text(saves)),
		s.textSetting("set-downloads", "Folder", "Where files are saved. Empty is the system's: "+
			s.opts.DefaultDownloads+".", func(c *config.Config) *string { return &c.Downloads }, same),
		s.given(),
		html.H2(ui.Text(visited)),
		s.checkSetting("set-keep-history", "Keep the pages visited",
			func(c *config.Config) *bool { return &c.KeepHistory }),
		s.numberSetting("set-history-limit", "Visits kept", "", config.MinHistory, config.MaxHistory,
			func(c *config.Config) *int { return &c.HistoryLimit }),
		html.Div(ui.Class("setting"), html.Button(ui.ID("set-clear-history"), ui.Text("Clear history"),
			ui.OnClick(s.clearHistory))),
		html.H2(ui.Text("Pages")),
		s.zoomSetting(),
		s.checkSetting("set-scroll-reversed", "Reverse the way the wheel and the trackpad scroll (light's own "+
			"pages too)", func(c *config.Config) *bool { return &c.ScrollReversed }),
		s.numberSetting("set-scroll-speed", "Scroll speed", "How far the wheel and the trackpad scroll, in "+
			"percent of what the system says; light's own pages too.", config.MinScrollSpeed, config.MaxScrollSpeed,
			func(c *config.Config) *int { return &c.ScrollSpeed }),
		s.checkSetting("set-pictures", "Load pictures (pages loaded from now on)",
			func(c *config.Config) *bool { return &c.Pictures }),
		s.checkSetting("set-frames", "Load frames (the pages other pages show inside them)",
			func(c *config.Config) *bool { return &c.Frames }),
		s.checkSetting("set-meta-refresh", "Follow a page that refreshes elsewhere at once (from now on)",
			func(c *config.Config) *bool { return &c.MetaRefresh }),
		s.checkSetting("set-javascript", "Run JavaScript (pages loaded from now on)",
			func(c *config.Config) *bool { return &c.JavaScript }),
		html.P(ui.ID("javascript-engine"), ui.Class("hint"), ui.Text(engine())),
		html.H2(ui.Text("Cookies")),
		s.checkSetting("set-cookies", "Keep the cookies sites set, and send them back",
			func(c *config.Config) *bool { return &c.Cookies }),
		s.checkSetting("set-third-party-cookies", "Those of other sites than the page's too",
			func(c *config.Config) *bool { return &c.ThirdPartyCookies }),
		s.clearCookiesSetting(),
		s.clearDatabasesSetting(),
		html.H2(ui.Text("Notifications")),
		s.notificationsSetting(),
		html.H2(ui.Text("Network")),
		s.checkSetting("set-local-network", "Let pages reach this machine and the local network",
			func(c *config.Config) *bool { return &c.LocalNetwork }),
		s.numberSetting("set-timeout", "Request timeout", "Seconds a page may take. It then opens "+
			"without the sheets and the scripts that did not come.",
			config.MinTimeout, config.MaxTimeout, func(c *config.Config) *int { return &c.Timeout }),
		s.numberSetting("set-redirects", "Redirects followed", "For one navigation.",
			config.MinRedirects, config.MaxRedirects, func(c *config.Config) *int { return &c.Redirects }),
		placeholder(s.textSetting("set-user-agent", "User-Agent", "What light says it is to a server and to a "+
			"page's scripts. Empty is light's own.", func(c *config.Config) *string { return &c.UserAgent }, same),
			identity.Default(s.opts.Version)),
		s.languagesSetting(),
		html.H2(ui.Text("Developer tools")),
		s.checkSetting("set-preserve-log", "Preserve the log in new tabs",
			func(c *config.Config) *bool { return &c.PreserveLog }),
		s.numberSetting("set-requests", "Requests kept", "In each tab's Network panel.",
			config.MinRequests, config.MaxRequests, func(c *config.Config) *int { return &c.Requests }),
		html.H2(ui.Text(tuningTitle)),
		html.P(
			ui.Class("hint"),
			ui.Text("Values that trade memory, quality or care for speed are on the "),
			s.anchor(own+tuningName, ui.ID("set-tuning-link"), ui.Text(tuningTitle)),
			ui.Text(" page."),
		),
	)
	if s.modelGiven() {
		body = append(body, html.H2(ui.ID("experimental"), ui.Text("Experimental")),
			html.P(ui.Class("hint"), ui.Text("New, and it can be wrong. Off unless you turn it on.")),
			html.H3(ui.Text(modelName)), s.modelSettings(), s.sortingSettings(), s.recallSettings(),
			s.translationSettings())
	}
	return body
}

func same(text string) string { return text }

// address is what was typed as an address, words as a search of
// light's own pages.
func address(typed string) string { return tabs.Resolve(typed, nil) }

// asSystem is the value of the appearance's choice that follows the
// system.
const asSystem = "system"

// appearanceSetting is the choice of the appearance: the system's, or
// one whatever the system's.
func (s *Screen) appearanceSetting() *ui.Node {
	const id = "set-appearance"
	field := html.Select(ui.ID(id), html.Option(ui.Value(asSystem), ui.Text("As the system")),
		html.Option(ui.Value(config.AppearanceLight), ui.Text("Light")),
		html.Option(ui.Value(config.AppearanceDark), ui.Text("Dark")))
	ui.On(field, ui.EventChange, func() {
		chosen := s.doc.Value(field)
		if chosen == asSystem {
			chosen = config.AppearanceSystem
		}
		s.configure(func(c *config.Config) { c.Appearance = chosen })
	})
	show := func() {
		chosen := s.config.Appearance
		if chosen == config.AppearanceSystem {
			chosen = asSystem
		}
		s.doc.SetValue(field, chosen)
	}
	s.fields = append(s.fields, show)
	show()
	return setting(id, "Appearance", "Of light's own pages: as the system is, and as it changes, or always "+
		"light or dark. A click on the start page's logo sets the other one than shown.", field)
}

// languagesSetting is the languages a site is asked for, over the
// system's as they stand.
func (s *Screen) languagesSetting() *ui.Node {
	const id = "set-accept-language"
	row := s.textSetting(id, "Languages", "The languages a site is asked for, most wanted first, as fr-FR, en. "+
		"Empty is the system's.", func(c *config.Config) *string { return &c.Languages }, same)
	show := func() { placeholder(row, strings.Join(identity.Languages(s.preferred()), ", ")) }
	s.fields = append(s.fields, show)
	show()
	return row
}

// engineSetting is the choice of the search engine.
func (s *Screen) engineSetting() *ui.Node {
	const id = "set-search-engine"
	field := html.Select(ui.ID(id))
	for _, e := range search.Engines() {
		field.Append(html.Option(ui.Value(e.ID), ui.Text(e.Name)))
	}
	ui.On(field, ui.EventChange, func() {
		chosen := s.doc.Value(field)
		s.configure(func(c *config.Config) { c.SearchEngine = chosen })
	})
	mark := html.Img(ui.ID("engine-mark"), ui.Attr("alt", ""))
	show := func() {
		s.doc.SetValue(field, s.config.SearchEngine)
		mark.SetAttr("src", s.mark())
	}
	s.fields = append(s.fields, show)
	show()
	return setting(id, "Search engine", "What is typed in the address bar and is not an address is sent to it, "+
		"on Enter.", html.Div(ui.Class("choice"), mark, field))
}

// engine says what runs a page's scripts in this build.
func engine() string {
	if !script.Available() {
		return "This build of light has no JavaScript engine: no script runs, whatever the setting. " +
			"Build it with -tags v8 to have one."
	}
	return "Scripts run in " + script.Engine() + ", see " + scriptsPage + "."
}

// given says the run was given a downloads folder, which the setting
// does not change.
func (s *Screen) given() *ui.Node {
	note := html.P(ui.ID("downloads-given"), ui.Class("hint"))
	if s.opts.Downloads != "" {
		note.SetText("This run was given a folder, used whatever the setting: " + s.opts.Downloads + ".")
	}
	return note
}

// setting is one row of the page: a label, its field, and what it is.
func setting(id, label, hint string, field *ui.Node) *ui.Node {
	row := html.Div(ui.Class("setting"), html.Label(ui.Attr("for", id), ui.Text(label)), field)
	if hint != "" {
		row.Append(html.Span(ui.Class("hint"), ui.Text(hint)))
	}
	return row
}

// entered has field apply when it is left changed or Enter is pressed
// in it, and shown again after any change of the settings.
func (s *Screen) entered(field *ui.Node, apply, refresh func()) {
	ui.On(field, ui.EventChange, apply)
	ui.On(field, ui.EventSubmit, apply)
	s.fields = append(s.fields, refresh)
}

// textSetting is a setting that is a text, kept as read makes of what
// is typed.
func (s *Screen) textSetting(id, label, hint string, of func(*config.Config) *string,
	read func(string) string) *ui.Node {
	field := html.Input(ui.ID(id), ui.Value(*of(&s.config)))
	s.entered(field, func() {
		typed := s.doc.Value(field)
		s.configure(func(c *config.Config) {
			if *of(c) = typed; typed != "" {
				*of(c) = read(typed)
			}
		})
	}, func() { s.doc.SetValue(field, *of(&s.config)) })
	return setting(id, label, hint, field)
}

// placeholder has the field of a text setting's row show what the
// setting is when it is left empty.
func placeholder(row *ui.Node, text string) *ui.Node {
	row.Children()[1].SetAttr("placeholder", text)
	return row
}

// numberSetting is a setting that is a whole number between low and
// high.
func (s *Screen) numberSetting(id, label, hint string, low, high int, of func(*config.Config) *int) *ui.Node {
	field := html.Input(ui.ID(id), ui.Type("number"), ui.Attr("min", strconv.Itoa(low)),
		ui.Attr("max", strconv.Itoa(high)), ui.Value(strconv.Itoa(*of(&s.config))))
	s.entered(field, func() {
		typed, err := strconv.Atoi(s.doc.Value(field))
		if err != nil {
			typed = low - 1
		}
		s.configure(func(c *config.Config) { *of(c) = typed })
	}, func() { s.doc.SetValue(field, strconv.Itoa(*of(&s.config))) })
	return setting(id, label, fmt.Sprintf("%s %d to %d.", hint, low, high), field)
}

// checkSetting is a setting that is on or off.
func (s *Screen) checkSetting(id, label string, of func(*config.Config) *bool) *ui.Node {
	field := html.Input(ui.ID(id), ui.Type("checkbox"))
	if *of(&s.config) {
		field.SetAttr("checked", "")
	}
	ui.On(field, ui.EventChange, func() {
		on := s.doc.Checked(field)
		s.configure(func(c *config.Config) { *of(c) = on })
	})
	s.fields = append(s.fields, func() { s.doc.SetChecked(field, *of(&s.config)) })
	return html.Div(ui.Class("setting"), html.Label(ui.Class("check"), field, ui.Text(label)))
}

// zoomSetting is the zoom of pages of the web: a slider, and what it
// stands at.
func (s *Screen) zoomSetting() *ui.Node {
	const id = "set-zoom"
	shown := html.Span(ui.ID("zoom-shown"), ui.Text(percent(s.config.Zoom, "")))
	field := html.Input(ui.ID(id), ui.Type("range"), ui.Attr("min", strconv.Itoa(config.MinZoom)),
		ui.Attr("max", strconv.Itoa(config.MaxZoom)), ui.Attr("step", strconv.Itoa(zoomStep)),
		ui.Value(strconv.Itoa(s.config.Zoom)))
	apply := func() {
		typed, _ := strconv.ParseFloat(s.doc.Value(field), 64)
		s.configure(func(c *config.Config) { c.Zoom = int(typed) })
	}
	ui.On(field, ui.EventInput, apply)
	s.entered(field, apply, func() {
		s.doc.SetValue(field, strconv.Itoa(s.config.Zoom))
		shown.SetText(percent(s.config.Zoom, ""))
	})
	return html.Div(ui.Class("setting"), html.Label(ui.Attr("for", id), ui.Text("Zoom of pages of the web")), field,
		shown)
}
