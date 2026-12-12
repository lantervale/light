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
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/lantervale/light/pkg/fetch"
)

// Scheme is the scheme of a file's address.
const Scheme = "file"

// windows is the system whose paths have drives and backslashes, as
// runtime.GOOS names it.
const windows = "windows"

// Address is the file:// address of the file at path. On Windows the
// drive follows the third slash, as file:///C:/Users/me/page.html, and
// a network path's server is the host, as file://server/share/page.html.
func Address(path string) string { return address(path, runtime.GOOS == windows) }

func address(path string, onWindows bool) string {
	if !onWindows {
		at := url.URL{Scheme: Scheme, Path: path}
		return at.String()
	}
	slashed := strings.ReplaceAll(path, `\`, "/")
	if shared, ok := strings.CutPrefix(slashed, "//"); ok {
		server, rest, _ := strings.Cut(shared, "/")
		at := url.URL{Scheme: Scheme, Host: server, Path: "/" + rest}
		return at.String()
	}
	if hasDrive(slashed) {
		slashed = "/" + slashed
	}
	at := url.URL{Scheme: Scheme, Path: slashed}

	return at.String()
}

// hasDrive reports whether a path begins with a drive, as C:.
func hasDrive(path string) bool {
	if len(path) < 2 || path[1] != ':' {
		return false
	}
	letter := path[0]

	return letter >= 'a' && letter <= 'z' || letter >= 'A' && letter <= 'Z'
}

// PathOf is the path of the file address names, false for an address
// that is not a file's. On Windows the drive after the third slash is
// read back, and so is one written as the host (file://C:/…), and a
// host that is no drive is a network path's server.
func PathOf(address string) (string, bool) {
	at, err := url.Parse(address)
	if err != nil {
		return "", false
	}
	return pathOf(at, runtime.GOOS == windows)
}

func pathOf(at *url.URL, onWindows bool) (string, bool) {
	if at.Scheme != Scheme {
		return "", false
	}
	path := at.Path
	if !onWindows {
		return path, path != ""
	}
	switch {
	case hasDrive(at.Host):
		path = at.Host + path
	case at.Host != "" && at.Host != "localhost":
		path = "//" + at.Host + path
	case strings.HasPrefix(path, "/") && hasDrive(path[1:]):
		path = path[1:]
	}
	path = strings.ReplaceAll(path, "/", `\`)

	return path, path != ""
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
	path, named := pathOf(req.URL, runtime.GOOS == windows)
	if !named {
		return nil, fmt.Errorf("%s names no file", req.URL)
	}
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
