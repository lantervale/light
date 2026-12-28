//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its frames

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/input"
)

const codeTop = "https://site.test/"

// codeLinks is a page whose links hold code, with a frame of its own
// site, one of another site and one whose sandbox runs no script.
func codeLinks(t *testing.T) *shown {
	t.Helper()
	const links = `<body style="margin:0">
		<a id="code" href="javascript:document.getElementById('said').append('ran ')">run</a>
		<a id="new" target="_blank" href="javascript:document.getElementById('said').append('new ')">new</a>
		<p id="said">-</p>`
	_, transport := framingOf(t, map[string]answer{
		"site.test/": page(links + `<iframe id="own" src="/links" width="300"></iframe>
			<iframe id="other" src="https://other.test/links" width="300"></iframe>
			<iframe id="boxed" sandbox src="/links" width="300"></iframe>`),
		"site.test/links":  page(links),
		"other.test/links": page(links),
	})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.system = "darwin"
	s.visit(codeTop)
	s.running("", "own", "other")
	s.framedText("boxed")
	s.quiet()
	return s
}

func TestAClickOnALinkOfCodeRunsItInItsOwnDocument(t *testing.T) {
	s := codeLinks(t)
	s.clickAt(s.inPage("code"))
	s.until("the page's code ran", func() bool { return s.pageText("said") == "-ran " })

	for _, id := range []string{"own", "other"} {
		s.clickAt(s.inFrame(s.frameAt(id), "code"))
		s.until("the code of the frame "+id+" ran", func() bool {
			return s.frameAt(id).page.Doc.ByID("said").Text() == "-ran "
		})
	}
	if got := s.pageText("said"); got != "-ran " {
		t.Errorf("the code of a frame ran in the page: %q", got)
	}
	if got, want := s.opened(), "["+codeTop+"]"; got != want {
		t.Errorf("the tabs are %s, want %s", got, want)
	}
	s.clean()
}

func TestALinkOfCodeRunsNothingOutsideItsDocument(t *testing.T) {
	s := codeLinks(t)
	for _, c := range []struct {
		name string
		act  func()
	}{
		{"a Command click", func() { s.clickHolding(s.inPage("code"), input.KeyLeftSuper) }},
		{"a Shift click", func() { s.clickHolding(s.inPage("code"), input.KeyLeftShift) }},
		{"a middle click", func() { s.middleClickAt(s.inPage("code")) }},
		{"a link to a new window", func() { s.clickAt(s.inPage("new")) }},
		{"a Command click in a frame", func() { s.clickHolding(s.inFrame(s.frameAt("own"), "code"), input.KeyLeftSuper) }},
		{"a click in a frame that runs no script", func() { s.clickAt(s.inFrame(s.frameAt("boxed"), "code")) }},
	} {
		c.act()
		for range 4 {
			s.frame()
		}
		if got, want := s.opened(), "["+codeTop+"]"; got != want || len(s.screens) != 1 {
			t.Fatalf("%s: the tabs are %s in %d windows, want %s", c.name, got, len(s.screens), want)
		}
		if got := s.pageText("said"); got != "-" {
			t.Fatalf("%s: the page says %q", c.name, got)
		}
		for _, id := range []string{"own", "boxed"} {
			if got := s.frameAt(id).page.Doc.ByID("said").Text(); got != "-" {
				t.Fatalf("%s: the frame %s says %q", c.name, id, got)
			}
		}
	}
}

func TestCodeTypedInTheAddressFieldRunsNothing(t *testing.T) {
	s := codeLinks(t)
	page := s.shownPage()
	s.enter("javascript:document.getElementById('said').append('typed ')")
	for range 4 {
		s.frame()
	}
	if got := page.Doc.ByID("said").Text(); got != "-" {
		t.Errorf("the page says %q", got)
	}
}

func TestAPageClicksALinkOfCodeInAFrameOfItsOwnSite(t *testing.T) {
	s := codeLinks(t)
	s.within("", `document.getElementById("own").contentDocument.getElementById("code").click()`)
	s.until("the frame's code ran", func() bool {
		return s.frameAt("own").page.Doc.ByID("said").Text() == "-ran "
	})
	if got := s.pageText("said"); got != "-" {
		t.Errorf("the page says %q", got)
	}
}

func TestTheCodeOfALinkIsTheReadersDoingOnlyAfterHisClick(t *testing.T) {
	const (
		top   = "https://site.test/"
		away  = "https://third.test/away"
		sends = `top.location='` + away + `'`
	)
	_, transport := framingOf(t, map[string]answer{
		"site.test/": page(`<title>Top</title><body style="margin:0">
			<iframe id="other" src="https://other.test/links" width="300"></iframe>` + noted),
		"other.test/links": page(`<body style="margin:0">
			<a id="code" href="javascript:` + sends + `">run</a>
			<a id="handler" href="#x" onclick="` + sends + `; return false">run</a>
			<a id="through" href="#x" onclick="document.getElementById('code').click(); return false">run</a>
			<a id="after" href="javascript:setTimeout(() => { ` + sends + ` })">run</a>`),
		"third.test/away": page(`<p>away</p>`),
	})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})

	click := func(id string) func() {
		return func() { s.clickAt(s.inFrame(s.frameAt("other"), id)) }
	}
	script := func(code string) func() {
		return func() { s.within("other", code) }
	}
	for _, c := range []struct {
		name string
		act  func()
		goes bool
	}{
		{"a click on the link", click("code"), true},
		{"a click whose handler does the same", click("handler"), true},
		{"a click whose handler clicks the link", click("through"), true},
		{"what the code does later", click("after"), false},
		{"a script's click()", script(`document.getElementById("code").click()`), false},
		{"an address a script gives the link", script(`Object.assign(document.getElementById("handler"), {
			onclick: null,
			href: document.getElementById("code").href,
		}).click()`), false},
	} {
		s.visit(top)
		s.running("", "other")
		s.session().said.Clear()

		c.act()
		if c.goes {
			s.until(c.name+": the tab left its page", func() bool { return s.browser.Tab().Current() == away })
			continue
		}

		s.until(c.name+": the tab was refused", func() bool { return strings.Contains(s.said(), "Unsafe attempt") })
		if got := s.browser.Tab().Current(); got != top {
			t.Errorf("%s: the tab went to %s", c.name, got)
		}
	}
}

func TestAClickLendsItsRightToOneRunOnly(t *testing.T) {
	s := codeLinks(t)
	live := s.session().scripts

	run := live.standing()
	run(func() {
		if live.acting {
			t.Error("what a script does is the reader's")
		}
	})

	live.act(func() { run = live.standing() })
	if live.acting {
		t.Error("the page still acts for the reader after his click")
	}
	run(func() {
		if !live.acting {
			t.Error("what the click left to run is not the reader's")
		}
	})
	if live.acting {
		t.Error("the page still acts for the reader after that one run")
	}
}
