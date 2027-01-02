//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// heldTexts are policies, and what a page under each tells in Chrome 159, which heldPage has it try.
//
//go:embed testdata/heldtexts.json
var heldTexts []byte

//go:embed testdata/heldtexts.js
var heldPage string

func TestAPagesPolicyHoldsWhatTurnsTextIntoCode(t *testing.T) {
	var cases []struct {
		Name   string   `json:"name"`
		Policy []string `json:"policy"`
		Report []string `json:"report"`
		Told   []string `json:"told"`
	}
	if err := json.Unmarshal(heldTexts, &cases); err != nil {
		t.Fatal(err)
	}

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				for _, one := range c.Policy {
					w.Header().Add("Content-Security-Policy", one)
				}
				for _, one := range c.Report {
					w.Header().Add("Content-Security-Policy-Report-Only", one)
				}
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte(`<!DOCTYPE html><body><p id="out"></p><script nonce="N">` + heldPage + `</script>`))
			}))
			t.Cleanup(server.Close)

			s := show(t)
			s.visit(server.URL + "/")
			s.until("the page told", func() bool { return s.pageText("out") != "" })

			equal(t, "the page told", strings.Split(s.pageText("out"), " / "), c.Told)
		})
	}
}
