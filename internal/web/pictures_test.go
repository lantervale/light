package web //nolint:testpackage // uses the package's unexported test helpers (show)

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/lantervale/ember/ui"
)

// sharing is another origin that answers with one picture and the headers shared,
// and notes each request for it.
type sharing struct {
	sync.Mutex

	shared http.Header
	asked  []http.Header
}

func (s *sharing) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.Lock()
	defer s.Unlock()
	s.asked = append(s.asked, r.Header.Clone())
	for name, values := range s.shared {
		w.Header()[name] = values
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	const picture = `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><rect width="8" height="8"/></svg>`
	_, _ = w.Write([]byte(picture))
}

func (s *sharing) requests() []http.Header {
	s.Lock()
	defer s.Unlock()
	return append([]http.Header(nil), s.asked...)
}

func TestAPictureACrossOriginModifierAsksForIsBlockedUnlessItIsShared(t *testing.T) {
	const (
		allow       = "Access-Control-Allow-Origin"
		credentials = "Access-Control-Allow-Credentials"
	)
	for _, row := range []struct {
		name, modifier string
		shared         func(page string) http.Header
		blocked        bool
	}{
		{name: "without a modifier, shared with none"},
		{name: "anonymous, shared with none", modifier: "cross-origin(anonymous)", blocked: true},
		{
			name: "anonymous, shared with all", modifier: "cross-origin(anonymous)",
			shared: func(string) http.Header { return http.Header{allow: {"*"}} },
		},
		{
			name: "with credentials, shared with all", modifier: "cross-origin(use-credentials)", blocked: true,
			shared: func(string) http.Header { return http.Header{allow: {"*"}} },
		},
		{
			name: "with credentials, shared with the page", modifier: "cross-origin(use-credentials)",
			shared: func(page string) http.Header { return http.Header{allow: {page}, credentials: {"true"}} },
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			other := &sharing{}
			pictures := httptest.NewServer(other)
			defer pictures.Close()
			srv, _ := answers(t, map[string]answer{
				"/": typed("text/html", `<style>#box { width: 40px; height: 40px; background-image: `+
					`image-set(url("`+pictures.URL+`/a.svg" `+row.modifier+`) 1x); }</style><div id="box"></div>`),
			})
			if row.shared != nil {
				other.shared = row.shared(srv.URL)
			}

			s := show(t)
			doc := s.visit(srv.URL + "/")
			s.until("the picture was asked for", func() bool { return len(other.requests()) > 0 })
			s.until("it landed or failed", func() bool { return doc.ImagesLoading() == 0 && !s.page.PicturesLoading() })

			requests := other.requests()
			if len(requests) != 1 {
				t.Fatalf("the picture was asked for %d times, want once", len(requests))
			}
			origin := requests[0].Get("Origin")
			if row.modifier != "" && origin != srv.URL || row.modifier == "" && origin != "" {
				t.Errorf("it was asked for with Origin: %q", origin)
			}
			if accept := requests[0].Get("Accept"); !strings.HasPrefix(accept, "image/") {
				t.Errorf("it was asked for with Accept: %q", accept)
			}
			if blocked := blockedByCORS(doc); blocked != row.blocked {
				t.Errorf("blocked: %v, want %v; the page warns: %v", blocked, row.blocked, doc.Warnings())
			}
		})
	}
}

// The picture's integrity is checked wherever the page may read it, and the picture is
// not drawn where it may not.
func TestAPictureIsDrawnOnlyWithTheIntegrityItIsAskedFor(t *testing.T) {
	const drawn = `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"/>`
	sum := sha256.Sum256([]byte(drawn))
	right := `integrity("sha256-` + base64.StdEncoding.EncodeToString(sum[:]) + `")`
	const wrong = `integrity("sha256-AAAA")`
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		_, _ = w.Write([]byte(drawn))
	}))
	defer other.Close()

	for _, row := range []struct{ name, picture, warns string }{
		{"its own, right", `"a.svg" ` + right, ""},
		{"its own, wrong", `"a.svg" ` + wrong, "matches none"},
		{"shared, right", `"` + other.URL + `/a.svg" cross-origin(anonymous) ` + right, ""},
		{"shared, wrong", `"` + other.URL + `/a.svg" cross-origin(anonymous) ` + wrong, "matches none"},
		{"another's, not asked to share", `"` + other.URL + `/a.svg" ` + right, "cannot be checked"},
	} {
		t.Run(row.name, func(t *testing.T) {
			srv, _ := answers(t, map[string]answer{
				"/": typed("text/html", `<style>#box { width: 40px; height: 40px; `+
					`background-image: url(`+row.picture+`); }</style><div id="box"></div>`),
				"/a.svg": typed("image/svg+xml", drawn),
			})

			s := show(t)
			doc := s.visit(srv.URL + "/")
			s.frame()
			s.until("it landed or failed", func() bool { return !s.page.PicturesLoading() && doc.ImagesLoading() == 0 })

			var said []string
			for _, w := range doc.Warnings() {
				said = append(said, w.Error())
			}
			text := strings.Join(said, " ")
			if row.warns == "" && text != "" || !strings.Contains(text, row.warns) {
				t.Errorf("the page warns %q, want %q", text, row.warns)
			}
		})
	}
}

func blockedByCORS(doc *ui.Document) bool {
	for _, w := range doc.Warnings() {
		if strings.Contains(w.Error(), "Access-Control-Allow-Origin") {
			return true
		}
	}
	return false
}

// A url() says how much its request tells of the page, asked for as a picture, as a
// font, and as what the page may read.
func TestARequestSaysOfItsPageWhatItsURLAllows(t *testing.T) {
	for _, row := range []struct{ policy, want string }{
		{"", "/"},
		{"no-referrer", "none"},
		{"same-origin", "none"},
		{"origin", "/"},
		{"unsafe-url", "/page"},
	} {
		for _, shared := range []string{"", " cross-origin(anonymous)"} {
			t.Run(row.policy+shared, func(t *testing.T) {
				modifiers := shared
				if row.policy != "" {
					modifiers += " referrer-policy(" + row.policy + ")"
				}
				other := &sharing{shared: http.Header{"Access-Control-Allow-Origin": {"*"}}}
				files := httptest.NewServer(other)
				defer files.Close()
				srv, _ := answers(t, map[string]answer{
					"/page": typed("text/html", `<style>@font-face { font-family: Face; src: url("`+files.URL+`/face"`+
						modifiers+`); } #box { width: 40px; height: 40px; font-family: Face; background-image: url("`+
						files.URL+`/a.svg"`+modifiers+`); }</style><div id="box">text</div>`),
				})

				s := show(t)
				s.visit(srv.URL + "/page")
				s.until("both were asked for", func() bool { return len(other.requests()) == 2 })

				want := srv.URL + row.want
				if row.want == "none" {
					want = ""
				}
				for _, asked := range other.requests() {
					if got := asked.Get("Referer"); got != want {
						t.Errorf("a request for %s says Referer: %q, want %q", asked.Get("Accept"), got, want)
					}
				}
			})
		}
	}
}
