//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/ember/geom"

	"github.com/lantervale/light/internal/dom"
)

const tallPage = `<!DOCTYPE html><style>html, body { margin: 0 }</style>
	<div id="wide" style="width: 1000px; height: 3000px"></div>`

//nolint:lll // a script is one line of its table
func TestAPageReadsItsScrollAndScrollsItself(t *testing.T) {
	s := run(t, tallPage)
	const at = `[scrollX, scrollY, pageXOffset, pageYOffset].join()`
	for _, c := range []struct{ name, script, want string }{
		{"at first", at, "0,0,0,0"},
		{"scrollTo with numbers", `scrollTo(10, 200); ` + at, "10,200,10,200"},
		{"scrollTo with options keeps what they leave out", `scrollTo({ top: 300 }); ` + at, "10,300,10,300"},
		{"scroll", `scroll(0, 40); ` + at, "0,40,0,40"},
		{"scrollBy", `scrollBy(5, 60); ` + at, "5,100,5,100"},
		{"scrollBy with options", `scrollBy({ top: -50 }); ` + at, "5,50,5,50"},
		{"not a number is 0", `scrollTo(NaN, Infinity); ` + at, "0,0,0,0"},
		{"kept within the page", `scrollTo(5000, 5000); ` + at, "200,2400,200,2400"},
		{"the page's element", `document.documentElement.scrollTop = 70; [document.documentElement.scrollTop, document.scrollingElement.scrollTop, scrollY].join()`, "70,70,70"},
		{"the body is not what scrolls", `document.body.scrollTop`, "0"},
		{"the visual viewport is there", `[visualViewport.pageLeft, visualViewport.pageTop, visualViewport.offsetTop].join()`, "200,70,0"},
		{"an element's place moves with the scroll", `wide.getBoundingClientRect().top`, "-70"},
		{"its offset does not", `wide.offsetTop`, "0"},
		{"how much there is to scroll", `[document.documentElement.scrollWidth, document.documentElement.scrollHeight].join()`, "1000,3000"},
		{"in whole px", `wide.style.height = "3000.4px"; document.documentElement.scrollHeight`, "3000"},
		{"the place of a pointer in the page", `(e => [e.pageX, e.pageY].join())(new MouseEvent("click", { clientX: 3, clientY: 4 }))`, "203,74"},
		{"a page made shorter", `wide.style.height = "620px"; scrollY`, "20"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}

func TestAPageNoTallerThanItsViewScrollsNowhere(t *testing.T) {
	s := run(t, `<!DOCTYPE html><style>html, body { margin: 0; height: 100% }</style><div>short</div>`)
	got := s.eval(`scrollTo(10, 10); [scrollX, scrollY, document.documentElement.scrollHeight].join()`)
	if got != "0,0,600" {
		t.Errorf("the page is at %q, want 0,0,600", got)
	}
}

const hearing = `<script>
	var heard = [];
	const name = (target) => target === window ? "window" : target === document ? "document" : "visualViewport";
	for (const target of [window, document, visualViewport]) {
		for (const type of ["resize", "scroll"]) {
			target.addEventListener(type, (e) => heard.push(name(e.currentTarget) + " " + type + " at " + name(e.target)));
		}
	}
</script>`

// after runs a frame, and gives what the page heard since the last.
func (s *scripted) after() string {
	s.t.Helper()
	s.rt.Frame()
	s.layout()
	return s.eval(`heard.splice(0).join("; ")`)
}

func TestThePageHearsItsScrollOnceAFrame(t *testing.T) {
	s := run(t, tallPage+hearing)
	if got := s.after(); got != "" {
		t.Errorf("a page that did not move heard %q", got)
	}

	doc := s.page.Doc
	doc.SetScroll(doc.HTML(), geom.V2(0, 10))
	doc.SetScroll(doc.HTML(), geom.V2(0, 20))
	const scrolled = "document scroll at document; window scroll at document"
	if got := s.after(); got != scrolled {
		t.Errorf("scrolled twice in a frame, the page heard %q, want %q", got, scrolled)
	}
	if got := s.after(); got != "" {
		t.Errorf("the frame after, it heard %q", got)
	}

	s.eval(`scrollTo(0, 30)`)
	if !s.rt.ViewMoved() {
		t.Error("a page that scrolled itself has nothing to hear")
	}
	if got := s.after(); got != scrolled {
		t.Errorf("scrolled by its script, the page heard %q, want %q", got, scrolled)
	}
	s.eval(`scrollTo(0, 30)`)
	if got := s.after(); got != "" {
		t.Errorf("scrolled to where it was, the page heard %q", got)
	}
}

func TestThePageHearsItsViewResized(t *testing.T) {
	size := geom.V2(0, 0)
	s := &scripted{t: t, answers: map[string]dom.Response{}}
	s.startIn(tallPage+hearing, dom.Host{}, func() (float32, float32) { return size.X, size.Y })

	size = geom.V2(800, 600)
	if got := s.after(); got != "" {
		t.Errorf("given its first size, the page heard %q", got)
	}
	size = geom.V2(500, 600)
	const resized = "window resize at window; visualViewport resize at visualViewport"
	if got := s.after(); got != resized {
		t.Errorf("resized, the page heard %q, want %q", got, resized)
	}
	if got := s.after(); got != "" {
		t.Errorf("the frame after, it heard %q", got)
	}
}

func TestThePageHearsItsScrollBeforeItsFrameCallbacks(t *testing.T) {
	s := run(t, tallPage+`<script>
		var heard = [];
		onscroll = () => heard.push("scroll");
		requestAnimationFrame(() => heard.push("callback"));
		scrollTo(0, 50);
	</script>`)
	if got := s.after(); got != "scroll; callback" {
		t.Errorf("the page heard %q", got)
	}
}

func TestTheHandlersOfTheBodyHearTheScroll(t *testing.T) {
	s := run(t, `<!DOCTYPE html><script>var heard = []</script>
		<body onscroll="heard.push('scroll')"><div style="height: 3000px"></div>`)
	s.eval(`scrollTo(0, 50)`)
	if got := s.after(); got != "scroll" {
		t.Errorf("the body's handler heard %q", got)
	}
}

func TestAPageThatDoesNotListenIsToldNothing(t *testing.T) {
	s := run(t, tallPage)
	doc := s.page.Doc
	s.rt.Frame()
	s.rt.Frame()

	doc.SetScroll(doc.HTML(), geom.V2(0, 10))
	if s.rt.ViewMoved() {
		t.Error("a page that listens to no scroll is to hear it")
	}
}
