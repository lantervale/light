package web //nolint:testpackage // uses the package's unexported test helpers (answers, show, typed)

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
)

func TestTheCaseOfAnAttributesNameCountsWhereTheElementIsNotHTML(t *testing.T) {
	const page = `<html id="html" xmlns="http://www.w3.org/1999/xhtml" title="shown"><head><title>T</title><style>
		html::before { content: attr(Title, "none"); }
		body::before { content: attr(Title, "none"); }
		p::before { content: attr(Title, "none"); }
		math::before { content: attr(definitionURL, "none"); }
	</style></head><body id="body" title="shown"><p id="p" title="shown">text</p>
	<math id="math" xmlns="http://www.w3.org/1998/Math/MathML" definitionURL="shown"></math></body></html>`

	srv, _ := answers(t, map[string]answer{
		"/page.html": typed("text/html", page),
		"/page.xht":  typed("application/xhtml+xml", page),
	})

	for _, c := range []struct{ path, id, want string }{
		{"/page.html", "html", `"shown"`},
		{"/page.html", "body", `"shown"`},
		{"/page.html", "p", `"shown"`},
		{"/page.html", "math", `"shown"`},
		{"/page.xht", "html", `"none"`},
		{"/page.xht", "body", `"none"`},
		{"/page.xht", "p", `"none"`},
		{"/page.xht", "math", `"shown"`},
	} {
		for _, scripts := range []bool{false, true} {
			got := generated(t, srv.URL+c.path, c.id, scripts)
			if got != c.want {
				t.Errorf("%s, scripts %t: #%s::before shows %s, not %s", c.path, scripts, c.id, got, c.want)
			}
		}
	}
}

// generated is the content of the ::before of the element id of the page
// at address.
func generated(t *testing.T, address, id string, scripts bool) string {
	t.Helper()

	loader := testLoader()
	loader.Scripts = scripts
	page := loader.Load(t.Context(), address, Links{})
	if page.Err != nil {
		t.Fatal(page.Err)
	}

	element := page.Doc.ByID(id)
	if element == nil {
		t.Fatalf("%s has no element #%s", address, id)
	}

	return contentOf(page.Doc, element)
}

func contentOf(doc *ui.Document, n *ui.Node) string {
	content, _ := css.ComputedPseudoValue(doc, n, "before", "content")

	return content
}
