//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

func TestAPageHearsMovesOnlyOnceItListens(t *testing.T) {
	const page = `<b id="b">b</b><script>const b = document.getElementById("b");</script>`
	for _, c := range []struct {
		name, markup, script string
		want                 bool
	}{
		{"nothing listens", "", "", false},
		{"another event is listened to", "", `b.addEventListener("mousedown", () => {})`, false},
		{"a listener of the document", "", `document.addEventListener("mousemove", () => {})`, true},
		{"a listener of an element", "", `b.addEventListener("pointermove", () => {})`, true},
		{"a property", "", `b.onmousemove = () => {}`, true},
		{"an attribute of the markup", `<i onpointermove="0">i</i>`, "", true},
		{"an attribute a script sets", "", `b.setAttribute("onmousemove", "0")`, true},
		{"an attribute of markup a script puts in", "", `b.innerHTML = '<i onmousemove="0">i</i>'`, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, page+c.markup+"<script>"+c.script+"</script>")
			if got := s.rt.HearsMoves(); got != c.want {
				t.Errorf("the page hears moves: %v, want %v", got, c.want)
			}
		})
	}
}

func TestWhatAMoveSays(t *testing.T) {
	const page = `<b id="b">b</b><script>var seen = [];
		for (const type of ["pointermove", "mousemove"]) document.addEventListener(type, (e) => seen.push([e.type,
			e.constructor.name, e.target.id || e.target.localName, e.clientX, e.movementX, e.button, e.buttons,
			e.pressure, e.pointerType].join(" ")));</script>`
	moved := dom.Moved{At: dom.Point{X: 9}, By: dom.Point{X: 4}}
	s := run(t, page)
	b := s.byID("b")

	s.rt.Move(b, moved, dom.Keys{})
	const up = "pointermove PointerEvent b 9 4 -1 0 0 mouse\nmousemove MouseEvent b 9 4 0 0  "
	if got := s.eval(`seen.splice(0).join("\n")`); got != up {
		t.Errorf("with the button up the page heard\n%s\nwant\n%s", got, up)
	}

	s.rt.Press(b, dom.Point{}, dom.Keys{})
	s.rt.Move(nil, moved, dom.Keys{})
	const down = "pointermove PointerEvent html 9 4 -1 1 0.5 mouse\nmousemove MouseEvent html 9 4 0 1  "
	if got := s.eval(`seen.splice(0).join("\n")`); got != down {
		t.Errorf("with the button held, off the page, it heard\n%s\nwant\n%s", got, down)
	}
}

func TestAPreventedPointerDownSilencesTheMousesMovesUntilTheRelease(t *testing.T) {
	s := run(t, `<b id="b">b</b><script>var seen = [];
		b.addEventListener("pointerdown", (e) => e.preventDefault());
		for (const type of ["pointermove", "mousemove"]) b.addEventListener(type, (e) => seen.push(e.type));</script>`)
	b := s.byID("b")
	s.rt.Press(b, dom.Point{}, dom.Keys{})
	s.rt.Move(b, dom.Moved{}, dom.Keys{})
	s.rt.Release(b, dom.Point{}, dom.Keys{})
	s.rt.Move(b, dom.Moved{}, dom.Keys{})
	if got := s.eval(`seen.join()`); got != "pointermove,pointermove,mousemove" {
		t.Errorf("the page heard %q", got)
	}
}
