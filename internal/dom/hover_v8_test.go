//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/dom"
)

const hovering = `<div id="menu"><b id="one">one</b><b id="two">two</b></div><p id="apart">apart</p><script>
	var seen = [];
	const name = (n) => n && (n.id || n.localName);
	const hear = (kind) => {
		for (const step of ["out", "over"]) document.addEventListener(kind + step, (e) =>
			seen.push(step + " " + name(e.target) + " " + name(e.relatedTarget)));
		for (const step of ["leave", "enter"]) for (const n of [menu, one, two, apart])
			n.addEventListener(kind + step, (e) => seen.push(step + " " + name(e.target) + " " + name(e.relatedTarget)));
	};</script>`

func TestWhatThePointerLeavesAndComesOver(t *testing.T) {
	for _, c := range []struct{ name, from, to, want string }{
		{"into the page", "", "one", "over one null,enter menu null,enter one null"},
		{"between two of one", "one", "two", "out one two,leave one two,over two one,enter two one"},
		{"to what holds it", "one", "menu", "out one menu,leave one menu,over menu one"},
		{"to what it holds", "menu", "one", "out menu one,over one menu,enter one menu"},
		{"apart", "one", "apart", "out one apart,leave one apart,leave menu apart,over apart one,enter apart one"},
		{"out of the page", "one", "", "out one null,leave one null,leave menu null"},
		{"nowhere else", "one", "one", ""},
	} {
		for _, kind := range []string{"pointer", "mouse"} {
			t.Run(kind+" "+c.name, func(t *testing.T) {
				s := run(t, hovering+`<script>hear("`+kind+`")</script>`)
				s.rt.Hover(s.orNone(c.from), dom.Point{}, dom.Keys{})
				s.eval(`seen = []`)
				s.rt.Hover(s.orNone(c.to), dom.Point{}, dom.Keys{})
				if got := s.eval(`seen.join()`); got != c.want {
					t.Errorf("the page heard %q\n   want %q", got, c.want)
				}
			})
		}
	}
}

func (s *scripted) orNone(id string) *ui.Node {
	if id == "" {
		return nil
	}
	return s.byID(id)
}

func TestAnElementThatWasTakenAwayIsNotLeft(t *testing.T) {
	s := run(t, hovering+`<script>hear("mouse")</script>`)
	s.rt.Hover(s.byID("one"), dom.Point{}, dom.Keys{})
	s.eval(`seen = []; one.remove()`)
	s.rt.Hover(s.byID("two"), dom.Point{}, dom.Keys{})
	if got := s.eval(`seen.join()`); strings.Contains(got, "one") || !strings.Contains(got, "enter two") ||
		strings.Contains(got, "enter menu") {
		t.Errorf("the page heard %q", got)
	}
}

func TestWhatAnEventOfHoveringSays(t *testing.T) {
	s := run(t, `<b id="b">b</b><script>var seen = [];
		for (const type of ["pointerover", "pointerenter", "mouseover", "mouseenter"]) b.addEventListener(type, (e) =>
			seen.push([e.type, e.constructor.name, e.clientX, e.button, e.bubbles, e.cancelable, e.composed].join(" ")));
		</script>`)
	s.rt.Hover(s.byID("b"), dom.Point{X: 6}, dom.Keys{})
	const want = "pointerover PointerEvent 6 -1 true true true\npointerenter PointerEvent 6 -1 false false false\n" +
		"mouseover MouseEvent 6 0 true true true\nmouseenter MouseEvent 6 0 false false false"
	if got := s.eval(`seen.join("\n")`); got != want {
		t.Errorf("the page heard\n%s\nwant\n%s", got, want)
	}
}

func TestHoveringIsAMoveAPageCanHear(t *testing.T) {
	for _, listens := range []string{
		`document.addEventListener("mouseover", () => {})`, `b.onpointerenter = () => {}`,
		`b.setAttribute("onmouseleave", "0")`,
	} {
		s := run(t, `<b id="b">b</b><script>`+listens+`</script>`)
		if !s.rt.HearsMoves() {
			t.Errorf("with %s, the page hears no move", listens)
		}
	}
}

func TestWhatThePointerIsOverIsHoveredToTheListenersOfItsComing(t *testing.T) {
	s := run(t, `<!DOCTYPE html><body><p id="a">a</p><p id="b">b</p>`)
	s.eval(`var seen = [];
		for (const id of ["a", "b"]) {
			const p = document.getElementById(id);
			for (const type of ["mouseenter", "mouseleave"]) {
				p.addEventListener(type, () => seen.push(type + " " + id + " " + p.matches(":hover")));
			}
		}`)

	s.rt.Hover(s.byID("a"), dom.Point{}, dom.Keys{})
	s.rt.Hover(s.byID("b"), dom.Point{}, dom.Keys{})
	if got := s.eval(`seen.join()`); got != "mouseenter a true,mouseleave a false,mouseenter b true" {
		t.Errorf("the page heard %q", got)
	}
	s.quiet()
}
