package web

import (
	"context"
	"net/url"
	"strings"

	"github.com/lantervale/light/internal/policy"
	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
)

// holdsPolicy reports whether n is a meta element with a policy of the page's.
func holdsPolicy(n *webdom.Node) bool {
	return webdom.IsHTML(n, webdom.Meta) && policy.IsMeta(attr(n, "http-equiv"))
}

// LetBy is what the script element n says of itself to be let in by a policy. The nonce of one that has the
// start of another element in an attribute is not read: markup put before it has then swallowed it.
func LetBy(n *webdom.Node) policy.Script {
	integrity, _ := lookup(n, "integrity")
	nonce, _ := lookup(n, "nonce")
	for a := range webdom.AttributesOf(n) {
		said := strings.ToLower(a.Name + " " + a.Value)
		if strings.Contains(said, "<script") || strings.Contains(said, "<style") {
			nonce = ""
		}
	}

	return policy.Script{Nonce: nonce, Integrity: integrity}
}

// gotScript is what asking for a script came to: its text and where it came from, or why it does not run.
type gotScript struct {
	source, address, skipped string
	refused                  error
}

// letScript is Script for one the policies held let in, at its address and at those it redirects to. One they
// do not is not asked for.
func (l *Loader) letScript(ctx context.Context, held policy.List, by policy.Script, address string, asking Asking,
) gotScript {
	got := gotScript{address: address}
	asked := false
	ctx = fetch.Checked(ctx, func(to *url.URL) error {
		got.refused = held.Address(to, by, asked)
		asked = true

		return got.refused
	})

	source, from, skipped := l.Script(ctx, address, asking)
	if got.refused == nil && from != address {
		got.refused = Redirected(held, by, from)
	}
	if got.refused == nil {
		got.source, got.address, got.skipped = source, from, skipped
	}

	return got
}

// Redirected is why held does not let the script by in that a redirect led to address, nil when it does.
func Redirected(held policy.List, by policy.Script, address string) error {
	at, err := url.Parse(address)
	if err != nil {
		return err
	}

	return held.Address(at, by, true)
}

// refusedBy is why held does not let the script by at address in, nil when it does.
func refusedBy(held policy.List, by policy.Script, address string) error {
	at, err := url.Parse(address)
	if err != nil {
		return nil //nolint:nilerr // an address that is none is not fetched, which is said elsewhere
	}

	return held.Address(at, by, false)
}
