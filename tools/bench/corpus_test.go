package main

import (
	"testing"
)

func TestTheCorpusIsTheStrategysFivePages(t *testing.T) {
	pages := corpus()

	err := checkCorpus(pages)

	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 5 {
		t.Fatalf("%d pages, want 5", len(pages))
	}
	for _, name := range []string{"wikipedia-home", "wikipedia-article", "github-repo", "kit", "devtools"} {
		if _, err = pageNamed(name); err != nil {
			t.Error(err)
		}
	}
	if own := recordings(pages); len(own) != 4 {
		t.Errorf("%d recordings, want 4: the devtools page is on the home page's", len(own))
	}
	devtools, _ := pageNamed("devtools")
	if devtools.Recording != "wikipedia-home" {
		t.Errorf("devtools recording %q", devtools.Recording)
	}
}

func TestACorpusIsRefusedForANameTwiceAMissingHostOrAPlainAddress(t *testing.T) {
	for _, c := range []struct {
		what  string
		pages []Page
	}{
		{"a name twice", []Page{
			{Name: "a", URL: "https://a.test/", Hosts: []string{"a.test"}},
			{Name: "a", URL: "https://a.test/", Hosts: []string{"a.test"}},
		}},
		{"no host", []Page{{Name: "a", Kind: KindRecorded, URL: "https://a.test/"}}},
		{"a plain address", []Page{{Name: "a", Kind: KindRecorded, URL: "http://a.test/", Hosts: []string{"a.test"}}}},
		{"an address under no host", []Page{
			{Name: "a", Kind: KindRecorded, URL: "https://b.test/", Hosts: []string{"a.test"}},
		}},
		{"nothing", nil},
	} {
		if err := checkCorpus(c.pages); err == nil {
			t.Errorf("%s: accepted", c.what)
		}
	}
}

func TestAHostMapNamesEveryHostAtTheReplayServer(t *testing.T) {
	page := Page{Hosts: []string{"wikipedia.org", "wikimedia.org"}}

	got := hostMap(page, "127.0.0.1:8453")

	if got != "wikipedia.org=127.0.0.1:8453;wikimedia.org=127.0.0.1:8453" {
		t.Errorf("host map %q", got)
	}
}

func TestANameUnderAHostIsUnderIt(t *testing.T) {
	hosts := []string{"github.com", "githubassets.com"}

	under := underHosts("avatars.githubusercontent.com", []string{"githubusercontent.com"})
	if !underHosts("github.com", hosts) || !under {
		t.Error("a host and a name under it are under the hosts")
	}
	if underHosts("notgithub.com", hosts) {
		t.Error("a name only ending in a host's letters is not under it")
	}
}

func TestTheKitPagesAreMeasuredEachUnderTheirName(t *testing.T) {
	kit, _ := pageNamed("kit")
	home, _ := pageNamed("wikipedia-home")

	targets := measured(kit)
	one := measured(home)

	if len(targets) != 3 || targets[0].Name != "kit/kit-09-button" ||
		targets[0].URL != "https://kit.ember.test/kit-09-button.html" {
		t.Errorf("kit targets %+v", targets)
	}
	if len(one) != 1 || one[0].Name != "wikipedia-home" || one[0].URL != home.URL {
		t.Errorf("a page without paths is its own target: %+v", one)
	}
}
