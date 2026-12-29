package dom

import (
	"strings"

	"github.com/lantervale/light/internal/webdom"
)

// An input is ticked or not whatever its type, and only a checkbox and a radio show it. It goes by
// its checked attribute until a script or the reader ticks it, or lets go of it: from then on the
// attribute says only what a reset goes back to.

// isBox reports whether n is an input that shows whether it is ticked: ui keeps it of these.
func isBox(n *webdom.Node) bool { return inputOf(n, checkbox) || inputOf(n, radios) }

// ticked reports whether the input n is ticked.
func (r *Runtime) ticked(n *webdom.Node) bool {
	if u := r.tree.Node(n); u != nil && isBox(n) {
		return r.doc.Checked(u)
	}

	return about(n).ticked || !about(n).byHand && has(n, checked)
}

// tick has the input n be ticked, or not.
func (r *Runtime) tick(n *webdom.Node, on bool) {
	if u := r.tree.Node(n); u != nil && isBox(n) {
		r.doc.SetChecked(u, on)
		r.staysIndeterminate(n)
		return
	}
	if about(n).ticked != on {
		r.note(n, func(k *nodeRecord) { k.ticked = on })
	}
}

// tickedAsWritten has the input n follow its checked attribute, unless it was ticked by hand.
func (r *Runtime) tickedAsWritten(n *webdom.Node) {
	if webdom.IsHTML(n, input) && !about(n).byHand {
		r.tick(n, has(n, checked))
	}
}

func (r *Runtime) checked(n *webdom.Node, _ arguments) (any, error) { return r.ticked(n), nil }

func (r *Runtime) setChecked(n *webdom.Node, a arguments) (any, error) {
	r.setByHand(n)
	r.tick(n, a.flag(1))
	r.othersLetGo(n)

	return nothing()
}

// othersLetGo notes that a radio button that n's being chosen let go of was changed by hand too.
func (r *Runtime) othersLetGo(n *webdom.Node) {
	if !radio(n) {
		return
	}
	for _, other := range radioGroup(n) {
		if has(other, checked) && !r.ticked(other) {
			r.setByHand(other)
		}
	}
}

// resetChecked has the input n be as its attribute says, as its form is reset.
func (r *Runtime) resetChecked(n *webdom.Node, _ arguments) (any, error) {
	r.forgetByHand(n)
	r.tickedAsWritten(n)

	return nothing()
}

// retick is asked before the attribute name of n changes, and answers what to do after: an input
// that becomes of another type stays ticked, or not.
func (r *Runtime) retick(n *webdom.Node, name string) func() {
	if !strings.EqualFold(name, "type") || !webdom.IsHTML(n, input) {
		return func() {}
	}

	was := r.ticked(n)

	return func() { r.tick(n, was) }
}

// tickCopy has c, a copy of n, be ticked as n is.
func (r *Runtime) tickCopy(n, c *webdom.Node) {
	if !webdom.IsHTML(n, input) {
		return
	}
	if about(n).byHand {
		r.setByHand(c)
	}
	r.tick(c, r.ticked(n))
}
