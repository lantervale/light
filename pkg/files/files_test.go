package files_test

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/files"
)

// web answers every request of the web with its address.
type web struct{}

func (web) RoundTrip(r *http.Request) (*http.Response, error) {
	body := io.NopCloser(strings.NewReader("web " + r.URL.String()))
	return &http.Response{StatusCode: http.StatusOK, Body: body, Request: r}, nil
}

// folder is a folder of a page, its picture beside it, a page below it
// and a secret above it.
func folder(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("secret.txt", "secret")
	page := write("site/index.html", "<title>Mine</title>")
	write("site/art/tree.svg", "<svg/>")
	return root, page
}

func get(ctx context.Context, t *testing.T, tr http.RoundTripper, address string) (int, string, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := tr.RoundTrip(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body), nil
}

func TestAFileIsServedOnlyWithinAFolderThePersonChose(t *testing.T) {
	root, page := folder(t)
	tr := &files.Transport{Base: web{}}
	address := files.Address(page)
	if _, _, err := get(t.Context(), t, tr, address); err == nil {
		t.Fatal("a file nobody chose is served")
	}
	tr.Choose(page)
	for _, c := range []struct {
		path, want string
	}{
		{page, "<title>Mine</title>"},
		{filepath.Join(root, "site", "art", "tree.svg"), "<svg/>"},
	} {
		status, body, err := get(t.Context(), t, tr, files.Address(c.path))
		if err != nil || status != http.StatusOK || body != c.want {
			t.Errorf("%s: %d %q %v", c.path, status, body, err)
		}
	}
	for _, refused := range []string{filepath.Join(root, "secret.txt"), filepath.Join(root, "site", "art")} {
		if _, _, err := get(t.Context(), t, tr, files.Address(refused)); err == nil {
			t.Errorf("%s is served", refused)
		}
	}
	_, body, err := get(t.Context(), t, tr, "https://example.test/")
	if err != nil || body != "web https://example.test/" {
		t.Errorf("the web is answered %q %v", body, err)
	}
}

func TestAPageOfTheWebReachesNoFile(t *testing.T) {
	_, page := folder(t)
	tr := &files.Transport{Base: web{}}
	tr.Choose(page)
	address := files.Address(page)
	web, _ := url.Parse("https://example.test/")
	local, _ := url.Parse(address)
	for _, c := range []struct {
		name   string
		ctx    context.Context
		served bool
	}{
		{"the person's own navigation", t.Context(), true},
		{"a file page's picture", fetch.By(t.Context(), local), true},
		{"a navigation a file page opened", files.OpenedBy(t.Context(), address), true},
		{"a web page's picture", fetch.By(t.Context(), web), false},
		{"a navigation a web page opened", files.OpenedBy(t.Context(), "https://example.test/"), false},
	} {
		_, _, err := get(c.ctx, t, tr, address)
		if served := err == nil; served != c.served {
			t.Errorf("%s: served %v (%v), want %v", c.name, served, err, c.served)
		}
	}
}
