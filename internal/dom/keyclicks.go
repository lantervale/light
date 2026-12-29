package dom

import (
	device "github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// spaceKey is the key of the space bar as scripts name it, spaceCode its
// code.
const (
	spaceKey  = " "
	spaceCode = "Space"
)

// clicksBy is how the keys click an element that has the focus, as a
// browser has them: Enter as it goes down, Space as it comes up.
type clicksBy struct{ enter, space bool }

func keysClicking(n *ui.Node) clicksBy {
	kind, _ := n.Attr("type")
	switch n.TagName() {
	case webdom.Button, webdom.Summary:
		return clicksBy{enter: true, space: true}
	case webdom.A:
		_, links := n.Attr("href")
		return clicksBy{enter: links}
	case webdom.Input:
		switch web.Kind(kind) {
		case "button", submit, reset, "image":
			return clicksBy{enter: true, space: true}
		case checkbox, radios:
			return clicksBy{space: true}
		}
	}

	return clicksBy{}
}

// clicksByKey reports whether e is Enter or Space on an element that the keys click: clickedByKey
// then tells of all of it.
func (r *Runtime) clicksByKey(e ui.Event, held Keys) bool {
	enters := e.Key == device.KeyEnter || e.Key == device.KeyPadEnter

	return (enters || e.Key == device.KeySpace) && r.clicksAt(e.Node, held)
}

// clickedByKey tells the scripts of Enter or Space pressed on what has
// the focus, with the click it makes there. It reports whether ui must
// leave the key: a script prevented it or its click, moved the focus, or a
// browser does nothing of it. It is told inTime where ui has not acted on
// the key yet; what it sent or followed since is held back where the
// scripts say so.
func (r *Runtime) clickedByKey(e ui.Event, held Keys, inTime bool) bool {
	r.byKey = nil
	told := r.entered
	if e.Key == device.KeySpace {
		told = r.spaced
	}

	left := told(e.Node, held, inTime)
	if left && !inTime {
		r.activation = activation{
			target:    e.Node,
			prevented: true,
			standing:  r.standing(),
			focus:     r.doc.FocusedElement(),
		}
	}

	return left
}

// clicksAt reports whether n is one whose Enter and Space are told with
// the click they make: Space is then not told again as the text it types.
func (r *Runtime) clicksAt(n *ui.Node, held Keys) bool {
	if n == nil || held.Ctrl || held.Alt || held.Meta {
		return false
	}

	return keysClicking(n) != clicksBy{}
}

// entered is Enter on n: the click comes between the key and its release.
func (r *Runtime) entered(n *ui.Node, held Keys, inTime bool) bool {
	by := keysClicking(n)
	prevented := r.fired(n, "keydown", enter(held))
	link := n.TagName() == webdom.A
	if !prevented && !link {
		typed := enter(held)
		typed["charCode"] = '\r'
		prevented = r.fired(r.keyTarget(), "keypress", typed)
	}

	moved := r.keyTarget() != n
	if by.enter && !prevented && !moved {
		prevented = r.keyClicked(n, held, inTime)
	}
	r.fired(r.keyTarget(), "keyup", enter(held))

	return prevented || moved || !by.enter
}

// spaced is Space on n: the click comes after its release.
func (r *Runtime) spaced(n *ui.Node, held Keys, inTime bool) bool {
	by := keysClicking(n)
	space := func() map[string]any {
		return with(held, map[string]any{keyField: spaceKey, codeField: spaceCode})
	}
	prevented := r.fired(n, "keydown", space())
	if !prevented {
		typed := space()
		typed["charCode"] = ' '
		r.fired(r.keyTarget(), "keypress", typed)
	}
	prevented = r.fired(r.keyTarget(), "keyup", space()) || prevented

	if moved := r.keyTarget() != n; prevented || moved {
		return true
	}
	return !by.space || r.keyClicked(n, held, inTime)
}

// keyClicked tells the scripts of a key's click on n and of the submit it
// makes, and reports whether ui must leave the key: they prevented either, or
// acted on the click themselves. Else ui acts on the key next: what it then
// asks of n is of this click.
func (r *Runtime) keyClicked(n *ui.Node, held Keys, inTime bool) bool {
	click := with(held, byKeyboard())
	click[carries] = inTime
	if r.fired(n, "click", click) {
		return true
	}
	if form, pressed := r.submitted(n); form != nil && r.fired(form, submit, r.by(pressed)) {
		return true
	}
	r.byKey = n

	return false
}

// takeKeyClick reports whether what is asked of n comes from a key whose
// click the scripts were told of.
func (r *Runtime) takeKeyClick(n *ui.Node) bool {
	if r.byKey == nil || r.byKey != n {
		return false
	}
	r.byKey = nil

	return true
}

// keyTarget is the element of the page that has the focus, the body with
// none.
func (r *Runtime) keyTarget() *ui.Node {
	if n := r.holder(); n != nil {
		return n
	}

	return r.doc.Body()
}
