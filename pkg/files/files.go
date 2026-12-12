// Package files serves the files of this machine a person chose to open
// in light: a file of a folder they chose, or below it, and only to them
// or to a page that is such a file, never to a page of the web.
package files

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/lantervale/light/pkg/fetch"
)

// Scheme is the scheme of a file's address.
const Scheme = "file"

// Address is the file:// address of the file at path.
func Address(path string) string {
	address := url.URL{Scheme: Scheme, Path: filepath.ToSlash(path)}
	return address.String()
}

// Is reports whether address is a file's.
func Is(address string) bool { return strings.HasPrefix(address, Scheme+"://") }

// Transport serves the file:// requests within the folders chosen and
// gives every other to Base.
type Transport struct {
	Base http.RoundTripper

	mu      sync.Mutex
	folders []string
}

// Choose lets the folder of the file at path be read, and what is below
// it: the person chose that file.
func (t *Transport) Choose(path string) {
	folder := filepath.Dir(filepath.Clean(path))
	t.mu.Lock()
	defer t.mu.Unlock()
	t.folders = append(t.folders, folder)
}

// Chosen reports whether the file at path is within a folder chosen.
func (t *Transport) Chosen(path string) bool {
	path = filepath.Clean(path)
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, folder := range t.folders {
		inside, err := filepath.Rel(folder, path)
		if err == nil && inside != ".." && !strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

type openerKey struct{}

// OpenedBy is ctx for a navigation the page at from opened: a link it
// holds, a script's move, a form it sends.
func OpenedBy(ctx context.Context, from string) context.Context {
	return context.WithValue(ctx, openerKey{}, from)
}

// errOfTheWeb is a file asked for by a page of the web.
var errOfTheWeb = errors.New("a page of the web opens no file of this machine")

// asker is the page that asks for a request: the page whose resource it
// is, else the page that opened the navigation, "" for the person's own.
func asker(ctx context.Context) string {
	if page := fetch.PageOf(ctx); page != nil {
		return page.String()
	}
	from, _ := ctx.Value(openerKey{}).(string)
	return from
}

// RoundTrip answers a file within a folder chosen to the person and to a
// page that is a file, and gives every request of the web to Base.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != Scheme {
		return t.base().RoundTrip(req)
	}
	if from := asker(req.Context()); from != "" && !Is(from) {
		return nil, errOfTheWeb
	}
	path := filepath.FromSlash(req.URL.Path)
	if !t.Chosen(path) {
		return nil, fmt.Errorf("%s is not within a folder you opened a file of", path)
	}
	info, err := os.Stat(path) //nolint:gosec // within a folder the person chose: Chosen above
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a folder", path)
	}
	file, err := os.Open(path) //nolint:gosec // within a folder the person chose: Chosen above
	if err != nil {
		return nil, err
	}
	header := http.Header{}
	header.Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	if media := mime.TypeByExtension(filepath.Ext(path)); media != "" {
		header.Set("Content-Type", media)
	}

	return &http.Response{
		Status:        "200 OK",
		StatusCode:    http.StatusOK,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        header,
		Body:          file,
		ContentLength: info.Size(),
		Request:       req,
	}, nil
}

func (t *Transport) base() http.RoundTripper {
	if t.Base == nil {
		return http.DefaultTransport
	}
	return t.Base
}
