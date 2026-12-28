package web //nolint:testpackage // uses the package's unexported test helpers (answers, show)

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/font/gofont/gobold"

	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/httpcache"
)

// A page's font is used only as its url() asks for it, and a font kept from a page
// before, fetched without being asked for so, never stands in for it.
func TestAFontIsUsedOnlyAsItsURLAsksForIt(t *testing.T) {
	sum := sha256.Sum256(gobold.TTF)
	right := ` integrity("sha256-` + base64.StdEncoding.EncodeToString(sum[:]) + `")`
	const (
		wrong     = ` integrity("sha256-AAAA")`
		anonymous = ` cross-origin(anonymous)`
	)
	for _, row := range []struct {
		name, modifiers string
		shares          bool
		warns           string
	}{
		{name: "nothing asked"},
		{name: "shared", modifiers: anonymous, shares: true},
		{name: "not shared", modifiers: anonymous, warns: "Access-Control-Allow-Origin"},
		{name: "the right content", modifiers: anonymous + right, shares: true},
		{name: "the wrong content", modifiers: anonymous + wrong, shares: true, warns: "matches none"},
		{name: "content that may not be read", modifiers: right, warns: "Access-Control-Allow-Origin"},
	} {
		t.Run(row.name, func(t *testing.T) {
			var referrers []string
			other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				referrers = append(referrers, r.Header.Get("Referer"))
				w.Header().Set("Cache-Control", "max-age=600")
				if row.shares {
					w.Header().Set("Access-Control-Allow-Origin", "*")
				}
				_, _ = w.Write(gobold.TTF)
			}))
			defer other.Close()
			page := func(modifiers string) answer {
				return typed("text/html", `<style>@font-face { font-family: Heavy; src: url("`+other.URL+`/heavy.ttf"`+
					modifiers+`); } #text { font-family: Heavy, sans-serif; } #plain { font-family: sans-serif; }</style>`+
					`<div><span id="text">wide wide wide</span></div><div><span id="plain">wide wide wide</span></div>`)
			}
			srv, _ := answers(t, map[string]answer{"/before": page(""), "/": page(row.modifiers)})
			loader := &Loader{Client: fetch.New(nil), Fonts: httpcache.New(1<<20, time.Now)}
			open := func(path string) *shown {
				s := show(t)
				s.page = loader.Load(t.Context(), srv.URL+path, Links{Open: func(string) {}, Over: func(string) {}})
				if s.page.Err != nil {
					t.Fatal(s.page.Err)
				}
				s.frame()
				s.until("the font landed or failed", func() bool { return s.page.Doc.FontsLoading() == 0 })
				s.frame()
				return s
			}
			open("/before")

			doc := open("/").page.Doc

			used := box(t, doc, "text").W > box(t, doc, "plain").W
			if used != (row.warns == "") {
				t.Errorf("the font is used: %v; the page warns %v", used, doc.Warnings())
			}
			var said []string
			for _, w := range doc.Warnings() {
				said = append(said, w.Error())
			}
			if text := strings.Join(said, " "); !strings.Contains(text, row.warns) || row.warns == "" && text != "" {
				t.Errorf("the page warns %q, want %q", text, row.warns)
			}
			other.Close()
			for _, referrer := range referrers {
				if referrer != srv.URL+"/" {
					t.Errorf("the font was asked for with Referer: %q", referrer)
				}
			}
			if asked := len(referrers); row.modifiers != "" && asked != 2 || row.modifiers == "" && asked != 1 {
				t.Errorf("the font was asked for %d times", asked)
			}
		})
	}
}
