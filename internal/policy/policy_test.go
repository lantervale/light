package policy_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/internal/policy"
)

func address(t *testing.T, text string) *url.URL {
	t.Helper()
	at, err := url.Parse(text)
	require.NoError(t, err)

	return at
}

func sent(t *testing.T, page string, policies ...string) policy.List {
	t.Helper()
	header := http.Header{"Content-Security-Policy": policies}

	return policy.Of(header, address(t, page))
}

// TestAnAddressIsHeldToTheSourcesOfThePolicy is the matching of the CSP standard, on addresses that two
// servers on one machine, whose cases are in internal/dom, do not reach.
func TestAnAddressIsHeldToTheSourcesOfThePolicy(t *testing.T) {
	for name, c := range map[string]struct {
		page, sources, at string
		runs              bool
	}{
		"a host":                               {"https://a.test/", "b.test", "https://b.test/x.js", true},
		"a host, in capitals":                  {"https://a.test/", "B.test", "https://b.test/x.js", true},
		"a host, another":                      {"https://a.test/", "b.test", "https://c.test/x.js", false},
		"a host, one under it":                 {"https://a.test/", "b.test", "https://x.b.test/x.js", false},
		"those under a host":                   {"https://a.test/", "*.b.test", "https://x.y.b.test/x.js", true},
		"those under a host, itself":           {"https://a.test/", "*.b.test", "https://b.test/x.js", false},
		"a host without a scheme, less safe":   {"https://a.test/", "b.test", "http://b.test/x.js", false},
		"a host without a scheme, safer":       {"http://a.test/", "b.test", "https://b.test/x.js", true},
		"a host of http, over https":           {"https://a.test/", "http://b.test", "https://b.test/x.js", true},
		"a host of https, over http":           {"http://a.test/", "https://b.test", "http://b.test/x.js", false},
		"a port":                               {"https://a.test/", "b.test:8443", "https://b.test:8443/x.js", true},
		"a port, unsaid":                       {"https://a.test/", "b.test", "https://b.test:8443/x.js", false},
		"a port, the scheme's own":             {"https://a.test/", "b.test:443", "https://b.test/x.js", true},
		"a port of http, over https":           {"http://a.test/", "http://b.test:80", "https://b.test/x.js", true},
		"any port":                             {"https://a.test/", "b.test:*", "https://b.test:8443/x.js", true},
		"a path":                               {"https://a.test/", "b.test/x.js", "https://b.test/x.js?v=1", true},
		"a path, in other capitals":            {"https://a.test/", "b.test/X.js", "https://b.test/x.js", false},
		"a path, escaped":                      {"https://a.test/", "b.test/a%20b.js", "https://b.test/a%20b.js", true},
		"a folder":                             {"https://a.test/", "b.test/js/", "https://b.test/js/lib/x.js", true},
		"a folder, without its slash":          {"https://a.test/", "b.test/js", "https://b.test/js/x.js", false},
		"the top folder":                       {"https://a.test/", "b.test/", "https://b.test/js/x.js", true},
		"itself":                               {"https://a.test/", "'self'", "https://a.test/x.js", true},
		"itself, another port":                 {"https://a.test/", "'self'", "https://a.test:8443/x.js", false},
		"itself, safer":                        {"http://a.test/", "'self'", "https://a.test/x.js", true},
		"itself, less safe":                    {"https://a.test/", "'self'", "http://a.test/x.js", false},
		"any, of the web":                      {"https://a.test/", "*", "http://b.test:81/x.js", true},
		"any, no address of the web":           {"https://a.test/", "*", "data:,1", false},
		"a scheme":                             {"https://a.test/", "https:", "https://b.test/x.js", true},
		"a scheme, blob":                       {"https://a.test/", "blob:", "blob:https://a.test/1", true},
		"a source that is none":                {"https://a.test/", "b.test:port https://", "https://b.test/x.js", false},
		"a nonce of no letters":                {"https://a.test/", "'nonce-'", "https://b.test/x.js", false},
		"one that is none, beside one that is": {"https://a.test/", "'nonsense' b.test", "https://b.test/x.js", true},
	} {
		t.Run(name, func(t *testing.T) {
			held := sent(t, c.page, "script-src "+c.sources)

			refused := held.Address(address(t, c.at), policy.Script{}, false)

			assert.Equal(t, c.runs, refused == nil, "%v", refused)
		})
	}
}

// TestARefusalIsInTheWordsOfChrome has the lines of Chrome 159's console.
func TestARefusalIsInTheWordsOfChrome(t *testing.T) {
	far := address(t, "http://127.0.0.1:18432/b.js")
	page := "http://127.0.0.1:18431/case/10"

	assert.EqualError(t, sent(t, page, "script-src 'self'").Address(far, policy.Script{}, false),
		`Loading the script 'http://127.0.0.1:18432/b.js' violates the following Content Security Policy directive: `+
			`"script-src 'self'". Note that 'script-src-elem' was not explicitly set, so 'script-src' is used as a `+
			`fallback. The action has been blocked.`)
	assert.EqualError(t, sent(t, page, "script-src 'none'; script-src-elem 'self'").Address(far, policy.Script{}, false),
		`Loading the script 'http://127.0.0.1:18432/b.js' violates the following Content Security Policy directive: `+
			`"script-src-elem 'self'". The action has been blocked.`)
	assert.EqualError(t, sent(t, page, "default-src 'self'").Text("document.title+=' inline'", policy.Script{}),
		`Executing inline script violates the following Content Security Policy directive 'default-src 'self''. Either `+
			`the 'unsafe-inline' keyword, a hash ('sha256-WF1Ai6Q6bRtz2R9/2pnuJU33C0010U3uDdt29aBbv/Y='), or a nonce `+
			`('nonce-...') is required to enable inline execution. Note also that 'script-src' was not explicitly set, `+
			`so 'default-src' is used as a fallback. The action has been blocked.`)
	assert.EqualError(t, sent(t, page, "script-src 'nonce-N'").Handler("1"),
		`Executing inline event handler violates the following Content Security Policy directive 'script-src 'nonce-N''. `+
			`Either the 'unsafe-inline' keyword, a hash ('sha256-...'), or a nonce ('nonce-...') is required to enable `+
			`inline execution. Note that hashes do not apply to event handlers, style attributes and javascript: `+
			`navigations unless the 'unsafe-hashes' keyword is present. The action has been blocked.`)
	assert.EqualError(t, sent(t, page, "script-src 'nonce-N'").Link("javascript:1"),
		`Running the JavaScript URL violates the following Content Security Policy directive 'script-src 'nonce-N''. `+
			`Either the 'unsafe-inline' keyword, a hash ('sha256-...'), or a nonce ('nonce-...') is required to enable `+
			`inline execution. Note that hashes do not apply to event handlers, style attributes and javascript: `+
			`navigations unless the 'unsafe-hashes' keyword is present. The action has been blocked.`)
}

func TestNoPolicyLetsEverythingRun(t *testing.T) {
	var none policy.List

	assert.NoError(t, none.Address(address(t, "data:,1"), policy.Script{}, false))
	assert.NoError(t, none.Text("1", policy.Script{Parsed: true}))
	assert.NoError(t, none.Handler("1"))
	assert.NoError(t, none.Link("javascript:1"))
}

func TestAPolicyAddedHoldsBesideTheOthers(t *testing.T) {
	first := sent(t, "https://a.test/", "script-src 'self' 'unsafe-inline'")

	both := first.And("script-src 'self'", address(t, "https://a.test/"))

	assert.Error(t, both.Text("1", policy.Script{}))
	assert.NoError(t, both.Address(address(t, "https://a.test/x.js"), policy.Script{}, false))
	assert.NoError(t, first.Text("1", policy.Script{}), "the list it was added to stays")
}
