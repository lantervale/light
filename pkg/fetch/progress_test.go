package fetch_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/pkg/fetch"
)

// gone is what a Call's Sending was told.
type gone struct {
	mu   sync.Mutex
	told []int64
}

func (g *gone) sending(n int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.told = append(g.told, n)
}

func (g *gone) all() []int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]int64{}, g.told...)
}

func pageAt(t *testing.T, address string) *url.URL {
	t.Helper()
	page, err := url.Parse(address + "/page")
	require.NoError(t, err)
	return page
}

func TestScriptTellsOfAnAnswerAsItComes(t *testing.T) {
	next := make(chan bool)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "6")
		w.WriteHeader(http.StatusTeapot)
		flusher, _ := w.(http.Flusher)
		flusher.Flush()
		for _, part := range []string{"ab", "cd", "ef"} {
			<-next
			_, _ = io.WriteString(w, part)
			flusher.Flush()
		}
	}))
	defer srv.Close()
	var told []string
	reading := func(head *fetch.Result, read []byte) {
		assert.Equal(t, http.StatusTeapot, head.Status)
		assert.Equal(t, "6", head.Header.Get("Content-Length"))
		assert.Equal(t, fetch.Basic, head.Kind)
		told = append(told, string(read))
		if len(told) < 4 {
			next <- true
		}
	}

	got, err := fetch.New(nil).Script(context.Background(),
		fetch.Call{Method: "GET", Address: srv.URL, Page: pageAt(t, srv.URL), Reading: reading})

	require.NoError(t, err)
	assert.Equal(t, []string{"", "ab", "abcd", "abcdef"}, told)
	assert.Equal(t, "abcdef", string(got.Body))
}

func TestWhatWasReadStaysAsItWasTold(t *testing.T) {
	whole := bytes.Repeat([]byte("0123456789"), 50_000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(whole) }))
	defer srv.Close()
	var parts [][]byte
	reading := func(_ *fetch.Result, read []byte) { parts = append(parts, read) }

	got, err := fetch.New(nil).Script(context.Background(),
		fetch.Call{Method: "GET", Address: srv.URL, Page: pageAt(t, srv.URL), Reading: reading})

	require.NoError(t, err)
	assert.True(t, bytes.Equal(whole, got.Body))
	for _, part := range parts {
		assert.True(t, bytes.HasPrefix(whole, part))
	}
}

func TestScriptTellsOfItsBodyAsItGoes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/moved" {
			http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
			return
		}
		body, _ := io.ReadAll(r.Body)
		assert.Equal(t, int64(len(body)), r.ContentLength)
		_, _ = w.Write(body)
	}))
	defer srv.Close()
	body := strings.Repeat("b", 200_000)
	for _, path := range []string{"/", "/moved"} {
		t.Run(path, func(t *testing.T) {
			g := &gone{}

			got, err := fetch.New(nil).Script(context.Background(), fetch.Call{Method: "POST", Address: srv.URL + path,
				Page: pageAt(t, srv.URL), Body: []byte(body), Sending: g.sending})

			require.NoError(t, err)
			assert.Equal(t, body, string(got.Body))
			told := g.all()
			require.NotEmpty(t, told)
			assert.IsIncreasing(t, append([]int64{0}, told...))
			assert.Equal(t, int64(len(body)), told[len(told)-1])
		})
	}
}

func TestAnUploadListenedToIsAskedForFirst(t *testing.T) {
	var mu sync.Mutex
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		methods = append(methods, r.Method)
		mu.Unlock()
		w.Header().Set("Access-Control-Allow-Origin", "*")
	}))
	defer srv.Close()
	for name, c := range map[string]struct {
		sending func(int64)
		want    []string
	}{
		"listened to": {func(int64) {}, []string{"OPTIONS", "POST"}},
		"not":         {nil, []string{"POST"}},
	} {
		t.Run(name, func(t *testing.T) {
			methods = nil

			_, err := fetch.New(nil).Script(context.Background(), fetch.Call{Method: "POST", Address: srv.URL,
				Page: pageAt(t, "http://other.test"), Body: []byte("abc"), Sending: c.sending})

			require.NoError(t, err)
			assert.Equal(t, c.want, methods)
		})
	}
}
