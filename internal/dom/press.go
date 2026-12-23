package dom

import "github.com/lantervale/ember/ui"

// Point is a place of the page's view.
type Point struct{ X, Y float32 }

// press is the pointer held down in the page: the element it went down
// on, and whether a script prevented its pointerdown, which keeps the
// mouse events from the page until the pointer is up.
type press struct {
	on       *ui.Node
	silenced bool
}

// Press tells the page's scripts the pointer went down on n, at a place
// of the page's view, with keys held: pointerdown, then mousedown.
func (r *Runtime) Press(n *ui.Node, at Point, held Keys) {
	r.whenFree(func() { r.down(n, at, held) })
}

func (r *Runtime) down(n *ui.Node, at Point, held Keys) {
	pointer := pointerAt(at, held)
	pointer["buttons"] = 1
	pointer["pressure"] = 0.5
	prevented := r.Fire(n, "pointerdown", pointer)
	r.press = &press{on: n, silenced: prevented}
	if prevented {
		return
	}

	mouse := mouseAt(at, held)
	mouse["buttons"] = 1
	r.Fire(n, "mousedown", mouse)
}

// Release tells the page's scripts the pointer pressed in the page came
// up on n, nil for a place outside its document: pointerup, mouseup,
// and the click they make with the press. A link under it is then
// followed only if no script prevented the click; Frame forgets it, so
// Release comes after Frame in the frame of the click. It reports
// whether a script prevented the click.
func (r *Runtime) Release(n *ui.Node, at Point, held Keys) bool {
	prevented := false
	r.whenFree(func() { prevented = r.up(n, at, held) })
	return prevented
}

func (r *Runtime) up(n *ui.Node, at Point, held Keys) bool {
	ended := r.press
	if ended == nil {
		return false
	}
	r.press = nil

	target := n
	if target == nil {
		target = r.doc.HTML()
	}
	r.Fire(target, "pointerup", pointerAt(at, held))
	if !ended.silenced {
		r.Fire(target, "mouseup", mouseAt(at, held))
	}

	clicked := holdingBoth(ended.on, n)
	if clicked == nil {
		return false
	}
	return r.clicked(clicked, at, held)
}

// Click is a press and its release on n, at one place.
func (r *Runtime) Click(n *ui.Node, x, y float32, held Keys) bool {
	at := Point{X: x, Y: y}
	r.Press(n, at, held)
	return r.Release(n, at, held)
}

func (r *Runtime) clicked(n *ui.Node, at Point, held Keys) bool {
	click := pointerAt(at, held)
	click["detail"] = 1
	click["isPrimary"] = false
	prevented := r.Fire(n, "click", click)

	r.activation = activation{target: n, prevented: prevented}
	if form, pressed := r.submitted(n); form != nil && !prevented {
		r.activation.held = r.Fire(form, submit, r.by(pressed))
	}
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
