//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// capturing is a page that hears what the pointer does to one and to two,
// each event told of its target alone.
const capturing = `<div id="box"><b id="one">one</b><b id="two">two</b></div><p id="apart">apart</p><script>
	var seen = [];
	const pointer = ["down", "move", "up", "over", "out", "enter", "leave"].map((step) => "pointer" + step);
	for (const type of [...pointer, "gotpointercapture", "lostpointercapture", "mousemove", "mouseup", "click"]) {
		for (const n of [one, two, box, document]) n.addEventListener(type, (e) => {
			if (e.target === n) seen.push(type.replace("pointercapture", "") + " " + (n.id || "document"));
		});
	}
	const heard = () => seen.splice(0).join();
	const capture = (by, on) => by.addEventListener("pointerdown", (e) => on.setPointerCapture(e.pointerId));</script>`

func (s *scripted) moveOver(id string) {
	n := s.orNone(id)
	s.rt.Hover(n, dom.Point{}, dom.Keys{})
	s.rt.Move(n, dom.Moved{}, dom.Keys{})
}

func (s *scripted) hears(t *testing.T, when, want string) {
	t.Helper()
	if got := s.eval(`heard()`); got != want {
		t.Errorf("%s, the page heard\n     %q\nwant %q", when, got, want)
	}
}

func TestAnElementThatCapturesThePointerHearsItAnywhere(t *testing.T) {
	s := run(t, capturing+`<script>capture(one, one)</script>`)
	s.moveOver("one")
	s.eval(`heard()`)

	s.rt.Press(s.byID("one"), dom.Point{}, dom.Keys{})
	s.hears(t, "at the press", "pointerdown one")

	s.moveOver("two")
	s.hears(t, "over another", "got one,pointermove one,mousemove one")

	s.moveOver("")
	s.hears(t, "out of the page", "pointermove one,mousemove one")

	s.rt.Release(s.byID("two"), dom.Point{}, dom.Keys{})
	s.hears(t, "at the release", "pointerup one,mouseup one,lost one,pointerout one,pointerleave one,"+
		"pointerover two,pointerenter two,click one")

	s.moveOver("two")
	s.hears(t, "after the release", "pointermove two,mousemove two")
	s.quiet()
}

func TestThePointerIsOverWhatCapturesIt(t *testing.T) {
	s := run(t, capturing+`<script>capture(one, two)</script>`)
	s.moveOver("one")
	s.rt.Press(s.byID("one"), dom.Point{}, dom.Keys{})
	s.eval(`heard()`)

	s.moveOver("one")
	s.hears(t, "once another captured it", "pointerout one,pointerleave one,pointerover two,pointerenter two,got two,"+
		"pointermove two,mousemove two")

	s.eval(`two.releasePointerCapture(1)`)
	s.moveOver("one")
	s.hears(t, "once it was let go", "lost two,pointerout two,pointerleave two,pointerover one,pointerenter one,"+
		"pointermove one,mousemove one")

	s.rt.Release(s.byID("one"), dom.Point{}, dom.Keys{})
	s.hears(t, "at the release", "pointerup one,mouseup one,click one")
}

func TestACaptureIsToldAtTheReleaseOfAPointerThatDidNotMove(t *testing.T) {
	s := run(t, `<b id="one">one</b><script>var seen = [];
		for (const type of ["gotpointercapture", "pointerup", "lostpointercapture", "click"]) {
			one["on" + type] = (e) => seen.push([e.type, e.pointerId, e.bubbles, e.cancelable].join(" "));
		}
		one.onpointerdown = (e) => one.setPointerCapture(e.pointerId);</script>`)
	one := s.byID("one")

	s.rt.Press(one, dom.Point{}, dom.Keys{})
	if !s.rt.HearsMoves() {
		t.Error("a page that captured the pointer is not told of its next move")
	}
	s.rt.Release(one, dom.Point{}, dom.Keys{})

	const want = "gotpointercapture 1 true false,pointerup 1 true true,lostpointercapture 1 true false,click 1 true true"
	if got := s.eval(`seen.join()`); got != want {
		t.Errorf("the page heard\n     %q\nwant %q", got, want)
	}
	if s.rt.HearsMoves() {
		t.Error("the page is still told of moves it does not listen to")
	}
}

func TestWhoHasThePointer(t *testing.T) {
	s := run(t, capturing)
	const has = `[one.hasPointerCapture(1), two.hasPointerCapture(1), one.hasPointerCapture(2)].join()`

	s.eval(`one.setPointerCapture(1)`)
	if got := s.eval(has); got != "false,false,false" {
		t.Errorf("captured with no button down: %s", got)
	}

	s.rt.Press(s.byID("one"), dom.Point{}, dom.Keys{})
	s.eval(`one.setPointerCapture(1); two.setPointerCapture(1); one.releasePointerCapture(1)`)
	if got := s.eval(has); got != "false,true,false" {
		t.Errorf("captured by one, then by two: %s", got)
	}

	s.rt.Release(s.byID("one"), dom.Point{}, dom.Keys{})
	if got := s.eval(has); got != "false,false,false" {
		t.Errorf("captured once the button is up: %s", got)
	}
}

func TestACaptureThatCannotBe(t *testing.T) {
	s := run(t, capturing+`<script>const thrown = (run) => {
		try { run(); return "none" } catch (e) { return e.name }
	};</script>`)
	s.rt.Press(s.byID("one"), dom.Point{}, dom.Keys{})
	for script, want := range map[string]string{
		`one.setPointerCapture(7)`:                             "NotFoundError",
		`one.releasePointerCapture(7)`:                         "NotFoundError",
		`document.createElement("b").setPointerCapture(1)`:     "InvalidStateError",
		`one.setPointerCapture()`:                              "TypeError",
		`document.createElement("b").releasePointerCapture(1)`: "none",
	} {
		if got := s.eval(`thrown(() => ` + script + `)`); got != want {
			t.Errorf("%s throws %s, want %s", script, got, want)
		}
	}
}

func TestTheDocumentHearsThatWhatCapturedThePointerIsGone(t *testing.T) {
	s := run(t, capturing+`<script>capture(one, one)</script>`)
	s.rt.Press(s.byID("one"), dom.Point{}, dom.Keys{})
	s.moveOver("one")
	s.eval(`heard(); one.remove()`)

	s.moveOver("two")
	s.hears(t, "once what captured it was taken away", "lost document,pointerout box,pointerover two,"+
		"pointerenter two,pointermove two,mousemove two")

	s.rt.Release(s.byID("two"), dom.Point{}, dom.Keys{})
	s.hears(t, "at the release", "pointerup two,mouseup two")
}

// A list that captures the pointer to be dragged holds links: the click
// is its own, and follows none of them.
func TestAClickThatWasCapturedFollowsNoLinkUnderIt(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{"captured by what holds the link", `capture(box, box)`, ""},
		{"not captured", ``, "/there"},
		{"captured by what the link holds", `capture(one, one)`, "/there"},
	} {
		t.Run(c.name, func(t *testing.T) {
			followed := ""
			s := run(t, `<div id="box"><a id="link" href="/there"><b id="one">one</b></a></div><script>
				const capture = (by, on) => by.addEventListener("pointerdown", (e) => on.setPointerCapture(e.pointerId));
				`+c.script+`</script>`)
			one, link := s.byID("one"), s.byID("link")

			s.rt.Press(one, dom.Point{}, dom.Keys{})
			s.rt.Release(one, dom.Point{}, dom.Keys{})
			s.page.Tree.Activate(link, func() { followed = "/there" })
			s.rt.Frame()

			if followed != c.want {
				t.Errorf("the click followed %q, want %q", followed, c.want)
			}
		})
	}
}

// A listener of gotpointercapture may end the capture at once. The move
// that began it still goes to the element, unless that left the page.
func TestACaptureEndedAsItBegins(t *testing.T) {
	const overTwo = "pointermove two,mousemove two"
	for _, c := range []struct{ name, end, first, second string }{
		{"let go", `one.releasePointerCapture(1)`, "got one,pointermove one,mousemove one", "lost one," + overTwo},
		{"taken away", `one.remove()`, "got one,lost document," + overTwo, overTwo},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, capturing+`<script>capture(one, one);
				one.addEventListener("gotpointercapture", () => `+c.end+`);
				const told = () => heard().split(",").filter((said) => !/over|out|enter|leave/.test(said)).join();</script>`)
			s.rt.Press(s.byID("one"), dom.Point{}, dom.Keys{})
			s.eval(`heard()`)

			for _, want := range []string{c.first, c.second} {
				s.moveOver("two")
				if got := s.eval(`told()`); got != want {
					t.Errorf("the page heard\n     %q\nwant %q", got, want)
				}
			}
		})
	}
}

func TestACaptureEndedAsItBeginsAtTheRelease(t *testing.T) {
	s := run(t, capturing+`<script>capture(one, one);
		one.addEventListener("gotpointercapture", () => one.releasePointerCapture(1));</script>`)
	one := s.byID("one")
	s.moveOver("one")
	s.rt.Press(one, dom.Point{}, dom.Keys{})
	s.eval(`heard()`)

	s.rt.Release(one, dom.Point{}, dom.Keys{})
	s.hears(t, "at the release", "got one,pointerup one,mouseup one,lost one,click one")
}

// light shows nothing of a shadow tree: what is in one cannot have the
// pointer, but asking for it breaks no script.
func TestAnElementOfAShadowTreeMayAskForThePointer(t *testing.T) {
	s := run(t, capturing+`<script>
		const root = box.attachShadow({ mode: "open" });
		root.append(document.createElement("i"));
		const asks = (element) => { try { element.setPointerCapture(1); return "asked" } catch (e) { return e.name } };
		</script>`)
	s.rt.Press(s.byID("apart"), dom.Point{}, dom.Keys{})

	if got := s.eval(`asks(root.firstChild)`); got != "asked" {
		t.Errorf("in the page's shadow tree: %s", got)
	}
	s.eval(`box.remove()`)
	if got := s.eval(`asks(root.firstChild)`); got != "InvalidStateError" {
		t.Errorf("in one that left the page: %s", got)
	}
}
