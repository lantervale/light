package web //nolint:testpackage // the page's sheets are unexported

import (
	"crypto/sha256"
	"encoding/base64"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
)

func hashOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
}

// TestAPagesFilesAreHeldToTheirIntegrity has the scripts and the sheets Chrome 159 takes, by what their
// elements ask and what the other origin shares.
func TestAPagesFilesAreHeldToTheirIntegrity(t *testing.T) {
	const script, sheet = `ran = true`, `p { color: red }`
	typed := func(kind, body string, headers ...map[string]string) answer {
		header := map[string]string{"Content-Type": kind}
		for _, more := range headers {
			maps.Copy(header, more)
		}
		return answer{header: header, body: body}
	}
	shares := map[string]string{"Access-Control-Allow-Origin": "*"}
	files := map[string]answer{
		"/a.js":        typed("text/javascript", script),
		"/a.css":       typed("text/css", sheet),
		"/shared.js":   typed("text/javascript", script, shares),
		"/shared.css":  typed("text/css", sheet, shares),
		"/missing.js":  {status: http.StatusNotFound},
		"/missing.css": {status: http.StatusNotFound},
	}
	far, _ := answers(t, files)
	wrong := hashOf("another")
	for name, c := range map[string]struct {
		at, asks string
		taken    bool
	}{
		"right":                            {"/a", `integrity="right"`, true},
		"wrong":                            {"/a", `integrity="wrong"`, false},
		"of no kind it knows":              {"/a", `integrity="md5-abc"`, true},
		"missing":                          {"/missing", `integrity="right"`, false},
		"far, and asks for nothing":        {far.URL + "/a", ``, true},
		"far, right":                       {far.URL + "/a", `integrity="right"`, false},
		"far, right, shared, not asked so": {far.URL + "/shared", `integrity="right"`, false},
		"far, right, shared":               {far.URL + "/shared", `integrity="right" crossorigin`, true},
		"far, wrong, shared":               {far.URL + "/shared", `integrity="wrong" crossorigin`, false},
		"far, right, asked and not shared": {far.URL + "/a", `integrity="right" crossorigin`, false},
	} {
		t.Run(name, func(t *testing.T) {
			asks := func(content string) string {
				return strings.NewReplacer("right", hashOf(content), "wrong", wrong).Replace(c.asks)
			}
			files["/"] = markup(`<link rel="stylesheet" href="` + c.at + `.css" ` + asks(sheet) + `>` +
				`<script src="` + c.at + `.js" ` + asks(script) + `></script>`)

			page, _ := scripted(t, files, "/")

			require.Len(t, page.Scripts, 1)
			assert.Equal(t, c.taken, page.Scripts[0].Source == script, "the script")
			assert.Equal(t, c.taken, page.Scripts[0].Skipped == "", page.Scripts[0].Skipped)
			require.Len(t, page.Tree.Sheets(), 1)
			for _, styled := range page.Tree.Sheets() {
				assert.Equal(t, c.taken, styled.Text == sheet, "the sheet")
			}
		})
	}
}

// TestOneAddressAskedForInTwoWaysIsAnsweredTwice has an element that names no hash keep its script
// where another refuses the same one.
func TestOneAddressAskedForInTwoWaysIsAnsweredTwice(t *testing.T) {
	page, _ := scripted(t, map[string]answer{
		"/a.js": source(`ran = true`),
		"/": markup(`<script src="/a.js" integrity="` + hashOf("another") + `"></script><script src="/a.js"></script>` +
			`<script src="/a.js" integrity="` + hashOf(`ran = true`) + `"></script>`),
	}, "/")

	require.Len(t, page.Scripts, 3)
	var took []bool
	for _, s := range page.Scripts {
		took = append(took, s.Skipped == "" && s.Source != "" && webdom.IsHTML(s.Node, webdom.Script))
	}
	assert.Equal(t, []bool{false, true, true}, took)
}

func TestABlockedFileSaysWhatBlockedIt(t *testing.T) {
	asking := Asking{Integrity: hashOf("a"), Mode: fetch.ModeSameOrigin}
	mixed, other := &fetch.BlockedError{Mixed: true, Why: "in the clear"}, &fetch.BlockedError{Why: "another origin"}

	assert.Equal(t, mixed, asking.Unchecked(mixed), "a file in the clear on a page that is not")
	assert.Equal(t, errUnchecked, asking.Unchecked(other))
	assert.Equal(t, other, Asking{}.Unchecked(other), "one with no integrity")
}
