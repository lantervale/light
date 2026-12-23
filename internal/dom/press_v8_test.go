//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/dom"
)

const pressed = `<div id="box"><b id="one">one</b><b id="two">two</b></div><p id="apart">apart</p><script>
	var seen = [];
	for (const type of ["pointerdown", "mousedown", "pointerup", "mouseup", "click"]) {
		document.addEventListener(type, (e) => seen.push(type + " " + (e.target.id || e.target.localName)));
	}</script>`

func TestAPressAndItsReleaseAreHeardApart(t *testing.T) {
	const down, up = "pointerdown one,mousedown one", "pointerup one,mouseup one,click one"
	s := run(t, pressed)
	one := s.byID("one")

	s.rt.Press(one, dom.Point{X: 1, Y: 2}, dom.Keys{})
	if got := s.eval(`seen.splice(0).join()`); got != down {
		t.Errorf("at the press the page heard %q, want %q", got, down)
	}

	s.rt.Release(one, dom.Point{X: 3, Y: 4}, dom.Keys{})
	if got := s.eval(`seen.join()`); got != up {
		t.Errorf("at the release the page heard %q, want %q", got, up)
	}
}

func TestAClickIsOfWhatHoldsThePressAndTheRelease(t *testing.T) {
	for _, c := range []struct{ name, script, down, up, want string }{
		{"two elements of one", "", "one", "two", "pointerup two,mouseup two,click box"},
		{"two elements of the body", "", "one", "apart", "pointerup apart,mouseup apart,click body"},
		{"out of the document", "", "one", "", "pointerup html,mouseup html"},
		{"an element the press took away", `one.addEventListener("mousedown", () => one.remove());`, "one", "two",
			"pointerup two,mouseup two"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, pressed+"<script>"+c.script+"</script>")
			down := s.byID(c.down)
			var up *ui.Node
			if c.up != "" {
				up = s.byID(c.up)
			}

			s.rt.Press(down, dom.Point{}, dom.Keys{})
			s.eval(`seen = []`)
			s.rt.Release(up, dom.Point{}, dom.Keys{})

			if got := s.eval(`seen.join()`); got != c.want {
				t.Errorf("the page heard %q, want %q", got, c.want)
			}
		})
	}
}

func TestAReleaseOfNoPressIsNotHeard(t *testing.T) {
	s := run(t, pressed)
	s.rt.Release(s.byID("one"), dom.Point{}, dom.Keys{})
	if got := s.eval(`seen.join()`); got != "" {
		t.Errorf("the page heard %q", got)
	}
}

func TestAPreventedPointerDownSilencesTheMouseAndNotTheClick(t *testing.T) {
	const want = "pointerdown one,pointerup one,click one," +
		"pointerdown two,mousedown two,pointerup two,mouseup two,click two"
	s := run(t, pressed+`<script>one.addEventListener("pointerdown", (e) => e.preventDefault())</script>`)
	s.rt.Click(s.byID("one"), 1, 1, dom.Keys{})
	s.rt.Click(s.byID("two"), 1, 1, dom.Keys{})
	if got := s.eval(`seen.join()`); got != want {
		t.Errorf("the page heard %q\n   want %q", got, want)
	}
}

func TestWhatThePointersEventsSay(t *testing.T) {
	const fields = `[e.type, e.constructor.name, e.clientX, e.button, e.buttons, e.detail, e.pointerId, e.pointerType,
		e.isPrimary, e.pressure, e.shiftKey].join(" ")`
	s := run(t, `<b id="b">b</b><script>var seen = [];
		for (const type of ["pointerdown", "mousedown", "pointerup", "mouseup", "click"]) {
			b.addEventListener(type, (e) => seen.push(`+fields+`));
		}</script>`)
	held := dom.Keys{Shift: true}
	s.rt.Press(s.byID("b"), dom.Point{X: 5}, held)
	s.rt.Release(s.byID("b"), dom.Point{X: 7}, held)

	const want = "pointerdown PointerEvent 5 0 1 0 1 mouse true 0.5 true\n" +
		"mousedown MouseEvent 5 0 1 1     true\n" +
		"pointerup PointerEvent 7 0 0 0 1 mouse true 0 true\n" +
		"mouseup MouseEvent 7 0 0 1     true\n" +
		"click PointerEvent 7 0 0 1 1 mouse false 0 true"
	if got := s.eval(`seen.join("\n")`); got != want {
		t.Errorf("the events say\n%s\nwant\n%s", got, want)
	}
}

func TestAPointerEventOfAScriptSaysWhatItIsGiven(t *testing.T) {
	const fields = `((e) => [e.pointerId, e.pointerType, e.isPrimary, e.width, e.height, e.pressure].join(" "))`
	for _, c := range []struct{ name, made, want string }{
		{"nothing given", `new PointerEvent("pointerdown")`, "0  false 1 1 0"},
		{"all given", `new PointerEvent("pointerdown", { pointerId: 7, pointerType: "pen", isPrimary: true, width: 3,
			height: 4, pressure: 0.25 })`, "7 pen true 3 4 0.25"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, "")
			if got := s.eval(fields + `(` + c.made + `)`); got != c.want {
				t.Errorf("it says %q, want %q", got, c.want)
			}
		})
	}
}

func TestAClickOfNoPointerIsAPointerEventToo(t *testing.T) {
	s := run(t, `<b id="b">b</b><script>var seen = "";
		b.addEventListener("click", (e) => seen = [e.constructor.name, e.pointerId, e.pointerType, e.detail].join(" "));
		b.click();</script>`)
	if got := s.eval(`seen`); got != "PointerEvent -1  0" {
		t.Errorf("click() sends %q", got)
	}
}

func TestWhatIsPressedIsActiveToTheListenersOfItsPress(t *testing.T) {
	s := run(t, `<!DOCTYPE html><body><div id="box"><button id="b">b</button></div><p id="p">p</p>`)
	s.eval(`var seen = [];
		const active = () => [...document.querySelectorAll("body :active")].map((e) => e.id).join(" ");
		for (const type of ["pointerdown", "mousedown"]) {
			document.addEventListener(type, () => seen.push(active()));
		}`)

	s.rt.Press(s.byID("b"), dom.Point{}, dom.Keys{})
	if got := s.eval(`seen.join()`); got != "box b,box b" {
		t.Errorf("as the button went down the page found active %q", got)
	}
	s.quiet()
}
