package web //nolint:testpackage // the page's answers are unexported

import (
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/pkg/fetch"
)

// loadedFrom is the page a site has at its top, loaded with its scripts, and the paths asked for.
func loadedFrom(t *testing.T, files map[string]answer) (*Page, []string) {
	t.Helper()
	site, seen := answers(t, files)
	loader := &Loader{Client: fetch.New(nil), Scripts: true}

	page := loader.Load(t.Context(), site.URL+"/", Links{Open: func(string) {}, Over: func(string) {}})

	require.NoError(t, page.Err)
	seen.Lock()
	defer seen.Unlock()

	return page, slices.Clone(seen.paths)
}

func policed(body, policy string) answer {
	page := markup(body)
	page.header = map[string]string{"Content-Type": "text/html", "Content-Security-Policy": policy}

	return page
}

// TestAScriptThePolicyRefusesIsNotAskedFor has neither the scan of the HTML as it comes nor the page built of
// it send a request for one.
func TestAScriptThePolicyRefusesIsNotAskedFor(t *testing.T) {
	scripts := map[string]answer{"/let.js": source(`1`), "/refused.js": source(`2`)}
	const both = `<script src="/refused.js"></script><script nonce="N" src="/let.js"></script>`
	for name, top := range map[string]answer{
		"by its header": policed(both, "script-src 'nonce-N'"),
		"by a meta":     markup(`<meta http-equiv="content-security-policy" content="script-src 'nonce-N'">` + both),
	} {
		t.Run(name, func(t *testing.T) {
			scripts["/"] = top

			page, asked := loadedFrom(t, scripts)

			assert.NotContains(t, asked, "/refused.js")
			require.Len(t, page.Scripts, 2)
			assert.ErrorContains(t, page.Scripts[0].Refused, "violates the following Content Security Policy")
			assert.NoError(t, page.Scripts[1].Refused)
			assert.Equal(t, `1`, page.Scripts[1].Source)
		})
	}
}

func TestARedirectToWhereThePolicyLetsNoScriptInIsNotFollowed(t *testing.T) {
	far, seen := answers(t, map[string]answer{"/far.js": source(`1`)})

	page, _ := loadedFrom(t, map[string]answer{
		"/":        policed(`<script src="/away.js"></script>`, "script-src 'self'"),
		"/away.js": moved(http.StatusFound, far.URL+"/far.js"),
	})

	require.Len(t, page.Scripts, 1)
	assert.ErrorContains(t, page.Scripts[0].Refused, far.URL+"/far.js")
	assert.Empty(t, page.Scripts[0].Source)
	assert.Empty(t, seen.paths)
}

// TestADocumentWithoutAnAddressIsUnderThePoliciesOfItsHolder is of a frame's srcdoc.
func TestADocumentWithoutAnAddressIsUnderThePoliciesOfItsHolder(t *testing.T) {
	holder, _ := loadedFrom(t, map[string]answer{"/": policed(`<p>`, "script-src 'self'")})
	loader := &Loader{Client: fetch.New(nil), Scripts: true}

	inside := loader.Inline(t.Context(), holder, `<script>1</script>`, Links{})

	require.Len(t, inside.Scripts, 1)
	assert.Error(t, inside.Scripts[0].Refused)
}
