package dom

import (
	"slices"

	"github.com/lantervale/ember/ui"
)

// crossing are the events of a pointer that comes over elements and
// leaves them, of the pointer's own kind or of the mouse's.
type crossing struct{ out, leave, over, enter string }

//nolint:gochecknoglobals // read-only tables
var (
	pointerCrossing = crossing{out: "pointerout", leave: "pointerleave", over: "pointerover", enter: "pointerenter"}
	mouseCrossing   = crossing{out: "mouseout", leave: "mouseleave", over: "mouseover", enter: "mouseenter"}
)

func (c crossing) events() []string { return []string{c.out, c.leave, c.over, c.enter} }

// HearsHover reports whether something in the page listens to the
// pointer coming over an element or leaving it.
func (r *Runtime) HearsHover() bool {
	return slices.ContainsFunc(pointerCrossing.events(), r.hearsPointer) ||
		slices.ContainsFunc(mouseCrossing.events(), r.hearsPointer)
}

// Hover tells the page's scripts the pointer is over n, nil for none of
// the page's elements: what it left since it was last told, innermost
// first, then what it came over, outermost first.
func (r *Runtime) Hover(n *ui.Node, at Point, held Keys) {
	if !r.HearsHover() && !r.captureTurns() {
		return
	}
	r.toldOver = chainOf(n)
	r.whenFree(func() { r.follow(n, at, held) })
}

// ToldOver reports whether n, nil for none, is what the page was last
// told the pointer is over, in the same elements.
func (r *Runtime) ToldOver(n *ui.Node) bool {
	for _, told := range r.toldOver {
		if n != told {
			return false
		}
		n = n.Parent()
	}

	return n == nil
}

func (r *Runtime) hover(n *ui.Node, at Point, held Keys) {
	was, now := r.hovered, chainOf(n)
	if slices.Equal(was, now) {
		return
	}
	r.hovered = now
	was = slices.DeleteFunc(was, func(left *ui.Node) bool { return !r.connected(left) })

	pointer := pointerAt(at, held)
	pointer[button] = -1
	mouse := mouseAt(at, held)
	mouse["detail"] = 0

	r.pointingAt("hover", now, func() {
		r.cross(pointerCrossing, was, now, pointer)
		r.cross(mouseCrossing, was, now, mouse)
	})
}

// cross sends the events of one kind for a pointer that was over the
// first chain and is over the second.
func (r *Runtime) cross(kind crossing, was, now []*ui.Node, carried map[string]any) {
	from, to := innermost(was), innermost(now)
	if r.press != nil {
		carried["buttons"] = 1
	}

	tell := func(n *ui.Node, event string, related *ui.Node) {
		if !r.hearsPointer(event) {
			return
		}
		carried["relatedTarget"] = r.refOf(related)
		r.Fire(n, event, carried)
	}

	if from != nil && from != to {
		tell(from, kind.out, to)
	}
	for _, left := range was {
		if !slices.Contains(now, left) {
			tell(left, kind.leave, to)
		}
	}

	if to != nil && from != to {
		tell(to, kind.over, from)
	}
	for _, entered := range slices.Backward(now) {
		if !slices.Contains(was, entered) {
			tell(entered, kind.enter, from)
		}
	}
}

// chainOf is n and the elements that hold it, innermost first.
func chainOf(n *ui.Node) []*ui.Node {
	var chain []*ui.Node
	for ; n != nil; n = n.Parent() {
		chain = append(chain, n)
	}
	return chain
}

func innermost(chain []*ui.Node) *ui.Node {
	if len(chain) == 0 {
		return nil
	}
	return chain[0]
}
