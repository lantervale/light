//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

const scrollers = `<!DOCTYPE html><style>html, body { margin: 0 } .box { overflow: auto; width: 200px; height: 100px }
		.long { height: 1000px }</style>
	<div class="box" id="outer"><div class="box" id="inner"><div class="long"></div></div><div class="long"></div></div>
	<div class="long"></div><script>
	var heard = [];
	const told = (at) => (e) => heard.push(at + " " + e.type + " of " + (e.target.id || "document") +
		(e.bubbles ? " bubbling" : "") + (e.isTrusted && !e.cancelable ? "" : " untrusted"));
	const $ = (id) => document.getElementById(id);
	</script>`

func TestAnElementHearsItsScrollAndItsEnd(t *testing.T) {
	s := run(t, scrollers)
	s.eval(`for (const type of ["scroll", "scrollend"]) $("inner").addEventListener(type, told("inner"))`)
	for _, c := range []struct{ name, script, want string }{
		{"at rest", `0`, ""},
		{"scrolled", `inner.scrollTop = 40`, "inner scroll of inner; inner scrollend of inner"},
		{"at rest again", `0`, ""},
		{"twice in a frame", `inner.scrollTop = 50; inner.scrollBy(0, 9)`, "inner scroll of inner; inner scrollend of inner"},
		{"to where it is", `inner.scrollTop = 59`, ""},
		{"there and back", `inner.scrollTop = 80; inner.scrollTop = 59`,
			"inner scroll of inner; inner scrollend of inner"},
		{"there and back by scrollBy", `inner.scrollBy(0, 5); inner.scrollBy(0, -5)`,
			"inner scroll of inner; inner scrollend of inner"},
		{"at rest after it", `0`, ""},
		{"by nothing", `inner.scrollBy(0, 0); inner.scrollTo(0, 59)`, ""},
		{"another box", `outer.scrollTop = 30`, ""},
		{"the page", `scrollTo(0, 30)`, ""},
		{"content made shorter", `inner.firstElementChild.style.height = "120px"`,
			"inner scroll of inner; inner scrollend of inner"},
	} {
		s.eval(c.script)
		s.layout()
		if got := s.after(); got != c.want {
			t.Errorf("%s: it heard %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAScrollIsHeardAboveItsElementOnlyWhenCaptured(t *testing.T) {
	s := run(t, scrollers)
	s.eval(`addEventListener("scroll", told("window")); outer.addEventListener("scroll", told("outer"))`)
	s.eval(`inner.scrollTop = 10`)
	if got := s.after(); got != "" {
		t.Errorf("a scroll of a box inside bubbled: %q", got)
	}

	s.eval(`document.addEventListener("scroll", told("captured"), true); inner.scrollTop = 20; outer.scrollTop = 5`)
	if got, want := s.after(), "captured scroll of inner; captured scroll of outer; outer scroll of outer"; got != want {
		t.Errorf("a capturing listener heard %q, want %q", got, want)
	}
	s.eval(`scrollTo(0, 9)`)
	if got, want := s.after(), "captured scroll of document bubbling; window scroll of document bubbling"; got != want {
		t.Errorf("of the page's scroll it heard %q, want %q", got, want)
	}
}

func TestTheDocumentHearsTheEndOfItsScroll(t *testing.T) {
	s := run(t, scrollers)
	s.eval(`document.onscrollend = told("document"); addEventListener("scrollend", told("window")); scrollTo(0, 50)`)
	const want = "document scrollend of document bubbling; window scrollend of document bubbling"
	if got := s.after(); got != want {
		t.Errorf("it heard %q, want %q", got, want)
	}
	if got := s.after(); got != "" {
		t.Errorf("at rest it heard %q", got)
	}
}

// The values of Chrome 158: a box that never scrolled before, and the page,
// hear a scroll that ends where it began.
func TestAScrollThatEndsWhereItBeganIsHeard(t *testing.T) {
	s := run(t, scrollers)
	s.eval(`for (const type of ["scroll", "scrollend"]) {
		outer.addEventListener(type, told("outer"));
		document.addEventListener(type, told("document"));
	}`)

	s.eval(`outer.scrollTo(0, 30); outer.scrollTo(0, 0)`)
	if !s.rt.ViewMoved() {
		t.Error("the page is not said to have something to hear")
	}
	if got, want := s.after(), "outer scroll of outer; outer scrollend of outer"; got != want {
		t.Errorf("the box heard %q, want %q", got, want)
	}

	s.eval(`scrollTo(0, 30); scrollTo(0, 0)`)
	const want = "document scroll of document bubbling; document scrollend of document bubbling"
	if got := s.after(); got != want {
		t.Errorf("the page heard %q, want %q", got, want)
	}
	if got := s.after(); got != "" {
		t.Errorf("at rest it heard %q", got)
	}
}

func TestAnElementHearsItsScrollByItsAttribute(t *testing.T) {
	s := run(t, `<!DOCTYPE html><script>var heard = []</script><div id="box" style="overflow: auto; height: 50px"
		onscroll="heard.push('scroll')" onscrollend="heard.push('scrollend')"><p style="height: 500px">long</div>`)
	s.eval(`box.scrollTop = 20`)
	if !s.rt.ViewMoved() {
		t.Error("the page is not said to have something to hear")
	}
	if got := s.after(); got != "scroll; scrollend" {
		t.Errorf("it heard %q", got)
	}
}

func TestAPageWithNoListenerIsToldNoScroll(t *testing.T) {
	s := run(t, scrollers)
	s.eval(`inner.scrollTop = 40; scrollTo(0, 40)`)
	s.layout()
	if s.rt.ViewMoved() {
		t.Error("a page that listens to no scroll asks for a frame to hear it")
	}
	s.after()

	s.eval(`inner.addEventListener("scroll", told("inner"))`)
	if got := s.after(); got != "" {
		t.Errorf("one that listens later heard of what went before: %q", got)
	}
}

func TestABoxTakenOutHearsNothingMore(t *testing.T) {
	s := run(t, scrollers)
	s.eval(`inner.addEventListener("scroll", told("inner")); inner.scrollTop = 40; inner.remove()`)
	if got := s.after(); got != "" {
		t.Errorf("it heard %q", got)
	}
}
