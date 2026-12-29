package dom

import (
	device "github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// spaceKey is the key of the space bar as scripts name it.
const spaceKey = " "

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

// clickedByKey tells the scripts of Enter or Space pressed on what has the focus, with the click
// that Enter makes there: Space clicks as it comes up (released). It reports whether it was theirs
// to hear, then whether ui must leave the key: a script prevented it or its click.
func (r *Runtime) clickedByKey(e ui.Event, held Keys) (bool, bool) {
	n := e.Node
	enters := e.Key == device.KeyEnter || e.Key == device.KeyPadEnter
	if !enters && e.Key != device.KeySpace || !r.clicksAt(n, held) {
		return false, false
	}

	r.byKey, r.spaced = nil, nil
	s := strokeTold(e, held)
	r.keysDown[e.Key] = s
	if enters {
		return true, r.entered(n, s, held)
	}

	return true, r.spacePressed(n, s, held)
}

// clicksAt reports whether n is one whose Enter and Space are told with
// the click they make: Space is then not told again as the text it types.
func (r *Runtime) clicksAt(n *ui.Node, held Keys) bool {
	if n == nil || held.Ctrl || held.Alt || held.Meta {
		return false
	}

	return keysClicking(n) != clicksBy{}
}

// entered is Enter on n. A link is followed as it hears the keydown, but not again as the key
// repeats; anything else is clicked by the keypress, which goes to what has the focus by then.
func (r *Runtime) entered(n *ui.Node, s stroke, held Keys) bool {
	if r.fired(n, "keydown", s.carries(held)) {
		return true
	}

	target := r.keyTarget()
	link := target.TagName() == webdom.A
	if link && target == n && !s.repeat {
		return r.keyClicked(n, held)
	}
	if r.fired(target, "keypress", s.typing(held)) || link {
		return true
	}

	clicked := r.keyTarget()

	return keysClicking(clicked).enter && r.keyClicked(clicked, held)
}

// spacePressed is Space on n as it goes down. What the scripts do with its keypress changes
// nothing of the click.
func (r *Runtime) spacePressed(n *ui.Node, s stroke, held Keys) bool {
	if r.fired(n, "keydown", s.carries(held)) {
		return true
	}
	if r.keyTarget() == n && keysClicking(n).space {
		r.spaced = n
	}
	r.fired(r.keyTarget(), "keypress", s.typing(held))

	return false
}

// spaceReleased is Space let go of, which clicks what it went down on where that has the focus
// still. It reports whether ui must leave the click.
func (r *Runtime) spaceReleased(s stroke, held Keys) bool {
	n := r.spaced
	r.spaced = nil
	prevented := r.fired(r.keyTarget(), "keyup", s.carries(held))

	return prevented || n != nil && r.keyTarget() == n && r.keyClicked(n, held)
}

// keyClicked tells the scripts of a key's click on n and of the submit it
// makes, and reports whether ui must leave the key: they prevented either, or
// acted on the click themselves. Else ui acts on the key next: what it then
// asks of n is of this click.
func (r *Runtime) keyClicked(n *ui.Node, held Keys) bool {
	click := with(held, byKeyboard())
	click[carries] = true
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
