//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // drives the Screen through its unexported parts

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPageGivesItsFieldTheFocusOnceItHasTheKeyboard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!DOCTYPE html><title>One</title>
			<body><a href="#place">first</a><input id="field" autofocus><p id="place">place</p>`))
	}))
	t.Cleanup(srv.Close)

	for _, c := range []struct{ name, at, want string }{
		{"a page at its top", "", `"field"`},
		{"a page opened at a place in it", "#place", `"BODY"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := drive(t)
			d.begin("{}")
			d.open(srv.URL + "/" + c.at)
			if d.doc.Focused(d.host) {
				t.Fatal("the page took the keyboard by itself")
			}

			d.doc.Focus(d.host)
			d.frame()
			d.frame()

			const asks = `{"script":"const at = document.activeElement; return at.id || at.nodeName","args":[]}`
			if got := d.ok("POST", "/{s}/execute/sync", asks); got != c.want {
				t.Errorf("%s has the focus, want %s", got, c.want)
			}
		})
	}
}
