package dom

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
)

// activation is the last click scripts were told of: what was clicked,
// whether a script prevented what the click does, and whether one
// held the form it submits. One of a pointer that was captured is the
// captor's alone: what is under it is not activated. focus is the element
// scripts left the focus on, and standing what runs a link's code with
// the right of the click.
type activation struct {
	target, focus             *ui.Node
	prevented, held, captured bool
	standing                  func(run func())
}

// Fire tells the page's scripts of an event at n, the window for nil:
// one of the types a browser fires, with what it carries (key, code,
// clientX…). It reports whether a script prevented what the event does.
func (r *Runtime) Fire(n *ui.Node, kind string, init map[string]any) bool {
	prevented := false
	r.whenFree(func() { prevented = r.fired(n, kind, init) })
	return prevented
}

func (r *Runtime) fired(n *ui.Node, kind string, init map[string]any) bool {
	if n == nil {
		return r.fire(nil, kind, init)
	}
	if of := r.nodeOf(n); of != nil {
		return r.fire(of, kind, init)
	}
	return false
}

// fire tells the page's scripts of an event at a node of the tree, the
// window for nil.
func (r *Runtime) fire(n *webdom.Node, kind string, init map[string]any) bool {
	var target any = "window"
	if n != nil {
		target = r.ref(n)
	}
	if init == nil {
		init = map[string]any{}
	}
	prevented, _ := r.enter("event", target, kind, init).(bool)
	return prevented
}

// Keys are the modifier keys held with a key or a click.
type Keys = web.Keys

// submitted is the form a click on n submits and the button of it that
// was pressed: n is in one that submits, nil otherwise.
func (r *Runtime) submitted(n *ui.Node) (*ui.Node, *ui.Node) {
	for at := n; at != nil; at = at.Parent() {
		if form := web.SubmittedBy(at); form != nil {
			return form, at
		}
	}
	return nil, nil
}

// byKeyboard is what a click made without the pointer carries.
func byKeyboard() map[string]any {
	return map[string]any{
		"detail":    0,
		"pointerId": -1,
	}
}

// by is what a submit event carries: the button that was pressed.
func (r *Runtime) by(submitter *ui.Node) map[string]any {
	if submitter == nil {
		return nil
	}
	return map[string]any{"submitter": r.refOf(submitter)}
}

// submit is asked to send a form whose submitter was activated. A
// click scripts were told of already sends it unless they prevented
// the click or the submit; anything else (the keyboard) is told to
// them first, at the next frame.
func (r *Runtime) submit(form, submitter *ui.Node) {
	if !r.asking.script && r.withheld() {
		r.asking.queued = append(r.asking.queued, func() { r.submit(form, submitter) })
		return
	}
	if r.closed {
		r.send(form, submitter)
		return
	}
	if r.takeKeyClick(submitter) {
		r.send(form, submitter)
		return
	}
	if clicked := r.activation; clicked.target != nil && inside(submitter, clicked.target) {
		if clicked.prevented || clicked.held {
			r.refocus(clicked.focus)
			return
		}
		r.send(form, submitter)
		return
	}
	if r.activation.captured {
		return
	}
	r.waiting = append(r.waiting, func() {
		if !r.Fire(submitter, "click", byKeyboard()) && !r.Fire(form, submit, r.by(submitter)) {
			r.send(form, submitter)
		}
	})
}

// refocus gives the focus back to n, nil for none: ui checks a form too, and
// gives it to the first field that is wrong, where scripts have the last word.
func (r *Runtime) refocus(n *ui.Node) {
	if n == nil {
		r.doc.Blur()
		return
	}

	r.doc.Focus(n)
}

// heard is what ui told a field's handlers, told to scripts at the
// next frame. A submit is Enter pressed in the field: scripts hear the
// key, then, unless they prevented it, the submit of the field's form
// when it has one.
func (r *Runtime) heard(field *ui.Node, event string, held Keys) {
	if event == input {
		r.choseByHand(field)
	}
	if event == input && r.breaking == field {
		r.breaking = nil
		r.waiting = append(r.waiting, func() {
			r.Fire(field, event, map[string]any{inputTypeField: insertLineBreak})
		})
		return
	}
	var carried map[string]any
	if event == input {
		carried = r.edited(field)
		if !r.typedIn(field) {
			carried = map[string]any{"plain": true} // no text of it changed
		}
	}
	r.waiting = append(r.waiting, func() {
		if event != submit {
			r.Fire(field, event, carried)
			return
		}
		if r.entersField(field, held) {
			return
		}
		form := dom.FormOf(field)
		if form == nil {
			r.Fire(field, submit, nil)
			return
		}
		pressed, sends := web.EnterSends(form)
		if !sends {
			return
		}
		if pressed != nil && r.Fire(pressed, "click", byKeyboard()) {
			return
		}
		if !r.Fire(form, submit, r.by(pressed)) {
			r.send(form, pressed)
		}
	})
}

// entersField tells the scripts of Enter in a field of one line, and reports whether they
// prevented what it does.
func (r *Runtime) entersField(field *ui.Node, held Keys) bool {
	typed := enter(held)
	typed["charCode"] = '\r'

	return r.Fire(field, "keydown", enter(held)) || r.Fire(field, "keypress", typed) ||
		r.Fire(field, "beforeinput", map[string]any{inputTypeField: insertLineBreak})
}

// selectionMoved is the page's selection changed, by the reader or by a
// script: scripts hear of what they do not know yet.
func (r *Runtime) selectionMoved() {
	r.waiting = append(r.waiting, func() { r.enter("selectionMoved") })
}

// breakLine is Enter pressed in a textarea, told to scripts before ui
// breaks its line, as a browser tells them: keydown, keypress, then
// beforeinput, each once no script prevented the one before. It reports
// whether one did.
func (r *Runtime) breakLine(field *ui.Node, held Keys) bool {
	prevented := false
	r.whenFree(func() {
		pressed := enter(held)
		pressed["charCode"] = '\r'
		prevented = r.fired(field, "keydown", enter(held)) || r.fired(field, "keypress", pressed) ||
			r.fired(field, "beforeinput", map[string]any{inputTypeField: insertLineBreak})
	})
	if !prevented {
		r.breaking = field
	}
	return prevented
}

// insertLineBreak is the inputType of a line Enter breaks.
const insertLineBreak = "insertLineBreak"

// keyField and codeField name a key, and where it is on the keyboard, in
// what a key event carries.
const (
	keyField  = "key"
	codeField = "code"
	// inputTypeField names what a beforeinput or an input changes.
	inputTypeField = "inputType"
)

// enter is what the events of Enter carry, with the keys held.
func enter(held Keys) map[string]any {
	return with(held, map[string]any{keyField: enterKey, codeField: enterKey})
}

// with is init with the keys held.
func with(held Keys, init map[string]any) map[string]any {
	if held.Repeat {
		init["repeat"] = true
	}
	init["ctrlKey"], init["shiftKey"], init["altKey"], init["metaKey"] = held.Ctrl, held.Shift, held.Alt, held.Meta
	return init
}

// Key tells scripts, at the next frame, of a key pressed and released
// with the keys held while the page had the keyboard: it goes to the
// element that has the focus, the body with none.
func (r *Runtime) Key(key, code string, held Keys) {
	if key == spaceKey && r.clicksAt(r.holder(), held) {
		return
	}
	r.waiting = append(r.waiting, func() { r.keyed(key, code, held) })
}

// keyed tells the scripts of the key pressed and released, on the
// focused element, else the body, and reports whether they prevented
// the keydown.
func (r *Runtime) keyed(key, code string, held Keys) bool {
	target := r.holder()
	if target == nil {
		target = r.doc.Body()
	}
	init := with(held, map[string]any{keyField: key, codeField: code})
	prevented := r.Fire(target, "keydown", init)
	r.Fire(target, "keyup", init)
	return prevented
}

// activate is asked to follow a link that was activated. A click
// scripts were told of already follows it unless they prevented it;
// anything else (the keyboard) is told to them first, at the next
// frame.
func (r *Runtime) activate(a *ui.Node, follow func()) {
	r.follows(a, r.following(a, follow))
}

func (r *Runtime) follows(a *ui.Node, follow func()) {
	if !r.asking.script && r.withheld() {
		r.asking.queued = append(r.asking.queued, func() { r.follows(a, follow) })
		return
	}
	if r.closed {
		follow()
		return
	}
	if r.takeKeyClick(a) {
		follow()
		return
	}
	if clicked := r.activation; clicked.target != nil && inside(a, clicked.target) {
		if !clicked.prevented {
			follow()
		}
		return
	}
	if r.activation.captured {
		return
	}
	r.waiting = append(r.waiting, func() {
		if !r.Fire(a, "click", byKeyboard()) {
			follow()
		}
	})
}

// activated is what a click made by a script does: a link is followed,
// its code run, or what it leads to saved.
func (r *Runtime) activated(n *ui.Node, a arguments) (any, error) {
	if r.tagOf(n) != "a" {
		return nothing()
	}

	href, _ := n.Attr("href")
	if code, holds := web.CodeIn(href); holds {
		if r.sends("", false) {
			r.runLink(n, code, r.standing())
		}
		return nothing()
	}

	to := r.resolve(href)
	if name, saves := n.Attr("download"); saves {
		if to == "" || strings.HasPrefix(href, "#") {
			return nothing()
		}
		by := web.Saver{
			Base:        r.page.Base,
			Opaque:      r.host.Sandboxed.Opaque,
			NoDownloads: r.host.Sandboxed.NoDownloads,
		}
		if by.Saves(to) {
			r.save(to, name, a.number(1))
			return nothing()
		}
	}

	if r.host.Navigate == nil {
		return nothing()
	}
	if to != "" && strings.HasSuffix(strings.TrimSpace(href), "#") {
		to += "#"
	}
	if to != "" && r.sends(to, false) {
		r.host.Navigate(to, false)
	}
	return nothing()
}

// save saves what a link that a script clicked leads to. acted is which
// act of the reader's was the last, below 0 when it is too long ago: each has
// a script save one file, until light can ask (light#536).
func (r *Runtime) save(address, name string, acted float64) {
	if r.host.Save == nil {
		return
	}

	why := ""
	switch {
	case acted < 0:
		why = "a script may save a file only in the 5 seconds after a click or a key of yours"
	case acted == r.savedBy:
		why = "a script may save one file for each click or key of yours"
	}
	if why != "" {
		file := address[:min(len(address), addressSaid)]
		if name != "" {
			file = fmt.Sprintf("%q (%s)", name, file)
		}
		r.say("warn", "The page did not save "+file+": "+why+". Chrome would save it, or ask.", "")
		return
	}

	r.savedBy = acted
	r.host.Save(address, name)
}

// addressSaid is how much of an address the console says: one can hold a
// whole file.
const addressSaid = 200

// resolve is a reference of the page as an address, "" for none.
func (r *Runtime) resolve(reference string) string {
	if address, embedded := web.Embedded(reference); embedded {
		return address
	}
	base, err := url.Parse(r.references())
	if err != nil {
		return ""
	}
	to, err := base.Parse(strings.TrimSpace(reference))
	if err != nil {
		return ""
	}
	return to.String()
}

// watchFocus tells scripts of the focus moving from an element of the
// page to another.
func (r *Runtime) watchFocus() {
	now := r.holder()
	if asked := r.focusing; asked != nil && now != nil {
		r.focusing = nil
		// A modal dialog that ui opens gives its first element the focus, over
		// the one the page's script asked for.
		if now != asked && r.connected(asked) {
			r.doc.Focus(asked)
			now = r.holder()
		}
	}
	if now == r.focused {
		return
	}
	was := r.focused
	r.focused = now
	if was != nil && r.number(was) != 0 {
		r.Fire(was, "blur", nil)
		r.Fire(was, "focusout", nil)
	}
	if now != nil {
		r.Fire(now, "focus", nil)
		r.Fire(now, "focusin", nil)
	}
}

func failure(answer Response) string {
	if answer.Err != nil {
		return answer.Err.Error() + "."
	}
	return "the server answered " + answer.StatusText + "."
}

// methodGet is the method a script element's source is asked for with.
const methodGet = "GET"

var errNoFetch = errors.New("light fetches nothing for this page's scripts")

// request asks the browser for r, and has done run at the frame after
// the answer came. What it returns forgets the request.
func (r *Runtime) request(q Request, done func(Response)) func() {
	if _, embedded := web.Embedded(q.Address); embedded {
		return r.soon(func() { done(heldBy(q)) })
	}
	if r.host.Fetch == nil {
		r.waiting = append(r.waiting, func() { done(Response{Err: errNoFetch}) })
		return func() {}
	}
	live := true
	stop := r.host.Fetch(q, func(answer Response) {
		answer = q.checked(q.allowed(answer))
		r.land(func() {
			if live {
				done(answer)
			}
		})
	})
	return func() {
		live = false
		if stop != nil {
			stop()
		}
	}
}

// requestSheet asks the browser for a stylesheet and has done run at the
// frame after the answer came, with the sheet parsed where it arrived,
// on the fetch's goroutine, as the Document reads its sheets: the frame
// parses nothing. The sheet is nil for an answer that is no sheet.
func (r *Runtime) requestSheet(q Request, media string, done func(Response, *css.PreparedSheet)) func() {
	if r.host.Fetch == nil {
		r.waiting = append(r.waiting, func() { done(Response{Err: errNoFetch}, nil) })
		return func() {}
	}
	browser := r.doc.BrowserSheets()
	prepare := func(answer Response) *css.PreparedSheet {
		if answer.Err != nil || answer.Status < 200 || answer.Status > 299 {
			return nil
		}
		opts := []ui.SheetOption{ui.From(answer.Address), css.InMedia(media)}
		if browser {
			opts = append(opts, ui.AsBrowser())
		}
		return css.PrepareSheet(answer.Text, opts...)
	}
	if _, embedded := web.Embedded(q.Address); embedded {
		return r.soon(func() {
			answer := r.heldSheet(q)
			done(answer, prepare(answer))
		})
	}
	live := true
	stop := r.host.Fetch(q, func(answer Response) {
		answer = q.checked(answer)
		prepared := prepare(answer)
		r.land(func() {
			if live {
				done(answer, prepared)
			}
		})
	})
	return func() {
		live = false
		if stop != nil {
			stop()
		}
	}
}

// maxKept is the most a request that outlives its page carries.
const maxKept = 64 << 10

// fetch asks for what a script's fetch, XMLHttpRequest or sendBeacon
// names: the browser sends it by the rules of the web, and says what
// the script may see of its answer.
func (r *Runtime) fetch(a arguments) (any, error) {
	id := int(a.number(0))
	q, api, watched := asked(a)
	if _, embedded := web.Embedded(q.Address); embedded {
		r.waiting = append(r.waiting, func() { r.answer(id, api, &url.URL{Opaque: "a data: address"}, heldBy(q)) })
		return nothing()
	}
	fail := func(why string) {
		r.waiting = append(r.waiting, func() { r.enter("answered", id, why, 0, "", "", map[string]string{}, 0, "", false) })
	}
	to, err := url.Parse(q.Address)
	switch {
	case err == nil && to.Scheme == objectScheme:
		r.fetchObject(id, api, to, q)
		return nothing()
	case err != nil || (!onWeb(to) && originOf(to) != r.origin()):
		fail("light fetches http:// and https:// addresses only")
		return nothing()
	case q.Keepalive && len(q.Body) > maxKept:
		fail("a request that outlives its page carries no more than 64 KiB")
		return nothing()
	}
	going := &moves{r: r, id: id}
	if api == byRequest {
		q.Reading = going.reading
	}
	if watched {
		q.Sending = going.sending
	}
	r.requests[id] = r.request(q, func(answer Response) {
		going.tellSent(going.now().sent)
		if _, asked := r.requests[id]; !asked {
			return
		}
		delete(r.requests, id)
		delete(r.kept, id)
		r.answer(id, api, to, answer)
	})
	if q.Keepalive {
		r.kept[id] = true
	}
	return nothing()
}

// onWeb reports whether u is an http or an https address.
func onWeb(u *url.URL) bool { return u.Scheme == "http" || u.Scheme == "https" }

// byRequest is the API of a request that tells the page of its progress.
const byRequest = "XMLHttpRequest"

// asked is the request a script described, what of the page's API it asked through, "fetch" or
// byRequest, and whether the page listens to how its body is sent.
func asked(a arguments) (Request, string, bool) {
	said, _ := a[1].(map[string]any)
	text := func(name string) string {
		value, _ := said[name].(string)
		return value
	}
	q := Request{Method: text("method"), Address: text("url"), Header: map[string]string{}, Mode: text("mode"),
		Credentials: text("credentials"), Redirect: text("redirect"), Integrity: text("integrity")}
	q.Keepalive, _ = said["keepalive"].(bool)
	watched, _ := said["watched"].(bool)
	q.Source, q.Line, _ = where(a.text(2))
	header, _ := said["headers"].(map[string]any)
	for name, value := range header {
		q.Header[name], _ = value.(string)
	}
	if len(a) < 4 {
		return q, text("api"), watched
	}
	if carried, has := a[3].([]byte); has {
		q.Body = append([]byte{}, carried...)
	}
	return q, text("api"), watched
}

// answer gives a script what its request came to.
func (r *Runtime) answer(id int, api string, asked *url.URL, answer Response) {
	if answer.Err == nil && answer.Kind == "" {
		answer = r.vetted(asked, answer)
	}
	var blocked *fetch.BlockedError
	switch {
	case errors.As(answer.Err, &blocked):
		r.say("error", blocked.Console(api), "")
	case answer.Err != nil:
		r.say("error", "Failed to load "+asked.String()+": "+failure(answer), "")
	}
	if answer.Err != nil {
		r.enter("answered", id, answer.Err.Error(), 0, "", "", map[string]string{}, 0, "", false)
		return
	}
	if kind := fetch.Kind(answer.Kind); kind == fetch.Opaque || kind == fetch.OpaqueRedirect {
		answer = Response{Kind: answer.Kind}
	}
	if answer.Status >= http.StatusBadRequest {
		r.say("error", "Failed to load "+asked.String()+": "+failure(answer), "")
	}
	r.answering = answer.Body
	if r.answering == nil {
		r.answering = []byte(answer.Text)
	}
	r.enter("answered", id, "", answer.Status, answer.StatusText, answer.Address, lowered(answer.Header),
		len(r.answering), answer.Kind, answer.Redirected)
	r.answering = nil
}

// lowered are the headers of an answer by the names a script reads them by.
func lowered(header map[string]string) map[string]string {
	out := make(map[string]string, len(header))
	for name, value := range header {
		out[strings.ToLower(name)] = value
	}
	return out
}

// located is the address of the page's document, that of the page it
// is written in for one that has none of its own.
func (r *Runtime) located() *url.URL {
	u, err := url.Parse(r.page.Address)
	if err != nil || r.page.Address == "about:srcdoc" || u.Scheme == objectScheme {
		return r.page.Base
	}
	return u
}

// vetted is an answer whose host did not say what the script may see
// of it, as a fetch that names no mode sees it: its own origin's whole,
// another's only when that origin shares it, and then the headers it
// exposes.
func (r *Runtime) vetted(asked *url.URL, answer Response) Response {
	at, _ := url.Parse(r.page.Address)
	policy := fetch.Policy{Origin: fetch.OriginOf(at), Mode: fetch.ModeCORS, Credentials: fetch.CredentialsSameOrigin}
	if r.host.Origin != nil || r.host.Sandboxed.Opaque {
		policy.Origin = r.origin()
	}
	from := asked
	if final, err := url.Parse(answer.Address); err == nil && answer.Address != "" {
		from = final
	}
	if originOf(from) == r.origin() && !onWeb(from) {
		answer.Kind = string(fetch.Basic)
		return answer
	}
	header := http.Header{}
	for name, value := range answer.Header {
		header.Set(name, value)
	}
	kind, err := policy.Decide(from, !policy.Same(asked), header)
	var blocked *fetch.BlockedError
	if errors.As(err, &blocked) {
		blocked.Address, blocked.Origin = from.String(), policy.Origin
	}
	if err != nil {
		return Response{Err: err}
	}
	answer.Kind, answer.Header = string(kind), map[string]string{}
	for name := range policy.Visible(kind, header) {
		answer.Header[name] = header.Get(name)
	}
	answer.Redirected = answer.Redirected || from.String() != asked.String()
	return answer
}

func (r *Runtime) abort(a arguments) (any, error) {
	id := int(a.number(0))
	if cancel, asked := r.requests[id]; asked {
		delete(r.requests, id)
		cancel()
	}
	return nothing()
}
