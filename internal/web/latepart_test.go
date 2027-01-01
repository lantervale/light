package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/fetch"
)

// ending is a context that ends with why when a test says so.
type ending struct {
	context.Context //nolint:containedctx // it is the context a test ends

	once sync.Once
	done chan struct{}
	why  error
}

func endingWith(t *testing.T, why error) *ending {
	t.Helper()

	return &ending{
		Context: t.Context(),
		done:    make(chan struct{}),
		why:     why,
	}
}

func (e *ending) end() { e.once.Do(func() { close(e.done) }) }

func (e *ending) Done() <-chan struct{} { return e.done }

func (e *ending) Deadline() (time.Time, bool) { return time.Time{}, false }

func (e *ending) Err() error {
	select {
	case <-e.done:
		return e.why
	default:
		return nil
	}
}

// stuckAt serves markup at / and never answers what is asked at path, which ends ctx.
func stuckAt(t *testing.T, path, markup string, ctx *ending) string {
	t.Helper()

	over := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case path:
			ctx.end()
			<-over
		case "/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(markup))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(over) })

	return server.URL + "/"
}

func TestAPageOpensWithoutWhatDidNotComeInTime(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name   string
		path   string
		markup string
	}{
		{"a sheet", "/late.css", `<link rel="stylesheet" href="late.css"><p id="text">text`},
		{"a script", "/late.js", `<script src="late.js"></script><p id="text">text`},
		{"its icon", "/favicon.ico", `<p id="text">text`},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			ctx := endingWith(t, context.DeadlineExceeded)
			address := stuckAt(t, c.path, c.markup, ctx)
			loader := &web.Loader{Client: fetch.New(nil), Scripts: true}
			nothing := func(string) {}

			page := loader.Load(ctx, address, web.Links{Open: nothing, Over: nothing})

			require.NoError(t, page.Err)
			assert.NotNil(t, page.Doc.ByID("text"))
		})
	}
}

func TestAPageStoppedWhileItsSheetIsAwaitedDoesNotOpen(t *testing.T) {
	t.Parallel()

	ctx := endingWith(t, context.Canceled)
	address := stuckAt(t, "/late.css", `<link rel="stylesheet" href="late.css"><p>text`, ctx)
	loader := &web.Loader{Client: fetch.New(nil)}
	nothing := func(string) {}

	page := loader.Load(ctx, address, web.Links{Open: nothing, Over: nothing})

	assert.ErrorIs(t, page.Err, context.Canceled)
}
