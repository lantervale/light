package web //nolint:testpackage // the loader's client and limits are set as the package's own tests do

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readAsXML(t *testing.T, loader *Loader, document string) *Page {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/xhtml+xml")
		_, _ = w.Write([]byte(document))
	}))
	t.Cleanup(srv.Close)

	return loader.Load(t.Context(), srv.URL, Links{Open: func(string) {}, Over: func(string) {}})
}

// TestAPageOfXMLThatIsCutShowsWhatCameBefore cuts the same page within each thing that XML writes.
func TestAPageOfXMLThatIsCutShowsWhatCameBefore(t *testing.T) {
	const start = `<html xmlns="http://www.w3.org/1999/xhtml"><body><p id="first">first</p>`
	for name, c := range map[string]struct{ begun, rest string }{
		"a text":                 {`<p>some wo`, `rds</p>`},
		"a character":            {"<p>caf\xc3", "\xa9</p>"},
		"an entity":              {`<p>a &am`, `p; b</p>`},
		"the name of an element": {`<strong>a</strong><str`, `ong>b</strong>`},
		"an attribute":           {`<p title="some wo`, `rds">b</p>`},
		"a closing tag":          {`<p>a</`, `p>`},
		"a comment":              {`<!-- some wo`, `rds -->`},
		"a section of CDATA":     {`<p><![CDATA[a <b`, `]]></p>`},
		"an instruction":         {`<?target some wo`, `rds?>`},
		"nothing":                {`<p>a</p>`, `<p>b</p>`},
	} {
		t.Run(name, func(t *testing.T) {
			loader := testLoader()
			loader.Text = len(start) + len(c.begun)

			page := readAsXML(t, loader, start+c.begun+c.rest+`</body></html>`)

			require.NoError(t, page.Err)
			assert.True(t, page.Cut())
			assert.Equal(t, loader.Text, page.TextUpTo())
			assert.Equal(t, "first", page.Doc.ByID("first").Text())
		})
	}
}

func TestAPageOfXMLThatIsCutShowsNothingWhereItIsNotWellFormedBefore(t *testing.T) {
	loader := testLoader()
	loader.Text = 100

	broken := `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>a</b></p>`

	page := readAsXML(t, loader, broken+strings.Repeat("words ", 100))

	assert.ErrorContains(t, page.Err, "not well-formed")
}

func TestAPageOfXMLThatEndsEarlyShowsNothing(t *testing.T) {
	loader := testLoader()

	page := readAsXML(t, loader, `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>a`)

	assert.ErrorContains(t, page.Err, "not well-formed")
}
