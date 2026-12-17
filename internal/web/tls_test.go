package web //nolint:testpackage // the loader tested is set up by the package's own helpers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lantervale/light/pkg/fetch"
)

func TestAPageOverHTTPSKeepsTheConnectionItCameOver(t *testing.T) {
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<title>Secure</title>"))
	}))
	t.Cleanup(secure.Close)
	loader := testLoader()
	loader.Client = fetch.New(secure.Client().Transport)
	nothing := func(string) {}

	page := loader.Load(t.Context(), secure.URL+"/", Links{Open: nothing, Over: nothing})

	if page.Err != nil {
		t.Fatal(page.Err)
	}
	if page.TLS == nil || len(page.TLS.PeerCertificates) == 0 ||
		!page.TLS.PeerCertificates[0].Equal(secure.Certificate()) {
		t.Errorf("the page keeps the connection %v, want the one its server's certificate came over", page.TLS)
	}
}
