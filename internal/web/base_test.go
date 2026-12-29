package web //nolint:testpackage // reads the builder's own fetchers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
)

// askedSite is a server that gives markup at /dir/page, and keeps the
// paths asked for.
type askedSite struct {
	*httptest.Server

	mu    sync.Mutex
	paths []string
}

func siteOf(t *testing.T, markup string) *askedSite {
	t.Helper()
	site := &askedSite{}
	site.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dir/page" {
			w.Header().Set("Content-Type", "text/html")
			_, _ = fmt.Fprint(w, markup)
			return
		}

		site.mu.Lock()
		site.paths = append(site.paths, r.URL.Path)
		site.mu.Unlock()

		kind := "text/css"
		if strings.HasSuffix(r.URL.Path, ".js") {
			kind = "text/javascript"
		}
		w.Header().Set("Content-Type", kind)
	}))
	t.Cleanup(site.Close)
	return site
}

func (s *askedSite) asked() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	paths := slices.Clone(s.paths)
	slices.Sort(paths)
	return paths
}

func loadedWith(t *testing.T, site *askedSite) *Page {
	t.Helper()
	loader := &Loader{Client: fetch.New(nil), Scripts: true}
	page := loader.Load(t.Context(), site.URL+"/dir/page", Links{})
	if page.Err != nil {
		t.Fatal(page.Err)
	}
	return page
}

func TestWhatAPageLinksToIsReadFromItsBase(t *testing.T) {
	const linking = `<link rel="icon" href="i.png"><link rel="stylesheet" href="a.css"><script src="a.js"></script>`
	for name, c := range map[string]struct {
		markup, want string
	}{
		"none": {
			linking,
			"/dir/a.css /dir/a.js /dir/i.png /favicon.ico",
		},
		"one": {
			`<base href="/skin/">` + linking,
			"/favicon.ico /skin/a.css /skin/a.js /skin/i.png",
		},
		"relative": {
			`<base href="in/">` + linking,
			"/dir/in/a.css /dir/in/a.js /dir/in/i.png /favicon.ico",
		},
		"the first counts": {
			`<base target="_top"><base href="/one/"><base href="/two/">` + linking,
			"/favicon.ico /one/a.css /one/a.js /one/i.png",
		},
		"no address": {
			`<base href="data:text/css,"><base href="/two/">` + linking,
			"/dir/a.css /dir/a.js /dir/i.png /favicon.ico",
		},
		"in a template": {
			`<template><base href="/not/"></template>` + linking,
			"/dir/a.css /dir/a.js /dir/i.png /favicon.ico",
		},
		"after a stylesheet": {
			`<link rel="stylesheet" href="b.css"><base href="/skin/"><script src="a.js"></script>`,
			"/dir/b.css /favicon.ico /skin/a.js",
		},
	} {
		t.Run(name, func(t *testing.T) {
			site := siteOf(t, "<!DOCTYPE html>"+c.markup)
			loadedWith(t, site)
			if got := strings.Join(site.asked(), " "); got != c.want {
				t.Errorf("the page asked for %s, want each once: %s", got, c.want)
			}
		})
	}
}

func TestAPageWithABaseKeepsItsOwnAddress(t *testing.T) {
	site := siteOf(t, `<!DOCTYPE html><base href="https://other.test/skin/">`)
	page := loadedWith(t, site)
	if got := page.Base.String(); got != site.URL+"/dir/page" {
		t.Errorf("the page is said to be at %s", got)
	}
	if got := page.References().String(); got != "https://other.test/skin/" {
		t.Errorf("its references are read from %s", got)
	}

	b := page.Tree.b
	for reference, want := range map[string]string{
		"next": "https://other.test/skin/next",
		"#top": "https://other.test/skin/#top",
		"/a":   "https://other.test/a",
	} {
		if got := b.destination(reference); got != want {
			t.Errorf("%q leads to %s, want %s", reference, got, want)
		}
	}
	if got := b.origin(); got != site.URL {
		t.Errorf("its forms say they are from %s", got)
	}
}

func TestAFormWithNoActionIsSentToItsPageNotItsBase(t *testing.T) {
	site := siteOf(t, `<!DOCTYPE html><base href="/skin/"><form id="own"></form><form id="named" action="go"></form>`)
	page := loadedWith(t, site)
	for id, want := range map[string]string{"own": "/dir/page", "named": "/skin/go"} {
		sent, err := page.Tree.b.submission(page.Doc.ByID(id), nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.TrimSuffix(sent.Address, "?"); got != site.URL+want {
			t.Errorf("the form %s is sent to %s, want %s", id, got, want)
		}
	}
}

func TestReferencesFollowTheBaseAScriptMakes(t *testing.T) {
	site := siteOf(t, `<!DOCTYPE html><head></head><p>words`)
	page := loadedWith(t, site)
	tree := page.Tree
	reads := func(step, want string) {
		t.Helper()
		if got := page.References().String(); got != site.URL+want {
			t.Errorf("%s, references are read from %s, want %s", step, got, want)
		}
	}
	head := firstUnder(tree.Root(), func(n *webdom.Node) bool { return webdom.AtomOf(n) == atom.Head })
	made := func(href string) *webdom.Node {
		return &webdom.Node{Type: webdom.KindElement, DataAtom: atom.Base, Data: "base",
			Attr: []html.Attribute{{Key: "href", Val: href}}}
	}

	reads("with no base", "/dir/page")
	second := made("/second/")
	tree.Insert(head, second, nil)
	reads("with a base put in", "/second/")
	first := made("/first/")
	tree.Insert(head, first, second)
	reads("with another before it", "/first/")
	tree.SetAttr(first, "href", "/renamed/")
	reads("with its href changed", "/renamed/")
	tree.Remove(first)
	reads("with the first taken out", "/second/")
	tree.Remove(second)
	reads("with both taken out", "/dir/page")
}

func TestASrcdocReadsFromTheBaseOfItsHolder(t *testing.T) {
	site := siteOf(t, `<!DOCTYPE html><base href="/skin/">`)
	holder := loadedWith(t, site)
	loader := &Loader{Client: fetch.New(nil), Frame: &Frame{Top: holder.Base}}

	page := loader.Inline(t.Context(), holder, `<p>`, Links{})
	if got := page.References().String(); got != site.URL+"/skin/" || page.Base != holder.Base {
		t.Errorf("the srcdoc, at %v, reads from %s", page.Base, got)
	}
	page = loader.Inline(t.Context(), holder, `<base href="deep/">`, Links{})
	if got := page.References().String(); got != site.URL+"/skin/deep/" {
		t.Errorf("the srcdoc with a base of its own reads from %s", got)
	}
}
