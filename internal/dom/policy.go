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

// handlerRuns reports whether the code of an on… attribute may run, and says why not.
func (r *Runtime) handlerRuns(a arguments) (any, error) {
	why := r.page.Policy.Handler(a.text(0))
	if why != nil {
		r.refused(why, r.page.Address)
	}

	return why == nil, nil
}

// holdText has the page's scripts turn no text into code, nor compile WebAssembly, where its policy forbids it.
func (r *Runtime) holdText() {
	text, wasm := r.page.Policy.Evaluated(), r.page.Policy.Compiled()
	r.textHeld = text != nil

	said := func(why error) string {
		if why == nil {
			return ""
		}

		return why.Error()
	}
	if text != nil || wasm != nil {
		r.ctx.Forbid(said(text), said(wasm))
	}
}

// textOpens lets text become code for a use of light's own, which textCloses ends, and reports whether the
// page's policy had it shut.
func (r *Runtime) textOpens(arguments) (any, error) {
	if r.textHeld {
		r.ctx.LetText(true)
	}

	return r.textHeld, nil
}

func (r *Runtime) textCloses(arguments) (any, error) {
	r.ctx.LetText(false)

	return nothing()
}

// timerRuns reports whether a timer given a text may be set, and says why not.
func (r *Runtime) timerRuns(arguments) (any, error) {
	why := r.page.Policy.Evaluated()
	if why != nil {
		r.refused(why, r.page.Address)
	}

	return why == nil, nil
}
