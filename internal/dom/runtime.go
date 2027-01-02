// Package dom is the web's API as a page's scripts find it, bound onto
// the page's tree (web.Tree): window, document, elements, events,
// timers and requests. The API itself is written in JavaScript (js/),
// over one function of light's that does what only light can: read and
// change the tree, tell the time, fetch, navigate. A Runtime is one page's:
// it runs the page's scripts, and each frame what they left to run.
package dom

import (
	"embed"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lantervale/ember/clock"
	"github.com/lantervale/ember/geom"
	device "github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/policy"
	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/idb"
	"github.com/lantervale/light/pkg/instant"
	"github.com/lantervale/light/pkg/script"
)

//go:embed js/*.js
var sources embed.FS

// origin names light's own script in errors and stacks.
const origin = "light:dom"

// Message is one line of the console: what a script printed, or an
// exception nothing caught.
type Message struct {
	// Level is log, info, warn, error or debug.
	Level, Text string
	// Source is the address of the script it came from and Line where,
	// "" and 0 when unknown.
	Source string
	Line   int
	// Stack is the calls that led to it, a line each, "" when it has
	// none to show, and Depth how many groups it was said in.
	Stack string
	Depth int
	At    time.Time
}

// Request is what a script asks to be fetched.
type Request struct {
	Method, Address string
	Header          map[string]string
	// Body is what a fetch carries, nil for nothing.
	Body []byte
	// Mode, Credentials and Redirect are those of a fetch, as scripts
	// name them ("cors", "same-origin", "follow"), and Keepalive whether
	// it goes on once the page is left.
	Mode, Credentials, Redirect string
	Keepalive                   bool
	// Script is a script element's source, and Sheet a link's
	// stylesheet, where the rest is a fetch. A module script is a Script
	// that says its Mode: asked for as a fetch is, and listed as a script.
	Script bool
	Sheet  bool
	// Font is the file of a font that a script made.
	Font bool
	// Source is the address of the script that asked through fetch or
	// XMLHttpRequest and Line where in it, "" and 0 when unknown.
	Source string
	Line   int
	// Sending is told how much of Body has gone, and Reading an answer before it is whole, its
	// headers first: from any goroutine, nil when nothing listens. What Reading is given is not
	// written to again.
	Sending func(sent int64)
	Reading func(head Response, read []byte)
	// Integrity is the hashes one of which the answer has to have, "" for any answer.
	Integrity string
	// Allow, when set, is asked of every address of the request, the first and those it is redirected to,
	// before anything is sent there: its error ends the request. It may be called from any goroutine.
	Allow func(to *url.URL) error
}

// Response is what came of a Request: Err is why nothing did.
type Response struct {
	Status     int
	StatusText string
	// Address is where the answer came from, after its redirects.
	Address string
	Header  map[string]string
	// Text is the source of a script or a sheet, decoded, and Body what
	// a fetch was answered, as it came: a script reads its bytes, and
	// decodes them when it asks for text. A fetch answered a Text and
	// no Body reads that text's UTF-8.
	Text string
	Body []byte
	// Kind is what the script may see of a fetch's answer, a Response's
	// type: "basic", "cors", "opaque" or "opaqueredirect". An answer
	// that says none is read as a browser reads a fetch that says
	// nothing of its mode: another origin's only when it shares it.
	Kind string
	// Redirected is whether the answer is of another address than the
	// one asked for.
	Redirected bool
	// Err is why there is no answer; a *fetch.BlockedError is a request, or
	// its answer, kept from the script.
	Err error
}

// Storage is one area of a site's storage.
type Storage interface {
	Get(key string) (string, bool)
	Set(key, value string)
	Remove(key string)
	Clear()
	Keys() []string
}

// Cookies are the browser's cookies as a page's scripts see them:
// what document.cookie reads, the cookie it is given, and whether any
// is kept.
type Cookies interface {
	Get() string
	Set(cookie string)
	Enabled() bool
}

// Host is what a Runtime asks of the browser around the page. Every
// function is optional: without one, what scripts ask of it does
// nothing.
type Host struct {
	// Console is told each line of the console.
	Console func(Message)
	// Ask shows the user a question a script asks and reports whether
	// it did: the script then waits for Answer (asking.go).
	Ask func(Question) bool
	// Hold is shared by the documents of one tab: while a script of one
	// waits for an answer, no script of another runs.
	Hold *Hold
	// Slow, when set, has a script that runs long go on while the
	// frames do, in place of being stopped at Budget: it is told, once
	// the script has run for Patience's Notice, that the user is to be
	// asked whether to wait for it (Wait) or to stop it (Stop). It
	// takes a Host with an Ask, whose scripts run beside the frame.
	Slow     func(ran time.Duration)
	Patience Patience
	// Slice is how long of each frame the page's scripts are given
	// before the rest waits for the next: its timers, its databases'
	// tasks, and what a late script asks. Eight milliseconds when zero.
	Slice time.Duration
	// Memory is how many bytes the page's scripts may use before they
	// are stopped, script.DefaultMemory when zero.
	Memory uint64
	// Cleared is told the console was cleared by a script.
	Cleared func()
	// Stopped is told that a script was stopped, and that a timer went with it.
	Stopped func(what string)
	// Navigate opens address in the page's tab, in place of the page in
	// its history when replace is set, and Reload fetches the page again.
	Navigate func(address string, replace bool)
	Reload   func()
	// Refill gives the page's fields what was left in them, where the reader came back to the
	// page: it is called once the page heard of its load, and before pageshow.
	Refill func()
	// Post sends the page's tab where a form goes with a POST.
	Post func(sent web.Submission)
	// Aimed opens where a form a script sent goes in a window of its own
	// when its target asks for one, and reports whether it did; with
	// none, every form goes in the page's tab.
	Aimed func(sent web.Submission) bool
	// Moved says the page is at another address without having left:
	// how is "push" or "replace", and place whether only a place in the page was asked for,
	// and not a state (history.pushState). Travel goes that many steps through
	// the tab's history, and Steps is how many it holds.
	Moved  func(how, address string, place bool)
	Travel func(delta int)
	Steps  func() int
	// Fetch asks for a request off the frame; done may be called from
	// any goroutine, once. What it returns stops the request. A fetch,
	// one that is neither a Script nor a Sheet, is the host's to make by
	// the rules of the web (fetch.Client's Script), and to say the Kind of.
	Fetch func(r Request, done func(Response)) (cancel func())
	// Storage is an area of the page's site: "local" or "session".
	Storage func(area string) Storage
	// Cookies are the page's cookies; without them, they last as long
	// as the page.
	Cookies Cookies
	// Viewport is the size of the page's view.
	Viewport func() (width, height float32)
	// Unseen, when set, reports whether the page's view is not laid out,
	// a hidden frame's: Viewport is then no size it was given.
	Unseen func() bool
	// Held is where a frame's document is shown, for what comes in view
	// of it; without it the page is its tab's.
	Held func() *Holder
	// Keeps, when set, reports whether a key pressed is the browser's alone: the page hears
	// nothing of it.
	Keeps func(e ui.Event) bool
	// Hears, when set, reports whether the page hears the keys pressed
	// in the window: the last press was in it and nothing is over it.
	Hears func() bool
	// Save, when set, saves what is at address under name, "" for none: a
	// link with a download attribute that a script clicked.
	Save func(address, name string)
	// Elsewhere, when set, reports whether the keys held open a link in
	// another tab or window: one of a javascript: address then runs
	// nothing.
	Elsewhere func() bool
	// Standing, when set, gives what runs a link's code later with the
	// right the page has now: a click of the reader's lends it to that
	// one run.
	Standing func() func(run func())
	// Titled is told the title a script gave the page.
	Titled func(title string)
	// Wake, when set, is called from any goroutine when something landed
	// for the next frame, an answer or a message: a host whose frames
	// come on demand asks for that frame.
	Wake func()
	// Navigator is what navigator says of light and of its machine, and
	// Window the window around the page's view, which the window's own
	// sizes are read from (navigator.go).
	Navigator Navigator
	Window    func() Window
	// Screen is the size of the screen that window is on, in points, for
	// screen and the media queries: known, where Window asks the system.
	Screen func() geom.Vec2
	// Ratio is how many pixels a px of the page is drawn with, 1 when nil.
	// It is read many times a frame, where Window asks the system for the
	// window's place.
	Ratio func() float32
	// Budget is how long one script may run, script.DefaultBudget when 0.
	Budget time.Duration
	// Origin is the origin of the page's document as the browser holds
	// it, that of its address without it. Sandboxed is what its frame
	// keeps it from, and Windows the other windows of its tab
	// (windows.go).
	Origin    func() string
	Sandboxed Sandboxed
	Windows   Windows
	// Kin are the documents the page's shares its engine with, nil for
	// none, and Self the number its own window has among Windows for
	// the others (kin.go).
	Kin  *Kin
	Self int
	// Broadcast gives a message of a BroadcastChannel of that name to
	// the other documents of the page's origin; nil reaches none.
	// Loading reports whether a frame of the page is still on its way:
	// the window hears load once none is.
	Broadcast func(name string, message Posted)
	Loading   func() bool
	// Objects keeps what scripts give an address by createObjectURL; nil
	// keeps nothing.
	Objects Objects
	// Bases is the IndexedDB databases of the page's site, asked for
	// when a script first uses them; without them, they last as long
	// as the page.
	Bases func() *idb.Site
	// Allows reports whether the page's document may use a feature of
	// the Permissions Policy by the frames it is in (FeatureTranslator,
	// FeatureDetector); without it, it may use every one, as a tab's
	// page.
	Allows func(feature string) bool
	// Translates reports whether the language model on this device
	// translates for the page from one language into another now, and
	// Detects whether it names the language of a text among those
	// expected, any for none: never while it is off, not ready, or that
	// API is switched off (translator.go). Assist asks it off the frame:
	// each piece of a translation is given to piece as it comes, and
	// done is told the languages named, best first, or why it failed;
	// both may be called from any goroutine, and what it returns stops
	// it. InputQuota is the most characters one ask holds.
	Translates func(from, into string) bool
	Detects    func(expected []string) bool
	Assist     func(asked Asked, piece func(string), done func(languages []string, err error)) (stop func())
	InputQuota int
	// Notifications are the system's notifications the page's scripts
	// show (notifications.go); without them, the page may show none.
	Notifications *Notifications
}

// Runtime is one page's scripts and what they see of the page.
type Runtime struct {
	// nextTimer is when, on the page's clock, the next timer or frame
	// callback is due, -1 for none (tick in js/40-window.js).
	nextTimer float64
	ctx       script.Context
	entry     script.Function
	host      Host
	page      *web.Page
	doc       *ui.Document
	tree      *web.Tree
	ops       map[string]op
	began     time.Time
	// scripted is how long its scripts held the engine (ScriptTime), and
	// noting what each entry into it was while profiled (Entries).
	scripted time.Duration
	noting   noting
	// animations are those scripts run (animations.go).
	animations animations

	// press is the pointer held down in the page, nil while it is up
	// (press.go).
	press *press
	// keysDown are the keys the scripts heard go down and not come up, and editing what the last
	// changes (keys.go). keysStopped are those the scripts prevented as they last went down.
	keysDown    map[device.Key]stroke
	keysStopped map[device.Key]bool
	editing     edit
	// carried is set as the page's script takes a click on itself (press.go).
	carried bool
	// capture is the element the pointer was given to (capture.go).
	capture capture
	// hovered is what the page last heard the pointer is over, innermost
	// first (hover.go).
	hovered []*ui.Node
	// toldOver is what it was told since, which a script that waits for
	// an answer has it hear later.
	toldOver []*ui.Node
	// pointing is what the pointer does while the page is told of it
	// (press.go).
	pointing pointing
	// moves is what the page hears of its view (viewmoves.go).
	moves viewMoves
	// watches are what the page's observers watch (watches.go).
	watches watches
	// listed are the media queries the page listens to (media.go).
	listed mediaWatches

	handles
	// strayTitle is the title of a document whose head has none (titleElement).
	strayTitle strayTitle
	// selectors are the selectors read so far.
	selectors map[string]selectors
	// validity is what the page last said of its controls' values.
	validity validity
	// here is the address the page moved to without leaving, "" while
	// it is where it was read from.
	here string
	// waiting are the scripts to run at the next frame.
	waiting []func()
	// loaded are the page's modules, later the scripts that wait their
	// turn once the page is read, and racing how many modules run as
	// soon as they came and have not yet (modules.go). arrivedAlready take
	// the late scripts that were there as the page's scripts began.
	loaded         moduleMap
	later          []*turn
	racing         int
	arrivedAlready []func()
	// toldParsed is whether the page was told that it was read.
	toldParsed bool
	// scripts are the script elements scripts put in the page (scripts.go).
	scripts scriptsOf
	// state is how far the page is in its load, starting while its
	// scripts are found and proceeding while those in turn run.
	state                int
	starting, proceeding bool
	importing            importing
	// landed is what ended off the frame, for the next one to run.
	landed struct {
		sync.Mutex
		list []func()
	}
	// requests are the fetches on their way, by the number scripts know
	// each by, and kept those of them that go on once the page is left.
	requests map[int]func()
	kept     map[int]bool
	// answering is the body of the answer a script is being told of.
	answering []byte
	// posted are the bytes of the message the page is being told of,
	// and airing how many messages of BroadcastChannels wait for it.
	posted []byte
	airing atomic.Int64
	// cookies are what document.cookie reads and sets (jar), and stores
	// the storage areas the browser has none for.
	cookies Cookies
	stores  map[string]Storage
	// sheets are the page's stylesheets as scripts change them
	// (sheets.go).
	sheets sheets
	// fonts is what scripts were last told of the page's fonts (fonts.go).
	fonts fontWatch
	// faces are the fonts scripts made (fontfaces.go).
	faces madeFonts
	// showing is whether the page's load waits only for a picture or a
	// font to show (proceed).
	showing bool
	// permission is what the page's scripts were last told of their
	// notifications (notifications.go).
	permission string
	// savedBy is the act of the reader by which a script last saved a file
	// (events.go).
	savedBy float64
	// modals are the dialogs shown modal, the last opened last (dialogs.go).
	modals []*webdom.Node
	// images are the imgs not yet told of their picture (images.go).
	images []*webdom.Node
	// players are the audio and video that entered the page and were not told so yet (js/48-media.js).
	players []*webdom.Node
	// loadedEmpty are the iframes told they loaded as they were put in
	// the page (emptyframes.go).
	loadedEmpty map[*ui.Node]bool
	// heldForms are the forms scripts sent as their button was clicked.
	heldForms map[*ui.Node]web.Submission
	// focused is the element that had the focus at the last frame.
	focused *ui.Node
	// focusing is the element a script gave the focus to that ui has not
	// drawn yet, and so gives it to later.
	focusing *ui.Node
	sweepAt  time.Time
	pace     sweepPace
	// activation is the click a script was told of last (events.go).
	activation activation
	// byKey is what a key clicked last, until ui acts on that key
	// (keyclicks.go).
	byKey *ui.Node
	// spaced is what Space went down on, until it comes up (keyclicks.go).
	spaced *ui.Node
	// spaceLeft is what Space went down on where a script prevented it, until it comes up.
	spaceLeft *ui.Node
	// askers are the scripts that ran, by their address, as the policy let them in (policy.go).
	askers map[string]policy.Script
	// timersHeld is why a timer given a text is not set, nil where it is, and textSaid and wasmSaid are what
	// the engine was last told of text and of WebAssembly (holdText).
	timersHeld         error
	textSaid, wasmSaid string
	// breaking is the textarea whose line ui breaks for an Enter scripts
	// let be, until the input it makes is told to them.
	breaking *ui.Node
	// bases is the page's use of its site's databases (indexeddb.go),
	// and assisting what it asked of the model (translator.go).
	bases     bases
	assisting assisting
	closed    bool
	// asking is how the scripts wait for an answer (asking.go), and
	// leaving a Runtime closed while a script of its kin held its engine.
	asking  parking
	leaving bool
	// asked is the operation a script asks now, for the kin that keeps
	// its node to do, and forKin whether r does one for a kin
	// (adoption.go).
	asked  string
	forKin bool
}

// New makes the Runtime of page, loaded with its scripts (web.Loader's
// Scripts), in a new context of the engine. Nothing runs until Start.
func New(page *web.Page, host Host) (*Runtime, error) {
	if page.Tree == nil || page.Tree.Document() == nil {
		return nil, errors.New("the page was not loaded for scripts to run")
	}
	r := &Runtime{
		page: page, doc: page.Tree.Document(), tree: page.Tree, began: clock.Now(),
		handles: newHandles(host.Kin.numbers()), selectors: map[string]selectors{}, stores: map[string]Storage{},
		requests: map[int]func(){}, kept: map[int]bool{}, loaded: newModuleMap(),
		keysDown: make(map[device.Key]stroke), keysStopped: make(map[device.Key]bool),
	}
	r.asking.handover = host.Kin.handover()
	r.host = r.framed(host)
	r.startCount()
	r.ops = r.table()
	// placing answers an insertion's two questions in one call (tree.go).
	r.ops["placing"] = r.of(r.placing)
	r.sheets = newSheets()
	r.sheetOps()
	r.fontOps()
	r.faceOps()
	r.ownFontOps()
	r.geometryOps()
	r.animationOps()
	r.dialogOps()
	r.popoverOps()
	r.imageOps()
	r.notificationOps()
	r.seedSheets()
	ctx, err := r.engine(r.patient(script.Options{
		Budget:   host.Budget,
		Memory:   host.Memory,
		Rejected: r.rejected,
		Import:   r.imported,
		Resolve:  r.specified,
		Kin:      host.Kin.name(),
		Beside:   host.Kin.beside(),
	}))
	if err != nil {
		return nil, err
	}
	r.ctx = ctx
	r.ctx.Unbounded(func() { err = r.install() })
	if err == nil {
		err = host.Kin.join(r)
	}
	if err != nil {
		ctx.Close()
		return nil, err
	}
	page.Tree.Activate, page.Tree.Heard, page.Tree.Submit, page.Tree.Break = r.activate, r.heard, r.submit, r.breakLine
	page.Tree.Pressed, page.Tree.Released = r.pressed, r.released
	page.Tree.Selected, page.Tree.Written = r.selectionMoved, r.uiWrote
	return r, nil
}

// install runs light's own script, which gives the page its globals.
func (r *Runtime) install() error {
	if err := r.ctx.Bind("__light", r.call); err != nil {
		return err
	}
	files, err := sources.ReadDir("js")
	if err != nil {
		return err
	}
	var source strings.Builder
	source.WriteString("(function (handed) {\n\"use strict\";\n")
	for _, file := range files {
		text, failed := sources.ReadFile("js/" + file.Name())
		if failed != nil {
			return failed
		}
		source.Write(text)
		source.WriteByte('\n')
	}
	source.WriteString("})")
	made, err := r.ctx.Run(source.String(), origin)
	if err != nil {
		return fmt.Errorf("light's own script: %w", err)
	}
	makes, ok := made.(script.Function)
	if !ok {
		return errors.New("light's own script gave no function")
	}
	defer makes.Release()
	shared, err := r.host.Kin.shared()
	if err != nil {
		return err
	}
	var given any
	if shared != nil {
		given = shared
		defer shared.Release()
	}
	entry, err := makes.Call(given)
	if err != nil {
		return fmt.Errorf("light's own script: %w", err)
	}
	fn, ok := entry.(script.Function)
	if !ok {
		return errors.New("light's own script gave no function")
	}
	r.entry = fn
	r.ctx.Tells(fn)

	return nil
}

// call is the one function scripts reach light by: an operation by its
// name, and its arguments.
func (r *Runtime) call(args []any) (any, error) {
	if len(args) == 0 {
		return nil, errors.New("light: no operation named")
	}
	name, _ := args[0].(string)
	do, known := r.ops[name]
	if !known {
		return nil, fmt.Errorf("light: no operation %q", name)
	}
	r.sheets.asked(name)
	r.asked = name
	return do(arguments(args[1:]))
}

// Start runs the page's scripts in their order, then tells the page it
// is ready and loaded: at once, unless the sheets wait for those they
// import or a module for what it does, which the frames to come bring.
func (r *Runtime) Start() {
	if !r.waitForImports() {
		r.whenFree(r.start)
	}
}

func (r *Runtime) start() {
	r.starting = true
	r.watchImagesIn(r.tree.Root())
	prepared := r.parsedScripts()
	for _, s := range r.page.Scripts {
		if s.Node != nil && prepared[s.Node] {
			r.neverRuns(s.Node)
		}
	}
	r.enter("declareShadows")
	r.enter("cameOpen")

	links := r.writtenLinks()
	for _, s := range r.page.Scripts {
		r.holdText(s.Policy)
		switch {
		case s.Node != nil && !prepared[s.Node]:
		case r.lost(s):
		case s.ImportMap:
			r.mapImports(s.Source)
		case s.Module:
			r.begin(s)
		case s.Deferred:
			r.beginLate(s)
		default:
			r.ranFrom(s.Source, s.Address, s.Node)
		}
		r.tellLinks(links[s.Node])
	}
	r.holdText(r.page.Policy)
	r.tellLinks(links[nil])
	r.preload()
	r.syncSheets()
	r.runArrived()
	r.starting = false
	r.proceed()
}

// runArrived takes the late scripts that were there as the page's scripts began.
func (r *Runtime) runArrived() {
	arrived := r.arrivedAlready
	r.arrivedAlready = nil
	for _, take := range arrived {
		if r.closed {
			return
		}
		take()
	}
}

// ranFrom runs a script the page names, then tells its element it
// loaded when its text came from elsewhere.
func (r *Runtime) ranFrom(source, address string, element *webdom.Node) {
	r.asksAs(address, r.letBy(element, true))
	r.run(source, address, element)
	r.arrived(element, "load")
}

// arrived fires load or error at the element of a script that has a src.
func (r *Runtime) arrived(element *webdom.Node, kind string) {
	if element == nil || r.closed {
		return
	}
	if _, external := attribute(element, "src"); external {
		r.fire(element, kind, nil)
	}
}

// run runs one script as its element's.
func (r *Runtime) run(source, address string, element *webdom.Node) {
	if r.closed {
		return
	}
	outer := r.scripts.running
	r.scripts.running = element
	r.enter("script", r.ref(element), false)
	_, err := r.ctx.Run(source, address)
	r.failed(err)
	r.scripts.running = outer
	r.enter("script", r.ref(outer), true)
}

// enter calls light's own script, and reports what it throws.
func (r *Runtime) enter(call string, args ...any) any {
	if r.closed {
		return nil
	}
	defer r.noted(call)()
	value, err := r.entry.Call(append([]any{call}, args...)...)
	r.failed(err)
	return value
}

// failed tells the console of how a script ended, when it ended badly.
func (r *Runtime) failed(err error) {
	var thrown *script.Error
	switch {
	case err == nil || errors.Is(err, script.ErrClosed):
	case errors.As(err, &thrown):
		message := "Uncaught " + thrown.Message
		source, line, column := thrown.Source, thrown.Line, thrown.Column
		if source == "" {
			source, line, column = where(thrown.Stack)
		}
		if taken, _ := r.quietly("failed", message, source, line, column); taken != true {
			r.fault(message, source, line, thrown.Stack)
		}
	default:
		r.say("error", err.Error(), "")
		if errors.Is(err, script.ErrInterrupted) {
			r.stopped(err.Error())
		}
	}
}

func (r *Runtime) stopped(what string) {
	if r.host.Stopped != nil {
		r.host.Stopped(what)
	}
}

// quietly calls light's own script without reporting what it throws.
func (r *Runtime) quietly(call string, args ...any) (any, error) {
	if r.closed {
		return nil, script.ErrClosed
	}
	return r.entry.Call(append([]any{call}, args...)...)
}

// rejected tells the console of a promise rejected with no handler.
func (r *Runtime) rejected(err *script.Error) {
	source, line, _ := where(err.Stack)
	r.fault(err.Message, source, line, err.Stack)
}

func (r *Runtime) say(level, text, source string) {
	r.tell(Message{Level: level, Text: text, Source: source})
}

// fault tells the console of an exception nothing caught, with the
// calls that led to it when stack says more than where it is from.
func (r *Runtime) fault(text, source string, line int, stack string) {
	r.tell(Message{Level: "error", Text: text, Source: source, Line: line, Stack: nested(stack)})
}

// tell tells the console of a line, said now.
func (r *Runtime) tell(m Message) {
	if r.host.Console != nil {
		m.At = instant.Now()
		r.host.Console(m)
	}
}

// Frame runs what the page's scripts left for this frame: the scripts
// they added, the answers that landed, the timers that are due and the
// frame callbacks. It reports whether anything is left to run later.
func (r *Runtime) Frame() bool {
	more := true
	r.slice()
	r.free(func() { more = r.frame() })
	return more
}

func (r *Runtime) frame() bool {
	if r.closed {
		return false
	}
	if r.importing.waits && !r.importsCame() {
		return true
	}
	r.activation = activation{}
	r.editing = edit{}
	r.watches.told = false
	changed := r.sheets.changes != r.watches.changes
	r.sheets.changes++
	began := r.sheets.changes
	r.takeFonts()
	waiting := r.waiting
	r.waiting = nil
	r.breaking = nil
	for _, run := range waiting {
		run()
	}
	for _, land := range r.take() {
		land()
	}
	r.watchFocus()
	r.watchTitle()
	r.tellImages()
	r.meetPlayers()
	if r.state == interactive {
		r.proceed()
	}
	r.tellView()
	r.tellMedia()
	r.enter("tick", r.now(), float64(r.host.slice().Milliseconds()))
	r.tellWatches(changed || r.sheets.changes != began)
	if time.Now().After(r.sweepAt) {
		r.sweep()
	}
	r.weigh()
	if r.repaged() {
		r.syncSheets()
	}
	r.watchFonts()
	r.watchPermission()
	r.nextTimer = r.nextDue()

	return r.fonts.waited || r.nextTimer >= 0 || len(r.waiting) > 0 || len(r.requests) > 0 || r.sheets.loading > 0 ||
		len(r.later) > 0 || r.racing > 0 || r.assisting.running != 0
}

// nextDue is when, on the page's clock, the next timer or frame callback is due, below 0 for none.
func (r *Runtime) nextDue() float64 {
	due, err := r.quietly("nextDue")
	next, said := due.(float64)
	if err != nil || !said {
		return -1
	}

	return next
}

// Next says when the page's scripts need their next frame, for a host
// whose frames come on demand: now, for work left to this frame's
// budget or waiting on the frame (a frame callback, a timer due, a
// callback, a font); else at the next timer's time, zero for none. A
// request, a sheet or a script under way asks nothing: its answer wakes the host
// as it lands (Host.Wake). The time is one of time.Now, which the host
// waits by, not of the page's own clock. While the page's load waits for
// a picture or a font, a frame is asked every showingEvery: one that
// lands as the page is drawn is seen by the frame after, which nothing
// else asks for.
func (r *Runtime) Next() (bool, time.Time) {
	if r.closed {
		return false, time.Time{}
	}
	pending := r.fonts.waited || len(r.waiting) > 0 || r.assisting.running != 0
	if pending {
		return true, time.Time{}
	}
	if r.nextTimer >= 0 && r.nextTimer <= r.now() {
		return true, time.Time{}
	}

	var look time.Time
	if r.importing.waits || (r.showing && r.state == interactive) {
		look = time.Now().Add(showingEvery)
	}
	if r.nextTimer < 0 {
		return false, look
	}
	left := readAt(r.nextTimer) - clock.Since(r.began)

	timer := time.Now().Add(left)
	if !look.IsZero() && look.Before(timer) {
		return false, look
	}
	return false, timer
}

// showingEvery is how often a page whose load waits for a picture or a
// font looks whether it shows.
const showingEvery = 50 * time.Millisecond

// take is what landed since the last frame.
func (r *Runtime) take() []func() {
	r.landed.Lock()
	defer r.landed.Unlock()
	list := r.landed.list
	r.landed.list = nil
	return list
}

// land leaves fn for the next frame, from any goroutine, and wakes the
// host for that frame.
func (r *Runtime) land(fn func()) {
	r.landed.Lock()
	r.landed.list = append(r.landed.list, fn)
	wake := r.host.Wake
	r.landed.Unlock()

	if wake != nil {
		wake()
	}
}

// Evaluate runs source as the console's line does, and gives its value
// as the console prints it.
func (r *Runtime) Evaluate(source string) (string, error) {
	text, err := "", r.refusal()
	if r.free(func() { text, err = r.evaluated(source) }); r.asking.late {
		return "", ErrBusy
	}
	return text, err
}

func (r *Runtime) evaluated(source string) (string, error) {
	value, err := r.line(source)
	var thrown *script.Error
	if errors.As(err, &thrown) {
		return "", errors.New("Uncaught " + thrown.Message)
	}
	if err != nil {
		return "", err
	}
	text, _ := value.(string)
	return text, nil
}

// lineBegins are the words a line may begin with for a let or a const, which is then a var, so that the next
// line may say it again.
var lineBegins = regexp.MustCompile(`^\s*(?:let|const)\s`)

// line runs source in the page, which its policy does not hold, and is its value as the console prints it. An
// eval in it is held, as in Chrome.
func (r *Runtime) line(source string) (any, error) {
	if r.closed {
		return nil, script.ErrClosed
	}

	return r.ctx.Line(lineBegins.ReplaceAllString(source, "var "), r.entry, "typed")
}

// Arrived tells the page its tab is at another address of it: back at
// one it pushed, or at a place in it.
func (r *Runtime) Arrived(address string) {
	r.whenFree(func() {
		r.here = address
		r.enter("arrived", address)
	})
}

// Nodes is how many nodes of the page scripts hold a number for.
func (r *Runtime) Nodes() int { return len(r.nodes) }

// Sweep forgets now the nodes scripts let go of.
func (r *Runtime) Sweep() { r.whenFree(r.sweep) }

// Close stops the page's scripts for good and frees their context.
func (r *Runtime) Close() {
	if r.closed {
		return
	}
	if r.halt(); r.heldByKin() {
		if !r.leaving {
			r.leaving = true
			r.asking.closing = append(r.asking.closing, r.Close)
		}
		return
	}
	r.closed = true
	r.unanswered()
	r.host.Kin.leave(r)
	for id, cancel := range r.requests {
		if !r.kept[id] {
			cancel()
		}
	}
	r.unbased()
	r.unassisted()
	r.page.LetGo()
	if r.host.Objects != nil {
		r.host.Objects.Forget()
	}
	r.tree.Activate, r.tree.Heard, r.tree.Submit, r.tree.Break = nil, nil, nil, nil
	r.tree.Pressed, r.tree.Released = nil, nil
	r.tree.Written = nil
	r.entry.Release()
	r.ctx.Close()
	r.handles = newHandles(nil)
	r.requests, r.kept, r.waiting, r.later, r.loaded = nil, nil, nil, nil, moduleMap{}
}

// Closed reports whether the Runtime was closed: at once for the
// browser, though its engine goes only when a script of its kin that
// waits for an answer no longer holds it.
func (r *Runtime) Closed() bool { return r.closed || r.leaving }

// now is the time since the page began in milliseconds, as fine as
// scripts are told it.
func (r *Runtime) now() float64 {
	return pageTime(clock.Since(r.began))
}

// ownPlace reports whether a line of a stack is light's own: of its script, or of a text it had the engine
// turn into code, the Console's line and the code of an on… attribute, which no script called.
func ownPlace(line string) bool {
	return strings.Contains(line, origin) || strings.Contains(line, "(unknown source), <anonymous>")
}

// where reads the first place of a stack that is not light's own: its
// script's address, line and column.
func where(stack string) (string, int, int) {
	for _, line := range strings.Split(stack, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "at ") || ownPlace(line) {
			continue
		}
		place := strings.TrimPrefix(line, "at ")
		if open := strings.LastIndex(place, "("); open >= 0 && strings.HasSuffix(place, ")") {
			place = place[open+1 : len(place)-1]
		}
		parts := strings.Split(place, ":")
		if len(parts) < 3 {
			continue
		}
		row, column := number(parts[len(parts)-2]), number(parts[len(parts)-1])
		if row == 0 {
			continue
		}
		return strings.Join(parts[:len(parts)-2], ":"), row, column
	}
	return "", 0, 0
}

// calls are the calls of a stack that are not light's own, a line
// each, the innermost first.
func calls(stack string) string {
	var kept []string
	for _, line := range strings.Split(stack, "\n") {
		call, found := strings.CutPrefix(strings.TrimSpace(line), "at ")
		if found && !ownPlace(call) && !strings.Contains(call, "<anonymous>") {
			kept = append(kept, call)
		}
	}
	return strings.Join(kept, "\n")
}

// nested are the calls of the stack of an exception, when it says more
// than where the exception is from.
func nested(stack string) string {
	if kept := calls(stack); strings.Contains(kept, "\n") {
		return kept
	}
	return ""
}

func number(text string) int {
	n := 0
	for _, c := range text {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}
