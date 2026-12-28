package web //nolint:testpackage // the page is loaded through the package's own test loader

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
)

func TestAPagesSheetsAreParsedWhereTheyArriveAndTakenInOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = fmt.Fprint(w, `<style>#p { --inline: 1 }</style>`+
				`<link rel="stylesheet" href="/a.css" media="screen"><link rel="stylesheet" href="/b.css">`+
				`<p id="p">text</p>`)
		case strings.HasSuffix(r.URL.Path, ".css"):
			w.Header().Set("Content-Type", "text/css")
			_, _ = fmt.Fprintf(w, "#p { --from: %q }", r.URL.Path)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	page := load(t, srv.URL+"/")

	if page.Err != nil {
		t.Fatal(page.Err)
	}
	sheets := page.Doc.StyleSheets()
	var texts []string
	for _, s := range sheets {
		if strings.Contains(css.Text(s), "#p") {
			texts = append(texts, css.Text(s))
		}
	}
	want := []string{`#p { --inline: 1 }`, `#p { --from: "/a.css" }`, `#p { --from: "/b.css" }`}
	if strings.Join(texts, "|") != strings.Join(want, "|") {
		t.Errorf("the page's sheets are %q, want %q in the page's order", texts, want)
	}
	if css.MediaText(sheets[len(sheets)-2]) != "screen" || sheets[len(sheets)-2].From() != srv.URL+"/a.css" {
		t.Errorf("the linked sheet keeps its media %q and address %q", css.MediaText(sheets[len(sheets)-2]),
			sheets[len(sheets)-2].From())
	}
	if warns := page.Doc.Warnings(); len(warns) != 0 {
		t.Errorf("warnings: %v", warns)
	}
}
