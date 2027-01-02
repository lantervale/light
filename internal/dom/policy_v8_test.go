//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// policies are pages with a Content-Security-Policy, and what ran of each in Chrome 159: a script that runs
// adds its word to the page's title. NEAR is the page's origin, and FAR another.
//
//go:embed testdata/policies.json
var policies []byte

// titled is a script that adds word to the title.
func titled(word string) string { return `document.title+=' ` + word + `'` }

func TestAPagesPolicyHoldsItsScriptsAsInChrome(t *testing.T) {
	var cases []struct {
		Name   string   `json:"name"`
		Policy []string `json:"policy"`
		Head   string   `json:"head"`
		Body   string   `json:"body"`
		Ran    string   `json:"ran"`
	}
	require.NoError(t, json.Unmarshal(policies, &cases))

	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			var near, far *httptest.Server
			placed := func(text string) string {
				return strings.NewReplacer("NEAR", near.URL, "FAR", far.URL).Replace(text)
			}
			scripts := func(module string) *http.ServeMux {
				mux := http.NewServeMux()
				for path, source := range map[string]string{
					"/a.js":       titled("a"),
					"/b.js":       titled("b"),
					"/m.js":       titled(module),
					"/m2.js":      titled("m2"),
					"/imports.js": `import('/m.js').catch(()=>` + titled("refused") + `)`,
				} {
					mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
						w.Header().Set("Content-Type", "text/javascript")
						w.Header().Set("Access-Control-Allow-Origin", "*")
						_, _ = w.Write([]byte(source))
					})
				}

				return mux
			}
			home := scripts("m")
			home.HandleFunc("/far-import.js", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/javascript")
				_, _ = w.Write([]byte(placed(`import "FAR/m.js"`)))
			})
			home.HandleFunc("/to-far", func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, far.URL+"/b.js", http.StatusFound)
			})
			home.HandleFunc("/{$}", func(w http.ResponseWriter, _ *http.Request) {
				for _, one := range c.Policy {
					w.Header().Add("Content-Security-Policy", placed(one))
				}
				body := c.Body
				if !strings.HasPrefix(body, "<body") {
					body = "<body><p>" + body
				}
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte(placed("<!DOCTYPE html><html><head><title>ran</title>" + c.Head + "</head>" + body)))
			})
			var asked sync.Map
			counted := func(where string, by http.Handler) *httptest.Server {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					asked.Store(where+r.URL.Path, true)
					by.ServeHTTP(w, r)
				}))
				t.Cleanup(server.Close)

				return server
			}
			near, far = counted("near", home), counted("far", scripts("far-m"))

			s := visit(t, &site{Server: near, asked: map[string]int{}})
			ran := func() string {
				words := strings.Fields(s.eval(`document.title`))[1:]
				slices.Sort(words)

				return strings.Join(words, " ")
			}
			s.frames("the page's load", func() bool { return s.eval(`document.readyState`) == "complete" })
			for left := 200; left > 0 && ran() != c.Ran; left-- {
				s.turn()
			}
			for range 5 {
				s.turn()
			}

			assert.Equal(t, c.Ran, ran(), "%v", s.console)
			for path, word := range map[string]string{"near/a.js": "a", "near/m2.js": "m2", "far/b.js": "b"} {
				if _, sent := asked.Load(path); !slices.Contains(strings.Fields(c.Ran), word) {
					assert.False(t, sent, "%s was asked for, and does not run", path)
				}
			}
		})
	}
}

// The Console's line runs whatever the policy, and an eval in it is held, as Chrome's DevTools ask for it.
func TestTheConsolesLineRunsUnderAPolicyThatHoldsText(t *testing.T) {
	near := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Security-Policy", "script-src 'nonce-N'")
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!DOCTYPE html><title>held</title><script nonce="N">
			const real = eval;
			window.tries = () => { try { return real("'got in'"); } catch (e) { return e.name; } };
			window.eval = () => "the page's own";
			Object.defineProperty(window, "asked", { get: tries });
		</script>`))
	}))
	t.Cleanup(near.Close)
	s := visit(t, &site{Server: near, asked: map[string]int{}})

	const refused = "Uncaught EvalError: Evaluating a string as JavaScript violates the following Content Security " +
		"Policy directive because 'unsafe-eval' is not an allowed source of script: script-src 'nonce-N'\"."
	for _, c := range []struct{ typed, want string }{
		{`1 + 1`, "2"},
		{`let kept = 3`, "undefined"},
		{`kept + 1`, "4"},
		{`real("1")`, refused},
		{`new Function("1")`, refused},
		{`tries()`, `"EvalError"`},
		{`asked`, `"EvalError"`},
		{`this is no code`, "Uncaught SyntaxError: Unexpected identifier 'is'"},
		{`tries()`, `"EvalError"`},
		{`Object.keys(window).filter((name) => name.startsWith("__light")).length`, "0"},
	} {
		got, err := s.rt.Evaluate(c.typed)
		if err != nil {
			got = err.Error()
		}
		assert.Equal(t, c.want, got, c.typed)
	}
}

// turn has a frame go by.
func (s *scripted) turn() {
	s.rt.Frame()
	s.layout()
	time.Sleep(2 * time.Millisecond)
}
