//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// reads has the reader click the link id, as ui and the browser do.
func (s *scripted) reads(id string) {
	s.t.Helper()
	link := s.byID(id)
	s.rt.Click(link, 5, 5, dom.Keys{})
	s.page.Tree.Activate(link, func() { s.opened = append(s.opened, id) })
}

func TestALinksCodeRunsInItsPageAfterTheClick(t *testing.T) {
	const page = `<a id="link" href=" JavaScript:seen.push(%22code%22, this === window); var made = 1; 'dropped'">run</a>
		<script>var seen = [];
		document.getElementById("link").addEventListener("click", () => {
			seen.push("click");
			queueMicrotask(() => seen.push("microtask"));
		});</script>`
	for _, c := range []struct {
		name  string
		click func(*scripted)
	}{
		{"the reader's click", func(s *scripted) { s.reads("link") }},
		{"the reader's key", func(s *scripted) {
			s.page.Tree.Activate(s.byID("link"), func() { s.opened = append(s.opened, "link") })
		}},
		{"a script's click()", func(s *scripted) { s.eval(`document.getElementById("link").click()`) }},
		{"a script's event", func(s *scripted) {
			s.eval(`document.getElementById("link").dispatchEvent(new MouseEvent("click"))`)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, page)
			c.click(s)
			if got := s.eval(`seen.join()`); strings.Contains(got, "code") {
				t.Errorf("the code ran in the click: %s", got)
			}
			s.rt.Frame()
			s.rt.Frame()
			if got := s.eval(`seen.join() + " " + made`); got != "click,microtask,code,true 1" {
				t.Errorf("the page saw %q", got)
			}
			if len(s.opened)+len(s.went) != 0 || s.eval(`document.getElementById("link").textContent`) != "run" {
				t.Errorf("the page opened %v, went to %v, or was replaced", s.opened, s.went)
			}
			s.quiet()
		})
	}
}

func TestALinksCodeRunsOnlyInItsOwnWindow(t *testing.T) {
	for _, c := range []struct {
		name, link, before string
		elsewhere          bool
		want               string
	}{
		{name: "no target", link: `<a id="link" href="javascript:ran++">run</a>`, want: "1"},
		{name: "itself", link: `<a id="link" target="_SELF" href="javascript:ran++">run</a>`, want: "1"},
		{name: "the top it is", link: `<a id="link" target="_top" href="javascript:ran++">run</a>`, want: "1"},
		{name: "a download", link: `<a id="link" download href="javascript:ran++">run</a>`, want: "1"},
		{name: "a new window", link: `<a id="link" target="_blank" href="javascript:ran++">run</a>`, want: "0"},
		{name: "a window of a name", link: `<a id="link" target="other" href="javascript:ran++">run</a>`, want: "0"},
		{name: "a click a listener prevents", link: `<a id="link" href="javascript:ran++">run</a>`,
			before: `document.getElementById("link").addEventListener("click", (e) => e.preventDefault())`, want: "0"},
		{name: "code a listener writes", link: `<a id="link" href="/next">run</a>`,
			before: `document.getElementById("link").addEventListener("click", (e) => { e.target.href = "javascript:ran++" })`,
			want:   "1"},
	} {
		for by, click := range map[string]func(*scripted){
			"the reader": func(s *scripted) { s.reads("link") },
			"a script":   func(s *scripted) { s.eval(`document.getElementById("link").click()`) },
		} {
			t.Run(c.name+", by "+by, func(t *testing.T) {
				s := run(t, c.link+`<script>var ran = 0; `+c.before+`</script>`)
				click(s)
				s.rt.Frame()
				s.rt.Frame()
				if got := s.eval(`String(ran)`); got != c.want {
					t.Errorf("the code ran %s times, want %s", got, c.want)
				}
				if len(s.opened)+len(s.went) != 0 {
					t.Errorf("the page opened %v and went to %v", s.opened, s.went)
				}
				s.quiet()
			})
		}
	}
}

func TestALinkTheKeysOpenElsewhereRunsNoCode(t *testing.T) {
	s := &scripted{t: t, answers: map[string]dom.Response{}}
	held := true
	s.start(`<a id="link" href="javascript:ran++">run</a><script>var ran = 0</script>`,
		dom.Host{Elsewhere: func() bool { return held }})
	s.reads("link")
	held = false
	s.rt.Frame()
	if got := s.eval(`String(ran)`); got != "0" {
		t.Fatalf("a click with the keys held ran the code %s times", got)
	}
	s.reads("link")
	s.rt.Frame()
	if got := s.eval(`String(ran)`); got != "1" {
		t.Errorf("a click without them ran the code %s times", got)
	}
}

func TestALinkOfADocumentShownNowhereRunsNoCode(t *testing.T) {
	s := run(t, `<script>window.ran = 0;
		const other = new DOMParser().parseFromString("<a href='javascript:ran++'>run</a>", "text/html");
		other.querySelector("a").click();</script>`)
	s.rt.Frame()
	if got := s.eval(`String(ran)`); got != "0" {
		t.Errorf("the code ran %s times", got)
	}
	s.quiet()
}

func TestWhatALinksCodeThrowsReachesThePage(t *testing.T) {
	s := run(t, `<a id="throws" href="javascript:missing()">run</a><a id="broken" href="javascript:if (">run</a>
		<script>var heard = [];
		addEventListener("error", (e) => heard.push(e.message));</script>`)
	s.reads("throws")
	s.reads("broken")
	s.rt.Frame()
	got := s.eval(`heard.join("; ")`)
	for _, want := range []string{"Uncaught ReferenceError: missing is not defined", "Uncaught SyntaxError"} {
		if !strings.Contains(got, want) {
			t.Errorf("the page heard %q, without %q", got, want)
		}
	}
	if len(s.console) != 2 {
		t.Errorf("the console says %+v, want the two errors", s.console)
	}
}
