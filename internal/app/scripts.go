package app

import (
	"context"
	_ "embed"
	"errors"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/console"
	"github.com/lantervale/light/pkg/cookies"
	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/frames"
	"github.com/lantervale/light/pkg/netlog"
	"github.com/lantervale/light/pkg/script"
	"github.com/lantervale/light/pkg/tabs"
)

const (
	// scriptsPage is the page that shows what light runs of JavaScript.
	scriptsPage = own + scriptsName
	// scriptsData is what that page fetches.
	scriptsData = scriptsPage + "/data.json"
	// storageFile is the file of what sites store, in the folder light
	// is given.
	storageFile = "storage.json"
	// consoleLines is how many lines a tab's console keeps.
	consoleLines = 1000
)

//go:embed scripts.html
var scriptsDemo string

// scriptsAnswer is what scriptsData answers.
const scriptsAnswer = `{"message": "fetched by a script", "items": ["through light's fetcher", "listed in Network"]}`

// running is the scripts of the page a tab shows.
type running struct {
	page *web.Page
	rt   *dom.Runtime
	// at is the address the scripts know their page at, pressed whether
	// the pointer went down in it and is not up yet, and keyboard whether
	// the last press was in the page, which then hears the keys.
	at       string
	pressed  bool
	keyboard bool
	// corner is where the page's view began in the window when the
	// pointer was last over it.
	corner geom.Vec2
	// acting is whether the scripts are being told of a click of the
	// player's: what they do meanwhile is the player's act.
	acting bool
	// kin are the documents the scripts share their engine with, nil
	// for none (framekin.go).
	kin *dom.Kin
}

// scripting reports whether pages are loaded for their scripts to run.
func (s *Screen) scripting() bool { return s.config.JavaScript && script.Available() }

// scriptsBody is the page of light's that runs scripts: built as a page
// of the web is, from HTML light holds.
func (s *Screen) scriptsBody() shownPage {
	session := s.session()
	page := session.pages[scriptsPage]
	if page == nil {
		page = s.current().Local(scriptsPage, scriptsDemo, web.Links{Open: s.activate, Over: s.point, Save: s.download})
		session.pages[scriptsPage] = page
		s.zoomPages(session)
	}
	if page.Err != nil {
		return s.unreachable(scriptsPage, page.Err.Error())
	}
	toggle(page.Doc.Body(), "dark", s.dark())
	return s.hosted(page)
}

// leave ends the scripts of the page a tab showed once it shows
// another. A page whose scripts ended is fetched again when the tab
// comes back to it.
func (s *Screen) leave(tab *tabs.Tab, session *session) {
	if was := session.scripts; was != nil && session.pages[shownBy(tab.Current())] != was.page {
		s.end(session)
	}
}

// end closes a tab's scripts and forgets their page.
func (s *Screen) end(session *session) {
	was := session.scripts
	if was == nil {
		return
	}
	session.scripts = nil
	was.rt.Close()
	for address, page := range session.pages {
		if page == was.page {
			delete(session.pages, address)
		}
	}
}

// runScripts runs a frame of the scripts of the shown page, then of
// each of its frames' documents: it gives them what they posted each
// other, starts them the first time, then tells them of the pointer
// and the keys. A document with nothing to run has none, the page's
// until the console starts them. A tab that is not shown runs nothing.
func (s *Screen) runScripts() {
	defer s.settle()
	clear(s.framedScripts)
	s.framedScripts = s.framedScripts[:0]
	if s.asked() {
		return
	}
	tab, session := s.browser.Tab(), s.session()
	page := session.pages[tab.Current()]
	if s.host == nil || page == nil || page.Err != nil {
		return
	}
	set := session.frames[page]
	if set != nil {
		set.deliver()
	}
	live := session.scripts
	if live == nil && page.Scripted() {
		live = s.start(tab, session, page)
	}
	if live != nil && live.page == page {
		if live.at != tab.Current() {
			live.at = tab.Current()
			live.rt.Arrived(live.at)
		}
		s.giveFrame(live.rt)
		if page.Timing != nil && page.Timing.At(web.Loaded).IsZero() && live.rt.Loaded() {
			page.Timing.Mark(web.Loaded)
			s.tellTiming(page)
		}
	}
	s.runFrames(set)
	s.offerFocus(set)
	if set != nil {
		set.deliver()
	}
	s.pointer(page, set)
	s.keys(set)
}

// giveFrame runs a frame of the scripts of a document, and asks for the
// next one they need.
func (s *Screen) giveFrame(rt *dom.Runtime) {
	s.framedScripts = append(s.framedScripts, rt)
	rt.Frame()
	s.askFor(rt)
}

// settle does what scripts asked of the tab while they ran.
func (s *Screen) settle() {
	later := s.later
	s.later = nil
	for _, do := range later {
		do()
	}
}

// start makes the scripts of a page and runs them, unless another tab
// runs them already.
func (s *Screen) start(tab *tabs.Tab, session *session, page *web.Page) *running {
	if page.Tree.Activate != nil {
		return nil
	}
	live := &running{page: page, at: tab.Current()}
	if live.kin = s.framesOf(tab, page).kinOf(nil); live.kin.Held() {
		return nil
	}
	rt, err := dom.New(page, s.scriptHost(tab, session, live))
	if err != nil {
		session.said.Add(console.Line{Level: console.Error, Text: "The page's scripts do not run: " + err.Error(),
			Source: page.Address})
		page.Scripts, page.Tree = nil, nil
		return nil
	}
	live.rt = rt
	session.scripts = live
	rt.Start()
	return live
}

// scripted are the scripts that run in the shown page and its frames.
func (s *Screen) scripted(set *framed) []*running {
	var all []*running
	if live := s.session().scripts; live != nil {
		all = append(all, live)
	}
	if set != nil {
		for _, f := range set.all {
			if f.run != nil {
				all = append(all, f.run)
			}
		}
	}
	return all
}

// pointer tells the scripts of the pointer moving, once a frame, and of
// the left button going down and coming up in their document, the
// page's or a frame's. The page is asked what is under the pointer only
// then, and for a move only when something listens to it. A pointer that
// leaves the window is over nothing, and once back is over what is there,
// before it moves; it is over what comes under it too, as the page moves.
// The document the button went down in hears of the
// pointer wherever it is until the button is up, as a browser tells it.
func (s *Screen) pointer(page *web.Page, set *framed) {
	in := s.win.Input()
	by := in.Mouse().Sub(s.pointerWas)
	s.pointerWas = in.Mouse()

	away := !in.PointerInside()
	crossed := away != s.pointerAway
	s.pointerAway = away
	shifted := s.shifted
	s.shifted = false

	moved := (by != geom.Vec2{} || crossed || shifted) && s.hearsMoves(set)
	pressed, released := in.Pressed(input.MouseLeft), in.Released(input.MouseLeft)
	if !moved && !pressed && !released {
		return
	}

	over := pointed{}
	if !away || pressed {
		over = s.pointed(page, set)
	}
	if moved {
		s.hoverIn(over, set)
	}
	if moved && by != (geom.Vec2{}) {
		s.moveIn(over, by, set)
	}
	if pressed {
		s.pressIn(over, set)
	}
	if released {
		s.releaseIn(over, set)
	}
}

// lookUnder finds whether something else has come under a still pointer
// than what a document that listens to it was told, the page laid out or
// scrolled since, and reports whether a frame is needed: to tell it, or
// to look again once a scroll is over. As in Chrome, a page is not told
// of all that passes under the pointer while it scrolls.
func (s *Screen) lookUnder() bool {
	session := s.session()
	page := session.pages[s.browser.Tab().Current()]
	if s.pointerAway || page == nil || !slices.ContainsFunc(s.framedScripts, (*dom.Runtime).HearsHover) {
		return false
	}
	if slices.ContainsFunc(s.framedScripts, (*dom.Runtime).Scrolling) {
		return true
	}

	set := session.frames[page]
	over := s.pointed(page, set)
	s.shifted = slices.ContainsFunc(s.scripted(set), func(live *running) bool {
		return slices.Contains(s.framedScripts, live.rt) && live.rt.HearsHover() &&
			!live.rt.ToldOver(over.hoveredIn(live))
	})

	return s.shifted
}

// hearsMoves reports whether any document of the shown page listens to
// the pointer moving, or to what it comes over.
func (s *Screen) hearsMoves(set *framed) bool {
	return slices.ContainsFunc(s.scripted(set), func(live *running) bool { return live.rt.HearsMoves() })
}

// pointed is what of a page is under the pointer: the scripts of its
// document, the element, and the place in that document's view. There
// are no scripts off the page or where none run.
type pointed struct {
	live   *running
	target *ui.Node
	at     geom.Vec2
	// in is the frame whose document that is, nil for the page's, and
	// hovered the element, that of a frame that shows no document
	// included, which is no target.
	in      *frame
	hovered *ui.Node
}

func (s *Screen) pointed(page *web.Page, set *framed) pointed {
	at, over := s.onPage()
	if !over || s.overlaid() {
		return pointed{}
	}

	s.picked++
	mouse := s.win.Input().Mouse()
	if live := s.session().scripts; live != nil {
		live.corner = mouse.Sub(at)
	}
	target, in, at := s.under(page, at)
	live := set.scriptsIn(s.session(), in)
	if live == nil {
		return pointed{in: in}
	}
	live.corner = mouse.Sub(at)

	hovered := target
	if hovered == nil {
		hovered = live.page.Doc.ElementAt(at)
	}
	return pointed{live: live, target: target, at: at, in: in, hovered: hovered}
}

// hoveredIn is the element of live's document the pointer is over, that
// of the frame it is in when it is in one, nil for none.
func (p pointed) hoveredIn(live *running) *ui.Node {
	if p.live == live {
		return p.hovered
	}
	for f := p.in; f != nil; f = f.parent {
		if f.in == live.page {
			return f.node
		}
	}
	return nil
}

// hoverIn tells the scripts of every document what the pointer is over.
func (s *Screen) hoverIn(over pointed, set *framed) {
	at := s.win.Input().Mouse()
	for _, live := range s.scripted(set) {
		live.rt.Hover(over.hoveredIn(live), pagePoint(live, at.Sub(live.corner)), s.held())
	}
}

// moveIn tells the scripts the button is down in that the pointer moved,
// those under it when it is up.
func (s *Screen) moveIn(over pointed, by geom.Vec2, set *framed) {
	live := over.live
	for _, other := range s.scripted(set) {
		if other.pressed {
			live = other
		}
	}
	if live == nil || !live.pressed && over.target == nil {
		return
	}

	target, at := s.within(live, over)
	moved := dom.Moved{At: pagePoint(live, at), By: pagePoint(live, by)}
	live.rt.Move(target, moved, s.held())
}

// within is where the pointer is for the scripts it is pressed in: over
// what element, nil outside their document, and at what place of their
// view.
func (s *Screen) within(live *running, over pointed) (*ui.Node, geom.Vec2) {
	if over.live == live {
		return over.target, over.at
	}
	return nil, s.win.Input().Mouse().Sub(live.corner)
}

// pressIn tells the scripts under the pointer of a press.
func (s *Screen) pressIn(over pointed, set *framed) {
	if set != nil {
		set.focusOffered = true
	}
	for _, other := range s.scripted(set) {
		other.pressed, other.keyboard = false, false
	}
	live := over.live
	if live == nil || over.target == nil {
		return
	}

	live.pressed, live.keyboard = true, true
	live.act(func() {
		live.rt.Press(over.target, pagePoint(live, over.at), s.held())
	})
}

// releaseIn tells the scripts the button went down in of its release.
func (s *Screen) releaseIn(over pointed, set *framed) {
	for _, live := range s.scripted(set) {
		if !live.pressed {
			continue
		}
		live.pressed = false

		target, at := s.within(live, over)
		live.act(func() {
			live.rt.Release(target, pagePoint(live, at), s.held())
		})
	}
}

// act runs what tells the scripts of an act of the player's.
func (live *running) act(tell func()) {
	live.acting = true
	tell()
	live.acting = false
}

// standing is how to run later what is asked for now: as the player's
// act too when the scripts are being told of one.
func (live *running) standing() func(run func()) {
	if live.acting {
		return live.act
	}
	return plainly
}

func plainly(run func()) { run() }

// pagePoint is the place at of the window in the points of live's
// page, which its zoom scales.
func pagePoint(live *running, at geom.Vec2) dom.Point {
	zoom := live.page.Doc.Zoom()
	if zoom <= 0 {
		zoom = 1
	}
	return dom.Point{X: at.X / zoom, Y: at.Y / zoom}
}

// keys tells the scripts of the document last clicked in of what the
// keys pressed since typed. The keys that type nothing reach them
// through ui, before it acts on them (dom.Host.Hears).
func (s *Screen) keys(set *framed) {
	in := s.win.Input()
	if !s.hearing() {
		return
	}
	for _, live := range s.scripted(set) {
		if !live.keyboard || live.rt.Closed() {
			continue
		}
		held := s.held()
		for _, r := range in.Text() {
			live.rt.Key(string(r), codeOf(r), held)
		}
	}
}

// hearing reports whether the shown page may hear the keys: the
// address field is not being edited and nothing of light's is over it.
func (s *Screen) hearing() bool {
	return !s.editing && !s.overlaid()
}

// codeOf is the code of the key that types r on a US keyboard, "" for
// one light does not know.
func codeOf(r rune) string {
	switch {
	case r == ' ':
		return "Space"
	case r >= 'a' && r <= 'z':
		return "Key" + strings.ToUpper(string(r))
	case r >= 'A' && r <= 'Z':
		return "Key" + string(r)
	case r >= '0' && r <= '9':
		return "Digit" + string(r)
	}
	return ""
}

// scriptHost is what a page's scripts ask of the screen. What moves
// the tab waits for the scripts to return.
func (s *Screen) scriptHost(tab *tabs.Tab, session *session, live *running) dom.Host {
	shown := func() bool { return s.browser.Tab() == tab && session.scripts == live }
	later := func(do func()) {
		s.later = append(s.later, func() {
			if shown() {
				do()
			}
		})
	}
	host := dom.Host{
		Console: func(m dom.Message) {
			session.said.Add(console.Line{Level: console.Level(m.Level), Text: m.Text, Source: m.Source, Line: m.Line,
				Stack: m.Stack, Depth: m.Depth, At: m.At})
		},
		Ask:  s.pageDialogs(tab, session, live),
		Hold: &s.modalOf(tab).hold,
		Slow: s.pageSlowed(tab, live), Patience: s.patience(),
		Cleared: session.said.Clear,
		Stopped: func(what string) { s.noteStopped(live.page, what) },
		Wake:    s.wake,
		Navigate: func(address string, replace bool) {
			by := live.by(s)
			later(func() {
				if replace {
					by(func() {
						fresh := s.session().answersForm(address)
						s.depart(address, fresh, func() { tab.Redirect(tab.Current(), address) })
					})
					return
				}
				by(func() { s.Open(address) })
			})
		},
		Refill:        func() { session.refill(live.page) },
		Reload:        func() { later(func() { s.reloadByPage(tab, live.page) }) },
		Notifications: s.pageNotifications(tab, live),
		Post: func(sent web.Submission) {
			by := live.by(s)
			later(func() { by(func() { s.posted(sent) }) })
		},
		Aimed: func(sent web.Submission) bool {
			if !asksWindow(sent.Target) {
				return false
			}
			by := live.by(s)
			later(func() { by(func() { s.targeted(tab, sent.Address, sent.Target, &sent) }) })
			return true
		},
		Moved: func(how, address string, place bool) {
			if how == "replace" {
				tab.Redirect(tab.Current(), address)
				session.renameAnswer(tab)
			} else {
				s.keep(tab)
				from := tab.At()
				tab.Push(address)
				session.carryAnswer(tab, from)
			}
			if !place {
				session.nameAnswer(tab)
			}
			session.pages[address], live.at = live.page, address
			later(s.showNavigation)
		},
		Travel:  func(delta int) { later(func() { s.travel(nil, live.acting, delta) }) },
		Steps:   tab.Len,
		Fetch:   func(q dom.Request, done func(dom.Response)) func() { return s.fetchFor(session, live, q, done) },
		Cookies: s.jar.Page(live.address),
		Storage: func(area string) dom.Storage { return s.storageIn(session, "", originOf(live.page.Address), area) },
		Bases:   s.pageDatabases(live),
		Objects: session.madeIn(live.page, frames.Origin(live.page.Base)),
		Windows: &windows{s: s, set: s.framesOf(tab, live.page)},
		Kin:     live.kin, Self: topWindow,
		Loading: func() bool { return s.framesOf(tab, live.page).loading(nil) },
		Broadcast: func(name string, m dom.Posted) {
			if origin := frames.Origin(live.page.Base); origin != opaqueOrigin && origin != "" {
				s.broadcast(live, district{origin: origin}, name, m)
			}
		},
		Viewport: func() (float32, float32) {
			return s.pageSize(live.page)
		},
		Hears:     func() bool { return live.keyboard && s.hearing() },
		Elsewhere: s.linksElsewhere,
		Save:      func(address, name string) { s.saveShown(tab, address, name) },
		Standing:  live.standing,
		Titled:    func(string) { later(s.showTabs) },
		Navigator: s.navigator(),
		Window:    s.around,
		Screen:    s.monitor,
		Ratio:     func() float32 { return s.ratio(live.page.Doc.Zoom()) },
		Budget:    s.opts.ScriptBudget,
		Slice:     s.config.ScriptSlice(),
		Memory:    uint64(s.config.ScriptMemory) << 20, //nolint:gosec // one of config.ScriptMemories
	}
	s.pageModel(&host)
	return host
}

// fetchFor fetches what a page's script asked for, off the frame, as
// the tab's own requests are: listed in its Network panel as a
// script's.
func (s *Screen) fetchFor(session *session, live *running, q dom.Request, done func(dom.Response)) func() {
	if q.Address == scriptsData {
		go done(dom.Response{Status: http.StatusOK, StatusText: "200 OK", Address: q.Address, Text: scriptsAnswer,
			Header: map[string]string{"Content-Type": "application/json"}, Kind: string(fetch.Basic)})
		return func() {}
	}
	page := live.address()
	ctx, cancel := context.WithTimeout(asking(cookies.Within(context.Background(), page), live, q), s.timeout())
	client := s.current().Client
	if q.Mode != "" || (!q.Script && !q.Sheet) {
		go func() {
			defer cancel()
			done(called(ctx, client, session.log, fetch.Call{Page: page}, q))
		}()
		return cancel
	}
	kind := netlog.Script
	if q.Sheet {
		kind = netlog.Stylesheet
	}
	go func() {
		defer cancel()
		done(got(client.Get(netlog.With(ctx, session.log, asker(q), kind), q.Address, "*/*")))
	}()
	return cancel
}

// called is what came of a fetch of the script of a document, by, or
// of its asking for a module script: sent as a
// browser sends it, another origin's answer given only when that origin
// shares it. A request that was blocked is a blocked row of log: one of
// its own when nothing was sent, the row of what was sent otherwise.
func called(ctx context.Context, client *fetch.Client, log *netlog.Log, by fetch.Call, q dom.Request) dom.Response {
	kind := netlog.XHR
	if q.Script {
		kind = netlog.Script
	}
	ctx, trail := netlog.Trailed(netlog.With(ctx, log, asker(q), kind))
	header := http.Header{}
	for name, value := range q.Header {
		header.Set(name, value)
	}
	by.Method, by.Address, by.Header, by.Body = q.Method, q.Address, header, q.Body
	by.Mode, by.Credentials, by.Redirect = fetch.Mode(q.Mode), fetch.Credentials(q.Credentials), fetch.Redirect(q.Redirect)
	result, err := client.Script(ctx, by)
	var blocked *fetch.BlockedError
	switch {
	case errors.As(err, &blocked) && blocked.Sent:
		log.Refuse(trail.Last(), blocked.Why)
	case errors.As(err, &blocked):
		log.Block(q.Method, blocked.Address, asker(q), kind, blocked.Why)
	}
	if err != nil {
		return dom.Response{Err: err}
	}
	return dom.Response{Status: result.Status, StatusText: http.StatusText(result.Status), Address: result.Address,
		Header: flat(result.Header), Body: result.Body, Kind: string(result.Kind), Redirected: result.Redirected}
}

// flat is an answer's headers as scripts read them, a value each, but
// the cookies it sets.
func flat(header http.Header) map[string]string {
	out := map[string]string{}
	for name := range header {
		if name != "Set-Cookie" {
			out[name] = strings.Join(header.Values(name), ", ")
		}
	}
	return out
}

// asker is who a request of a script is listed as asked by: the script
// and the line of a fetch or an XMLHttpRequest, as the console names
// them, "script" for a script element and when they are unknown.
func asker(q dom.Request) string {
	if where := (console.Line{Source: q.Source, Line: q.Line}).Where(); where != "" && !q.Script && !q.Sheet {
		return where
	}
	return "script"
}

// storageIn is an area of the storage of the documents of an origin:
// what they keep between runs ("local"), or for as long as their tab
// ("session"). top is "" for the site's own, and the site of the tab's
// page for what a frame of another site, or in one, keeps apart under
// it. A document with no site of its own keeps nothing longer than
// itself.
func (s *Screen) storageIn(session *session, top, origin, area string) dom.Storage {
	switch {
	case origin == "":
		return nil
	case area == "local" && top == "":
		return s.sites.Area(origin)
	case area == "local":
		return s.sites.Framed(top, origin)
	}
	key := origin
	if top != "" {
		key = top + "\x00" + origin
	}
	if session.kept[key] == nil {
		session.kept[key] = tabStorage{}
	}
	return session.kept[key]
}

// fetchInFrame is fetchFor for the scripts of the document f shows.
func (s *Screen) fetchInFrame(f *frame, live *running, q dom.Request, done func(dom.Response)) func() {
	session := f.set.session
	ctx, cancel := context.WithTimeout(s.asksInFrame(context.Background(), f, live, q), s.timeout())
	client := s.current().Client
	if q.Mode != "" || (!q.Script && !q.Sheet) {
		by := fetch.Call{Page: live.address(), Opaque: f.held.Opaque(), Top: f.set.top.Base}
		go func() {
			defer cancel()
			done(called(ctx, client, session.log, by, q))
		}()
		return cancel
	}
	kind := netlog.Script
	if q.Sheet {
		kind = netlog.Stylesheet
	}
	go func() {
		defer cancel()
		done(got(client.Get(netlog.With(ctx, session.log, asker(q), kind), q.Address, "*/*")))
	}()
	return cancel
}

// got is the answer to a script element's or a sheet's request, as
// its document's scripts are told it.
func got(answer *fetch.Answer, err error) dom.Response {
	if err != nil {
		return dom.Response{Err: err}
	}
	return dom.Response{Status: answer.Status, StatusText: http.StatusText(answer.Status), Address: answer.Address,
		Header: flat(answer.Header), Text: answer.Code()}
}

// originOf is the site an address is of, "" for one that has none.
func originOf(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// tabStorage is what a site keeps for as long as its tab.
type tabStorage map[string]string

func (t tabStorage) Get(key string) (string, bool) {
	value, ok := t[key]
	return value, ok
}
func (t tabStorage) Set(key, value string) { t[key] = value }
func (t tabStorage) Remove(key string)     { delete(t, key) }
func (t tabStorage) Clear()                { clear(t) }
func (t tabStorage) Keys() []string {
	keys := make([]string, 0, len(t))
	for key := range t {
		keys = append(keys, key)
	}
	return keys
}

var errNoScripts = errors.New("this tab's page runs no script")

// unscripted is why the shown tab's page runs no script, "" when it
// does or would.
func (s *Screen) unscripted() string {
	switch {
	case !script.Available():
		return "This build of light has no JavaScript engine: no script runs, and the console evaluates nothing. " +
			"Build it with -tags v8 (task run) to have one."
	case !s.config.JavaScript:
		return "JavaScript is off in the settings (" + configPage + "): pages loaded so run no script, and the " +
			"console evaluates nothing."
	}
	return ""
}

// evaluate runs what the console's line holds in the shown tab's page,
// whose scripts start for it when the page had none to run.
func (s *Screen) evaluate(source string) (string, error) {
	tab, session := s.browser.Tab(), s.session()
	live := session.scripts
	if page := session.pages[tab.Current()]; live == nil && page != nil && page.Err == nil && page.Tree != nil &&
		(s.host != nil || page.Tree.Unshown()) {
		live = s.start(tab, session, page)
	}
	if live == nil {
		return "", errNoScripts
	}
	s.name()
	return s.evaluated(live, source)
}

// evaluated is what a line of the console gives in a document's
// scripts.
func (s *Screen) evaluated(live *running, source string) (string, error) {
	began := time.Now()
	value, err := live.rt.Evaluate(source)
	if err != nil && time.Since(began) > time.Second {
		return "", errors.New("the line ran too long and was stopped")
	}
	return value, err
}

// noteStopped writes that a script was stopped where a run that nobody watches is read afterwards.
func (s *Screen) noteStopped(page *web.Page, what string) {
	if s.opts.Driven {
		log.Printf("light: %s: %s", page.Address, what)
	}
}
