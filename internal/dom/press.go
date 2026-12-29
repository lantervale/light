package dom

import (
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// Point is a place of the page's view.
type Point struct{ X, Y float32 }

// press is the pointer held down in the page: the element it went down
// on, and whether a script prevented its pointerdown, which keeps the
// mouse events from the page until the pointer is up.
type press struct {
	on       *ui.Node
	silenced bool
}

// heldPressure is the pressure of a pointer that measures none while its
// button is down, as the standard has it.
const heldPressure = 0.5

// pointing is a pseudo-class of the pointer and all that it holds of. The
// scripts are told of the pointer before ui follows it in the frame:
// until they were, they find these elements in it, as in a browser.
type pointing struct {
	pseudo string
	nodes  []*ui.Node
}

// pointingAt tells the scripts of the pointer while pseudo holds of nodes.
func (r *Runtime) pointingAt(pseudo string, nodes []*ui.Node, tell func()) {
	was := r.pointing
	r.pointing = pointing{pseudo: pseudo, nodes: nodes}
	defer func() { r.pointing = was }()
	tell()
}

// Press tells the page's scripts the pointer went down on n, at a place
// of the page's view, with keys held: pointerdown, then mousedown.
func (r *Runtime) Press(n *ui.Node, at Point, held Keys) {
	r.whenFree(func() {
		r.pointingAt("active", chainOf(n), func() { r.down(n, at, held) })
	})
}

func (r *Runtime) down(n *ui.Node, at Point, held Keys) {
	pointer := pointerAt(at, held)
	pointer["buttons"] = 1
	pointer["pressure"] = heldPressure

	began := &press{on: n}
	r.press = began
	r.capture = capture{}
	began.silenced = r.Fire(n, "pointerdown", pointer)
	if began.silenced {
		return
	}

	mouse := mouseAt(at, held)
	mouse["buttons"] = 1
	r.Fire(n, "mousedown", mouse)
}

// The events of the pointer moving.
const (
	pointerMove = "pointermove"
	mouseMove   = "mousemove"
)

// Moved is a move of the pointer: the place of the page's view it came
// to, and how far that is from where it was.
type Moved struct{ At, By Point }

// HearsMoves reports whether something in the page listens to the
// pointer moving, or to what it comes over, or is to be told that an
// element captured it: until then, light need not say where it is.
func (r *Runtime) HearsMoves() bool {
	return r.hearsPointer(pointerMove) || r.hearsPointer(mouseMove) || r.HearsHover() || r.captureTurns()
}

func (r *Runtime) hearsPointer(event string) bool {
	return r.moves.heeded[event] || r.tree.Handled(event)
}

// Move tells the page's scripts the pointer moved over n, nil for a
// place outside the document it is pressed in: pointermove, then
// mousemove. It comes after Hover, which tells of a capture.
func (r *Runtime) Move(n *ui.Node, by Moved, held Keys) {
	r.whenFree(func() { r.moved(n, by, held) })
}

func (r *Runtime) moved(n *ui.Node, by Moved, held Keys) {
	r.dropGone(n, by.At, held)
	target := r.aimed(n)
	down := r.press != nil

	if r.hearsPointer(pointerMove) {
		pointer := movedBy(pointerAt(by.At, held), by, down)
		pointer[button] = -1
		if down {
			pointer["pressure"] = heldPressure
		}
		r.Fire(target, pointerMove, pointer)
	}

	silenced := down && r.press.silenced
	if r.hearsPointer(mouseMove) && !silenced {
		mouse := movedBy(mouseAt(by.At, held), by, down)
		mouse["detail"] = 0
		r.Fire(target, mouseMove, mouse)
	}
}

// movedBy adds to what an event carries how far the pointer moved and
// whether its button is down.
func movedBy(event map[string]any, by Moved, down bool) map[string]any {
	event["movementX"] = by.By.X
	event["movementY"] = by.By.Y
	if down {
		event["buttons"] = 1
	}
	return event
}

// aimed is the element the pointer's events go to over n: what captured
// it, else n, the page's root element for a place outside the page.
func (r *Runtime) aimed(n *ui.Node) *ui.Node {
	if r.capture.on != nil {
		return r.capture.on
	}
	if n == nil {
		return r.doc.HTML()
	}
	return n
}

// Release tells the page's scripts the pointer pressed in the page came
// up on n, nil for a place outside its document: pointerup, mouseup,
// and the click they make with the press. A link under it is then
// followed only if no script prevented the click; Frame forgets it, so
// Release comes after Frame in the frame of the click. It reports
// whether ui must leave the click, and has it do so: a script prevented
// it, or the page acts on it itself, once its reader has answered where
// a script asks one something.
func (r *Runtime) Release(n *ui.Node, at Point, held Keys) bool {
	left, inTime := false, true
	r.carried = false
	r.whenFree(func() { left = r.up(n, at, held, inTime) })
	inTime = false

	left = left || r.carried
	if left {
		r.doc.PreventClick()
	}
	return left
}

// carries is what a click carries that the page may act on itself (js/41-activation.js).
const carries = "carries"

// carry is told that the page acts on a click itself, before any of its listeners runs: one
// may ask its reader something, and ui goes on meanwhile.
func (r *Runtime) carry(arguments) (any, error) {
	r.carried = true
	return nothing()
}

// up is the release, told inTime where ui has not acted on it yet.
func (r *Runtime) up(n *ui.Node, at Point, held Keys, inTime bool) bool {
	ended := r.press
	if ended == nil {
		return false
	}
	if r.captureTurns() {
		r.follow(n, at, held)
	}
	r.dropGone(n, at, held)
	r.press = nil

	captor := r.capture.on
	target := r.aimed(n)
	r.Fire(target, "pointerup", pointerAt(at, held))
	if !ended.silenced {
		r.Fire(target, "mouseup", mouseAt(at, held))
	}

	if captor == nil {
		return r.clicked(holdingBoth(ended.on, n), at, held, inTime)
	}
	r.capture.asked = nil
	r.follow(n, at, held)
	prevented := r.clicked(captor, at, held, false)
	r.activation.captured = true
	return prevented
}

// Click is a press and its release on n, at one place.
func (r *Runtime) Click(n *ui.Node, x, y float32, held Keys) bool {
	at := Point{X: x, Y: y}
	r.Press(n, at, held)
	return r.Release(n, at, held)
}

// clicked tells the page of a click on n, nil or gone from it for none: a control that is
// disabled hears none, and a fieldset that is does.
func (r *Runtime) clicked(n *ui.Node, at Point, held Keys, inTime bool) bool {
	if n == nil || !r.connected(n) || disabled(n, matcher{}) && !webdom.IsHTML(n, fieldset) {
		return false
	}

	click := pointerAt(at, held)
	click["detail"] = 1
	click["isPrimary"] = false
	click[carries] = inTime
	prevented := r.Fire(n, "click", click)
	r.pickedByHand(n)

	r.byKey = nil
	r.activation = activation{target: n, prevented: prevented, standing: r.standing()}
	if form, pressed := r.submitted(n); form != nil && !prevented {
		r.activation.held = r.Fire(form, submit, r.by(pressed))
	}
	r.activation.focus = r.doc.FocusedElement()

	return prevented
}

// holdingBoth is the innermost element that holds a and b, nil when
// none does.
func holdingBoth(a, b *ui.Node) *ui.Node {
	for at := a; at != nil; at = at.Parent() {
		if inside(at, b) {
			return at
		}
	}
	return nil
}

// mouseAt is what a mouse event of the left button at p carries.
func mouseAt(p Point, held Keys) map[string]any {
	return with(held, map[string]any{
		"clientX": p.X,
		"clientY": p.Y,
		button:    0,
		"detail":  1,
	})
}

// pointerAt is what a pointer event of the mouse at p carries.
func pointerAt(p Point, held Keys) map[string]any {
	return with(held, map[string]any{
		"clientX":     p.X,
		"clientY":     p.Y,
		button:        0,
		"pointerId":   1,
		"pointerType": "mouse",
		"isPrimary":   true,
	})
}
