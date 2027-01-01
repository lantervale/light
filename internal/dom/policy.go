package dom

import (
	"net/url"

	"github.com/lantervale/light/internal/policy"
	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// The page's policies (Content-Security-Policy) hold what it runs: the scripts its HTML has, which the loader
// asks of, and here those that scripts add, modules, the code of on… attributes and of links.

// letBy is what the element n of a script says of itself to be let in, parsed for one the page's HTML has.
func (r *Runtime) letBy(n *webdom.Node, parsed bool) policy.Script {
	if n == nil {
		return policy.Script{}
	}

	by := web.LetBy(n)
	by.Parsed = parsed
	if given := about(n).nonce; given != nil {
		by.Nonce = *given
	}

	return by
}

// nonce keeps the nonce a script gives the script element n, and forgets it, given null, once its attribute
// is written.
func (r *Runtime) nonce(n *webdom.Node, a arguments) (any, error) {
	given, said := a[1].(string)
	r.note(n, func(k *nodeRecord) {
		k.nonce = nil
		if said {
			k.nonce = &given
		}
	})

	return nothing()
}

// asksAs keeps what the script at address said of itself, which is let in: what it imports as it runs is asked
// for so. The page's own scripts share its address, and a nonce that one had is kept.
func (r *Runtime) asksAs(address string, by policy.Script) {
	if r.askers == nil {
		r.askers = map[string]policy.Script{}
	}
	if known := r.askers[address]; known.Nonce == "" || by.Nonce != "" {
		r.askers[address] = by
	}
}

// refused tells the console of a script the page's policy does not let run.
func (r *Runtime) refused(why error, source string) {
	r.say("error", why.Error(), source)
}

// refuses reports whether the script by, with that text, is not to run, and says why.
func (r *Runtime) refuses(text string, by policy.Script) bool {
	why := r.page.Policy.Text(text, by)
	if why != nil {
		r.refused(why, r.page.Address)
	}

	return why != nil
}

// refusesAddress reports whether held does not let the script by be asked for at address, and says why.
func (r *Runtime) refusesAddress(address string, held policy.List, by policy.Script) bool {
	at, err := url.Parse(address)
	if err != nil {
		return false
	}

	why := held.Address(at, by, false)
	if why != nil {
		r.refused(why, r.page.Address)
	}

	return why != nil
}

// letIn is what a request for the script by asks of each address it goes to: whether held lets it in there.
func letIn(held policy.List, by policy.Script) func(to *url.URL) error {
	redirected := false

	return func(to *url.URL) error {
		why := held.Address(to, by, redirected)
		redirected = true

		return why
	}
}

// allowed is the answer to q, refused where it came from an address that q does not allow: the host asks
// before it sends, and one that did not is caught here.
func (q Request) allowed(answer Response) Response {
	if q.Allow == nil || answer.Err != nil || answer.Address == "" || answer.Address == q.Address {
		return answer
	}

	from, err := url.Parse(answer.Address)
	if err == nil {
		err = q.Allow(from)
	}
	if err != nil {
		return Response{Address: answer.Address, Err: err}
	}

	return answer
}

// handlerMade is the code of an on… attribute as a function, null where the policy does not let it run, which
// it says.
func (r *Runtime) handlerMade(a arguments) (any, error) {
	if why := r.page.Policy.Handler(a.text(0)); why != nil {
		r.refused(why, r.page.Address)
		return nothing()
	}

	return r.ctx.Compile("event", "with (document) { with (this) {\n"+a.text(0)+"\n} }")
}

// holdText has the page's scripts turn no text into code, nor compile WebAssembly, where held forbids it: the
// page's policies as they stand where its next script is.
func (r *Runtime) holdText(held policy.List) {
	text, wasm := held.Evaluated(), held.Compiled()
	r.timersHeld = text

	said := func(why error) string {
		if why == nil {
			return ""
		}

		return why.Error()
	}
	if said(text) != r.textSaid || said(wasm) != r.wasmSaid {
		r.textSaid, r.wasmSaid = said(text), said(wasm)
		r.ctx.Forbid(r.textSaid, r.wasmSaid)
	}
}

// timerRuns reports whether a timer given a text may be set, and says why not.
func (r *Runtime) timerRuns(arguments) (any, error) {
	if r.timersHeld != nil {
		r.refused(r.timersHeld, r.page.Address)
	}

	return r.timersHeld == nil, nil
}
