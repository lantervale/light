package dom

import (
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/lantervale/light/internal/policy"
	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/script"
)

// How a module script is fetched: with the cookies of the page's own
// origin alone, or with those of wherever it is.
const (
	sameOrigin = "same-origin"
	include    = "include"
)

// typeJSON is the type of a module that is a JSON text.
const typeJSON = "json"

// moduleKey names a module of the page: the address it is asked at,
// and its type, "" for a script.
type moduleKey struct{ address, kind string }

// moduleScript is a module of the page: one of its module map, or what
// a script element holds.
type moduleScript struct {
	key moduleKey
	// address is where it came from, after its redirects: what it
	// imports is read from there.
	address string
	module  script.Module
	// lost is one that was not fetched, and broken why one that was is
	// not run: its syntax, or an import that names no module.
	lost   bool
	broken error
	// needs are the modules it imports in its order, and named each by
	// what it calls it.
	needs   []moduleKey
	named   map[script.Import]moduleKey
	fetched bool
	waiting []func()
}

// moduleMap is the modules of a page, each fetched once.
type moduleMap struct {
	known map[moduleKey]*moduleScript
	of    map[script.Module]*moduleScript
	// names is what the page's import maps say.
	names importMap
	// inline counts the modules script elements hold, and asked the
	// requests made.
	inline, asked int
}

func newModuleMap() moduleMap {
	return moduleMap{known: map[moduleKey]*moduleScript{}, of: map[script.Module]*moduleScript{}}
}

// moduleElement is a module script element and the module it runs.
type moduleElement struct {
	element  *webdom.Node
	root     *moduleScript
	external bool
}

// turn is a script that waits for the page to be read, then for those
// before it: ready is whether it has all it runs.
type turn struct {
	ready bool
	run   func()
}

// How far the page is in its load.
const (
	reading = iota
	interactive
	complete
)

// begin has a module script element of the page fetched: one marked
// async runs as soon as it is, another in its turn.
func (r *Runtime) begin(s web.Script) {
	_, external := attribute(s.Node, "src")
	by := r.letBy(s.Node, true)
	if s.Async {
		r.racing++
		r.load(s.Node, s.Policy, by, s.Source, s.Address, external, func(e *moduleElement) {
			r.execute(e)
			r.racing--
			r.proceed()
		})
		return
	}
	next := &turn{}
	r.later = append(r.later, next)
	r.load(s.Node, s.Policy, by, s.Source, s.Address, external, func(e *moduleElement) {
		next.ready, next.run = true, func() { r.execute(e) }
		r.proceed()
	})
}

// beginLate has a classic script the page does not wait for run once it came:
// one marked async as soon as it did, another in its turn.
func (r *Runtime) beginLate(s web.Script) {
	if s.Async {
		r.racing++
		r.whenHere(s, func(here web.Script) {
			r.runLate(here)
			r.racing--
			r.proceed()
		})
		return
	}
	next := &turn{}
	r.later = append(r.later, next)
	r.whenHere(s, func(here web.Script) {
		next.ready, next.run = true, func() { r.runLate(here) }
		r.proceed()
	})
}

// whenHere gives s with its text: once the page's scripts in line ran for one
// that is here, else at the frame after it came.
func (r *Runtime) whenHere(s web.Script, then func(web.Script)) {
	coming := s.Coming
	if coming == nil || coming.Here() {
		if coming != nil {
			s = coming.Of(s)
		}
		r.arrivedAlready = append(r.arrivedAlready, func() { then(s) })
		return
	}
	go func() {
		<-coming.Done()
		r.land(func() { then(coming.Of(s)) })
	}()
}

// runLate runs a late script that came, or tells why it does not run.
func (r *Runtime) runLate(s web.Script) {
	if !r.lost(s) {
		r.ranFrom(s.Source, s.Address, s.Node)
	}
}

// lost reports whether the script s does not run, which its element and the
// console are then told.
func (r *Runtime) lost(s web.Script) bool {
	switch {
	case s.Refused != nil:
		r.refused(s.Refused, s.Address)
	case s.Skipped != "":
		r.say("warn", fmt.Sprintf("A script was not run: %s.", s.Skipped), s.Address)
	default:
		return false
	}
	r.arrived(s.Node, errorEvent)

	return true
}

// proceed runs the scripts whose turn has come, then tells the page it
// is ready, and loaded once the modules that run when they can have.
func (r *Runtime) proceed() {
	if r.closed || r.starting || r.proceeding {
		return
	}
	r.proceeding = true
	defer func() { r.proceeding = false }()
	if !r.toldParsed {
		r.toldParsed = true
		r.enter("parsed")
	}
	for len(r.later) > 0 && r.later[0].ready {
		next := r.later[0]
		r.later = r.later[1:]
		next.run()
		if r.closed {
			return
		}
	}
	if len(r.later) > 0 {
		return
	}
	if r.state == reading {
		r.state = interactive
		r.enter("ready", "interactive")
	}
	if r.state != interactive || r.racing != 0 || r.scripts.waited != 0 || r.sheets.loading > 0 ||
		(r.host.Loading != nil && r.host.Loading()) {
		return
	}

	r.showing = r.stillShowing()
	if r.showing {
		return
	}
	r.state = complete
	r.enter("ready", "complete")
}

// stillShowing lays the page out, which asks for the pictures and the
// fonts it shows, and reports whether one is still to show. A page without
// a box shows no text, and waits for no font.
func (r *Runtime) stillShowing() bool {
	r.layout()
	unseen := r.host.Unseen != nil && r.host.Unseen()

	return r.page.PicturesLoading() || !unseen && r.doc.FontsLoading() > 0
}

// load fetches what a module script element runs, its own text or what
// its src names, and every module that imports; then is called once
// all of it came, or could not.
func (r *Runtime) load(element *webdom.Node, held policy.List, by policy.Script, source, address string, external bool,
	then func(*moduleElement),
) {
	asking := moduleAsking{credentials: credentialsOf(element), held: held, by: by}
	e := &moduleElement{element: element, external: external}
	if !external {
		r.loaded.inline++
		e.root = &moduleScript{key: moduleKey{address: "inline:" + strconv.Itoa(r.loaded.inline)}, address: r.references(),
			fetched: true}
		r.asksAs(e.root.address, by)
		r.compile(e.root, source)
		r.graph(e.root, asking, func() { then(e) })
		return
	}
	asking.by.Integrity = r.integrityOf(element, address)
	if r.refusesAddress(address, asking.held, asking.by) {
		e.root = &moduleScript{key: moduleKey{address: address}, address: address, fetched: true, lost: true}
		then(e)
		return
	}
	r.module(moduleKey{address: address}, asking, func(m *moduleScript) {
		e.root = m
		r.graph(m, asking, func() { then(e) })
	})
}

// credentialsOf is how the modules of a script element or a link are
// fetched, by its crossorigin.
func credentialsOf(element *webdom.Node) string {
	if mode, _ := attribute(element, "crossorigin"); strings.EqualFold(strings.TrimSpace(mode), "use-credentials") {
		return include
	}
	return sameOrigin
}

// integrityOf is what the module at address is held to for the element that names it: what the element
// says, and what the page's import maps say for one that says nothing.
func (r *Runtime) integrityOf(element *webdom.Node, address string) string {
	if said, says := attribute(element, "integrity"); says {
		return said
	}
	return r.loaded.names.integrity[address]
}

// execute runs a module script element whose modules came: one whose
// module was not fetched is told so, and what a module throws or is
// refused for is the console's.
func (r *Runtime) execute(e *moduleElement) {
	if r.closed {
		return
	}
	lost, broken := r.verdict(e.root)
	switch {
	case lost:
		r.fire(e.element, errorEvent, nil)
		return
	case broken != nil:
		r.failed(broken)
	default:
		returned := false
		r.evaluate(e.root, func(err error) {
			if returned {
				r.waiting = append(r.waiting, func() { r.failed(err) })
				return
			}
			r.failed(err)
		})
		returned = true
	}
	if e.external {
		r.fire(e.element, "load", nil)
	}
}

// moduleAsking is how a module is asked for: with what credentials, and for
// what script, which held lets in. What a module imports is asked for as it was.
type moduleAsking struct {
	credentials string
	held        policy.List
	by          policy.Script
}

// module gives the module at key, fetched and read the first time it
// is asked for.
func (r *Runtime) module(key moduleKey, asking moduleAsking, then func(*moduleScript)) {
	if known := r.loaded.known[key]; known != nil {
		if known.fetched {
			then(known)
		} else {
			known.waiting = append(known.waiting, func() { then(known) })
		}
		return
	}
	m := &moduleScript{key: key, address: key.address}
	m.waiting = []func(){func() { then(m) }}
	r.loaded.known[key] = m
	r.fetchModule(key, asking, func(got moduleAnswer) {
		m.fetched, m.address = true, got.address
		if got.why != "" {
			m.lost = true
			r.tell(Message{Level: "error", Text: got.why, Source: key.address})
		} else {
			r.asksAs(m.address, asking.by)
			r.compile(m, got.source)
		}
		waiting := m.waiting
		m.waiting = nil
		for _, told := range waiting {
			told()
		}
	})
}

// compile reads the text of a module, and finds the modules it imports.
func (r *Runtime) compile(m *moduleScript, source string) {
	var err error
	if m.key.kind == typeJSON {
		m.module, err = r.ctx.JSON(source, m.address)
	} else {
		m.module, err = r.ctx.Module(source, m.address)
	}
	if err != nil {
		m.broken = err
		return
	}
	r.loaded.of[m.module] = m
	m.named = map[script.Import]moduleKey{}
	for _, what := range m.module.Imports() {
		key, failed := r.locate(what, m.address)
		if failed != nil {
			m.broken, m.needs = failed, nil
			return
		}
		m.named[what] = key
		m.needs = append(m.needs, key)
	}
}

// locate is the module an import of the module at from names.
func (r *Runtime) locate(what script.Import, from string) (moduleKey, error) {
	address, err := r.specified(from, what.Specifier)
	switch {
	case err != nil:
		return moduleKey{}, err
	case what.Type != "" && what.Type != typeJSON:
		return moduleKey{}, &script.Error{Message: `TypeError: light imports no module of the type "` + what.Type +
			`"`, Source: from}
	}
	return moduleKey{address: address, kind: what.Type}, nil
}

// specified is the address a specifier names in the module at from,
// by the page's import maps.
func (r *Runtime) specified(from, specifier string) (string, error) {
	base, err := url.Parse(from)
	if err != nil {
		return "", &script.Error{Message: "TypeError: " + from + " is no address", Source: from}
	}
	address, err := r.loaded.names.resolve(specifier, base)
	if err != nil {
		return "", &script.Error{Message: "TypeError: " + err.Error(), Source: from}
	}
	return address, nil
}

// mapImports reads an import map of the page.
func (r *Runtime) mapImports(text string) {
	base, err := url.Parse(r.references())
	if err != nil {
		return
	}
	refused, err := r.loaded.names.add(text, base)
	if err != nil {
		r.say("error", err.Error(), r.page.Address)
	}
	for _, why := range refused {
		r.say("warn", why, r.page.Address)
	}
}

// graph fetches every module root imports, and those they import; done
// is called once they all came or could not.
func (r *Runtime) graph(root *moduleScript, asking moduleAsking, done func()) {
	seen := map[moduleKey]bool{root.key: true}
	left := 1
	var came func(m *moduleScript)
	came = func(m *moduleScript) {
		for _, key := range m.needs {
			if !seen[key] {
				seen[key] = true
				left++
				asking.by.Integrity = r.loaded.names.integrity[key.address]
				r.module(key, asking, came)
			}
		}
		if left--; left == 0 {
			done()
		}
	}
	came(root)
}

// verdict is how the modules root needs came: whether one was not
// fetched, else why the first that is not read is not.
func (r *Runtime) verdict(root *moduleScript) (bool, error) {
	seen := map[*moduleScript]bool{}
	lost, broken := false, error(nil)
	var visit func(m *moduleScript)
	visit = func(m *moduleScript) {
		if m == nil || seen[m] {
			return
		}
		seen[m] = true
		switch {
		case m.lost:
			lost = true
		case m.broken != nil && broken == nil:
			broken = m.broken
		case m.broken == nil:
			for _, key := range m.needs {
				visit(r.loaded.known[key])
			}
		}
	}
	visit(root)
	return lost, broken
}

// evaluate links a module whose modules all came, and runs it.
func (r *Runtime) evaluate(root *moduleScript, done func(error)) {
	err := root.module.Link(func(from script.Module, what script.Import) (script.Module, error) {
		if m := r.loaded.of[from]; m != nil {
			if to := r.loaded.known[m.named[what]]; to != nil && to.module != nil {
				return to.module, nil
			}
		}
		return nil, errors.New("it was not fetched")
	})
	if err != nil {
		done(err)
		return
	}
	root.module.Run(done)
}

// imported answers an import() of the script or the module at from.
func (r *Runtime) imported(from string, what script.Import, done func(script.Module, error)) {
	if r.closed {
		return
	}
	key, err := r.locate(what, from)
	if err != nil {
		done(nil, err)
		return
	}
	lost := &script.Error{Message: "TypeError: Failed to fetch dynamically imported module: " + key.address}
	asking := moduleAsking{credentials: sameOrigin, held: r.page.Policy, by: r.askers[from]}
	asking.by.Integrity = r.loaded.names.integrity[key.address]
	r.module(key, asking, func(m *moduleScript) {
		r.graph(m, asking, func() {
			switch missing, broken := r.verdict(m); {
			case missing:
				done(nil, lost)
			case broken != nil:
				done(nil, broken)
			default:
				r.evaluate(m, func(err error) { done(m.module, err) })
			}
		})
	})
}

// preload fetches the modules the page's links say it will need.
func (r *Runtime) preload() {
	walk(r.tree.Root(), func(n *webdom.Node) bool {
		rel, _ := attribute(n, "rel")
		href, linked := attribute(n, "href")
		if !webdom.IsHTML(n, webdom.Link) || !linked || !strings.EqualFold(strings.TrimSpace(rel), "modulepreload") {
			return true
		}
		if address := r.resolve(href); address != "" {
			asking := moduleAsking{credentials: credentialsOf(n), held: r.page.Policy, by: r.letBy(n, true)}
			asking.by.Integrity = r.integrityOf(n, address)
			if !r.refusesAddress(address, asking.held, asking.by) {
				r.module(moduleKey{address: address}, asking, func(*moduleScript) {})
			}
		}
		return true
	})
}

// moduleAnswer is what asking for a module script came to: its text,
// where it came from after its redirects and its type, or why the page
// does not run it.
type moduleAnswer struct {
	source, address, media string
	why                    string
}

// fetchModule asks for the script of a module as a browser does: for
// the page's origin to read (CORS), with credentials: the host sends it
// as it sends a fetch, and says whether its origin shares the answer.
// It is the one place a module script is fetched and judged.
func (r *Runtime) fetchModule(key moduleKey, asking moduleAsking, done func(moduleAnswer)) {
	asked, err := url.Parse(key.address)
	if err == nil {
		if refused := asking.held.Address(asked, asking.by, false); refused != nil {
			done(moduleAnswer{address: key.address, why: refused.Error()})
			return
		}
	}
	_, embedded := web.Embedded(key.address)
	if !embedded && (err != nil || !web.Fetched(key.address) && originOf(asked) != r.origin()) {
		done(moduleAnswer{address: key.address,
			why: "Failed to load module script " + key.address + ": light fetches http:// and https:// addresses only."})
		return
	}
	r.loaded.asked--
	id := r.loaded.asked
	q := Request{Method: methodGet, Address: key.address, Script: true, Mode: string(fetch.ModeCORS),
		Credentials: asking.credentials, Integrity: asking.by.Integrity,
		Allow: letIn(asking.held, asking.by)}
	r.requests[id] = r.request(q, func(answer Response) {
		delete(r.requests, id)
		done(r.judge(key, answer))
	})
}

// judge is the answer to a module script's request as the page takes
// it: a failure, an answer of another origin that does not share it
// and one of another type than asked are all refused.
func (r *Runtime) judge(key moduleKey, answer Response) moduleAnswer {
	got := moduleAnswer{address: answer.Address}
	if got.address == "" {
		got.address = key.address
	}
	var blocked *fetch.BlockedError
	got.media, _, _ = mime.ParseMediaType(lowered(answer.Header)["content-type"])
	wanted := "JavaScript-or-Wasm"
	if key.kind == typeJSON {
		wanted = "JSON"
	}
	var refused *policy.RefusedError
	switch {
	case errors.As(answer.Err, &refused):
		got.why = refused.Error()
	case errors.As(answer.Err, &blocked):
		got.why = blocked.Console("script")
	case answer.Err != nil:
		got.why = "Failed to load module script " + key.address + ": " + answer.Err.Error() + "."
	case answer.Status < 200 || answer.Status > 299:
		got.why = "Failed to load module script " + key.address + ": the server answered " +
			strconv.Itoa(answer.Status) + " " + http.StatusText(answer.Status) + "."
	case !typed(key.kind, got.media):
		got.why = "Failed to load module script: Expected a " + wanted + " module script but the server responded " +
			`with a MIME type of "` + got.media + `". Strict MIME type checking is enforced for module scripts per ` +
			"HTML spec."
	default:
		got.source = moduleText(answer)
	}
	return got
}

// moduleText is the text of a module script's answer: its bytes read
// as UTF-8 whatever charset it says, without their byte order mark.
func moduleText(answer Response) string {
	if answer.Body == nil {
		return answer.Text
	}
	return strings.ToValidUTF8(strings.TrimPrefix(string(answer.Body), "\ufeff"), "\ufffd")
}

// typed reports whether media is a type a module of that kind is sent
// as: one of JavaScript's, or of JSON's.
func typed(kind, media string) bool {
	if kind == typeJSON {
		return media == "application/json" || media == "text/json" || strings.HasSuffix(media, "+json")
	}
	return web.JavaScriptType(media)
}
