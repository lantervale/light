package web //nolint:testpackage // uses the package's unexported test helpers (answers, typed)

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/httpcache"
)

// fontFor is the font at address as loader gives it to the page at page,
// "" when it cannot.
func fontFor(t *testing.T, loader *Loader, page, address string) string {
	t.Helper()
	by, err := url.Parse(page)
	if err != nil {
		t.Fatal(err)
	}

	ctx := fetch.By(t.Context(), by)
	if held, ok := loader.HeldFont(ctx, address); ok {
		return string(held)
	}
	body, err := loader.Font(ctx, address, page, "")
	if err != nil {
		return ""
	}
	return string(body)
}

func TestAFreshFontIsAskedForOnceByThePagesOfASite(t *testing.T) {
	fresh := map[string]string{"Cache-Control": "max-age=60"}
	srv, seen := answers(t, map[string]answer{
		"/fresh.ttf": {header: fresh, body: "font"},
		"/plain.ttf": {body: "font"},
		"/moved.ttf": moved(http.StatusFound, "/fresh.ttf"),
		"/gone.ttf":  {status: http.StatusNotFound, header: fresh},
	})

	top, err := url.Parse("https://news.test/")
	if err != nil {
		t.Fatal(err)
	}
	tab := func(l *Loader) { l.Frame = nil }
	framed := func(l *Loader) { l.Frame = &Frame{Top: top} }
	opaque := func(l *Loader) { l.Frame = &Frame{Top: top, Opaque: true} }

	for name, c := range map[string]struct {
		as            func(*Loader)
		first, second string
		font          string
		asked         int
	}{
		"two pages of a site":     {tab, "https://a.test/", "https://a.test/two", "/fresh.ttf", 1},
		"pages of two sites":      {tab, "https://a.test/", "https://b.test/", "/fresh.ttf", 2},
		"no freshness said":       {tab, "https://a.test/", "https://a.test/two", "/plain.ttf", 2},
		"a font that moved":       {tab, "https://a.test/", "https://a.test/two", "/moved.ttf", 4},
		"a font that is gone":     {tab, "https://a.test/", "https://a.test/two", "/gone.ttf", 2},
		"frames of one document":  {framed, "https://ads.test/", "https://ads.test/two", "/fresh.ttf", 1},
		"frames without origin":   {opaque, "https://ads.test/", "https://ads.test/two", "/fresh.ttf", 2},
		"files of the computer's": {tab, "file:///one.html", "file:///one.html", "/fresh.ttf", 2},
	} {
		seen.Lock()
		seen.paths = nil
		seen.Unlock()

		loader := &Loader{
			Client: fetch.New(nil),
			Fonts:  httpcache.New(1<<20, time.Now),
		}
		c.as(loader)
		one := fontFor(t, loader, c.first, srv.URL+c.font)
		two := fontFor(t, loader, c.second, srv.URL+c.font)

		if one != two {
			t.Errorf("%s: the font is %q, then %q", name, one, two)
		}
		seen.Lock()
		if len(seen.paths) != c.asked {
			t.Errorf("%s: the server was asked %v, want %d requests", name, seen.paths, c.asked)
		}
		seen.Unlock()
	}
}

func TestAFontOfAFrameIsNotKeptForTheSameFrameInAnotherSite(t *testing.T) {
	srv, seen := answers(t, map[string]answer{
		"/fresh.ttf": {header: map[string]string{"Cache-Control": "max-age=60"}, body: "font"},
	})
	fonts := httpcache.New(1<<20, time.Now)

	for _, site := range []string{"https://news.test/", "https://shop.test/"} {
		top, err := url.Parse(site)
		if err != nil {
			t.Fatal(err)
		}
		loader := &Loader{Client: fetch.New(nil), Fonts: fonts, Frame: &Frame{Top: top}}
		if got := fontFor(t, loader, "https://ads.test/", srv.URL+"/fresh.ttf"); got != "font" {
			t.Errorf("in %s the font is %q", site, got)
		}
	}

	seen.Lock()
	defer seen.Unlock()
	if len(seen.paths) != 2 {
		t.Errorf("the server was asked %v: a site can tell that the other was visited", seen.paths)
	}
}
