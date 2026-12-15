package web //nolint:testpackage // the loader's preloads are unexported

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lantervale/light/pkg/fetch"
)

// held is a server whose page sends its head, then holds its body until
// what the head links to was asked for, or holdAtMost passed: late
// tells which.
type held struct {
	mu     sync.Mutex
	counts map[string]int
	asked  chan struct{}
	once   sync.Once
	late   bool
}

// holdAtMost is how long the page waits for what its head links to.
const holdAtMost = 5 * time.Second

func (h *held) serve(t *testing.T) *httptest.Server {
	t.Helper()
	h.counts, h.asked = map[string]int{}, make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		// A head longer than what light reads of an answer to tell its kind
		// (sniffed), as a page's is.
		_, _ = fmt.Fprint(w, `<!doctype html><title>Held</title>`+
			`<link rel="stylesheet" href="skin/a.css"><script src="skin/a.js"></script>`+
			"<!--"+strings.Repeat(" ", 2*sniffed)+"-->")
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
		select {
		case <-h.asked:
		case <-time.After(holdAtMost):
			h.mu.Lock()
			h.late = true
			h.mu.Unlock()
		}
		_, _ = fmt.Fprint(w, `<body><p id="p">done</p></body>`)
	})
	mux.HandleFunc("/skin/", func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		h.counts[r.URL.Path]++
		both := h.counts["/skin/a.css"] > 0 && h.counts["/skin/a.js"] > 0
		h.mu.Unlock()
		if both {
			h.once.Do(func() { close(h.asked) })
		}
		if r.URL.Path == "/skin/a.css" {
			w.Header().Set("Content-Type", "text/css")
			_, _ = fmt.Fprint(w, `p { margin-left: 7px }`)
			return
		}
		w.Header().Set("Content-Type", "text/javascript")
		_, _ = fmt.Fprint(w, `var loaded = true`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestWhatAPagesHeadLinksToIsAskedForWhileItsBodyStillComes(t *testing.T) {
	var h held
	srv := h.serve(t)
	nothing := func(string) {}
	l := &Loader{Client: fetch.New(nil), Scripts: true}
	page := l.Load(t.Context(), srv.URL+"/", Links{Open: nothing, Over: nothing})
	if page.Err != nil {
		t.Fatal(page.Err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.late {
		t.Error("the page's sheet and script were asked for only once its body was read whole")
	}
	if h.counts["/skin/a.css"] != 1 || h.counts["/skin/a.js"] != 1 {
		t.Errorf("the sheet was asked for %d times, the script %d", h.counts["/skin/a.css"], h.counts["/skin/a.js"])
	}
	if len(page.Scripts) != 1 || page.Scripts[0].Source != "var loaded = true" {
		t.Errorf("the page's scripts are %+v", page.Scripts)
	}
	if !takes(page, "margin-left: 7px") {
		t.Error("the page does not take its sheet")
	}
}

// takes reports whether one of page's sheets holds text.
func takes(page *Page, text string) bool {
	for _, s := range page.Doc.StyleSheets() {
		if strings.Contains(s.Text(), text) {
			return true
		}
	}
	return false
}
