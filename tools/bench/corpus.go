package main

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Kind is what a page of the corpus is: a site recorded with tools/replay
// and served again from the recording, ember's kit pages exported as HTML
// files, or light's own developer tools over a page.
type Kind string

const (
	KindRecorded Kind = "recorded"
	KindKit      Kind = "kit"
	KindDevtools Kind = "devtools"
)

// Page is one page of the corpus: its name, the address light opens, the
// hosts the recording answers for, with every name under them, and
// Recording the folder of the corpus its recording is in, the page's own
// name unless it shares another page's.
type Page struct {
	Name      string
	Kind      Kind
	URL       string
	Hosts     []string
	Recording string
	// Paths are the pages measured under the name, when more than the
	// URL: the kit pages the bench runs its scenarios on.
	Paths []string
}

// corpus is the fixed set of pages the bench measures, the strategy's
// (ember#748): Wikipedia's home page, a long Wikipedia article, a GitHub
// repository page, ember's kit pages and light's developer tools.
func corpus() []Page {
	wikipedia := []string{"wikipedia.org", "wikimedia.org"}
	github := []string{"github.com", "githubassets.com", "githubusercontent.com"}
	kit := []string{kitHost}

	pages := []Page{
		{Name: "wikipedia-home", Kind: KindRecorded, URL: "https://en.wikipedia.org/wiki/Main_Page", Hosts: wikipedia},
		{Name: "wikipedia-article", Kind: KindRecorded, URL: "https://en.wikipedia.org/wiki/World_War_II", Hosts: wikipedia},
		{Name: "github-repo", Kind: KindRecorded, URL: "https://github.com/golang/go", Hosts: github},
		{
			Name:  "kit",
			Kind:  KindKit,
			URL:   "https://" + kitHost + "/",
			Hosts: kit,
			Paths: []string{"/kit-09-button.html", "/kit-22-form.html", "/kit-24-table.html"},
		},
		{
			Name:      "devtools",
			Kind:      KindDevtools,
			URL:       "https://en.wikipedia.org/wiki/Main_Page",
			Hosts:     wikipedia,
			Recording: "wikipedia-home",
		},
	}
	for i := range pages {
		if pages[i].Recording == "" {
			pages[i].Recording = pages[i].Name
		}
	}

	return pages
}

// recordings are the pages whose recording is their own, each once.
func recordings(pages []Page) []Page {
	var own []Page
	for _, p := range pages {
		if p.Recording == p.Name {
			own = append(own, p)
		}
	}

	return own
}

// pageNamed is the page of the corpus called name.
func pageNamed(name string) (Page, error) {
	for _, p := range corpus() {
		if p.Name == name {
			return p, nil
		}
	}

	return Page{}, fmt.Errorf("bench: no page of the corpus is called %q", name)
}

// hostMap is the --host-map a light takes to find the page's hosts at
// address, the replay server's: name=address, a semicolon apart.
func hostMap(p Page, address string) string {
	entries := make([]string, len(p.Hosts))
	for i, host := range p.Hosts {
		entries[i] = host + "=" + address
	}

	return strings.Join(entries, ";")
}

// checkCorpus says what is wrong with the corpus: a name used twice, a
// recorded page without hosts, or an address that is none.
func checkCorpus(pages []Page) error {
	seen := map[string]bool{}
	for _, p := range pages {
		if seen[p.Name] {
			return fmt.Errorf("bench: two pages are called %q", p.Name)
		}
		seen[p.Name] = true

		if len(p.Hosts) == 0 {
			return fmt.Errorf("bench: %s names no host", p.Name)
		}
		parsed, err := url.Parse(p.URL)
		if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
			return fmt.Errorf("bench: %s has no https address: %q", p.Name, p.URL)
		}
		if !underHosts(parsed.Hostname(), p.Hosts) {
			return fmt.Errorf("bench: %s is at %s, under none of its hosts", p.Name, parsed.Hostname())
		}
	}
	if len(pages) == 0 {
		return errors.New("bench: the corpus is empty")
	}

	return nil
}

// underHosts reports whether name is one of hosts or a name under one.
func underHosts(name string, hosts []string) bool {
	for _, host := range hosts {
		if name == host || strings.HasSuffix(name, "."+host) {
			return true
		}
	}

	return false
}

// measured are the addresses the scenarios run on for p, each with the
// name it is reported under: the page's own, or its Paths under it.
func measured(p Page) []target {
	if len(p.Paths) == 0 {
		return []target{{Name: p.Name, URL: p.URL, Page: p}}
	}

	base := strings.TrimSuffix(p.URL, "/")
	targets := make([]target, 0, len(p.Paths))
	for _, path := range p.Paths {
		name := strings.TrimSuffix(strings.TrimPrefix(path, "/"), ".html")
		targets = append(targets, target{Name: p.Name + "/" + name, URL: base + path, Page: p})
	}

	return targets
}

// target is one address the scenarios run on, under its name.
type target struct {
	Name string
	URL  string
	Page Page
}
