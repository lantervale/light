package dom

import (
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// capture is the element a script gave the pointer to until its button
// is up: its events go there wherever it is.
type capture struct {
	// asked is what the scripts asked for last, and on what the page was
	// told has it. They differ until the pointer's next event.
	asked, on *ui.Node
}

// setCapture gives n the pointer, when its button is down in this page.
func (r *Runtime) setCapture(n *webdom.Node, _ arguments) (any, error) {
	if r.press != nil && r.tree.Connected(n) {
		r.capture.asked = r.tree.Node(n)
	}
	return nothing()
}

func (r *Runtime) releaseCapture(n *webdom.Node, _ arguments) (any, error) {
	if r.captures(n) {
		r.capture.asked = nil
	}
	return nothing()
}

func (r *Runtime) hasCapture(n *webdom.Node, _ arguments) (any, error) {
	return r.captures(n), nil
}

func (r *Runtime) captures(n *webdom.Node) bool {
	asked := r.capture.asked
	return asked != nil && r.nodeOf(asked) == n
}

// captureTurns reports whether the page is to be told that an element
// got the pointer or lost it.
func (r *Runtime) captureTurns() bool {
	return r.capturing() != r.capture.on || r.capture.on != nil && !r.connected(r.capture.on)
}

// capturing is what the scripts gave the pointer to, nil once it left
// the page.
func (r *Runtime) capturing() *ui.Node {
	asked := r.capture.asked
	if asked != nil && !r.connected(asked) {
		return nil
	}
	return asked
}

// follow tells the page what the pointer is over, n unless an element
// has it, and that one got it or lost it.
func (r *Runtime) follow(n *ui.Node, at Point, held Keys) {
	r.lose(at, held)

	next := r.capturing()
	if next == nil {
		r.hover(n, at, held)
		return
	}

	r.hover(next, at, held)
	if next != r.capture.on {
		r.capture.on = next
		r.Fire(next, "gotpointercapture", r.captured(at, held))
	}
}

// dropGone tells the page that the element that had the pointer has left
// it, before an event that would go there. One a script let go while it
// was told it had the pointer still hears the event under way.
func (r *Runtime) dropGone(n *ui.Node, at Point, held Keys) {
	if on := r.capture.on; on != nil && !r.connected(on) {
		r.follow(n, at, held)
	}
}

// lose tells the page that what had the pointer has it no more, the
// document when it left the page.
func (r *Runtime) lose(at Point, held Keys) {
	had := r.capture.on
	if had == nil || had == r.capturing() {
		return
	}
	r.capture.on = nil

	const lost = "lostpointercapture"
	if r.connected(had) {
		r.Fire(had, lost, r.captured(at, held))
		return
	}
	r.fire(r.tree.Root(), lost, r.captured(at, held))
}

// captured is what the events of a capture carry.
func (r *Runtime) captured(at Point, held Keys) map[string]any {
	carried := pointerAt(at, held)
	if r.press != nil {
		carried["buttons"] = 1
		carried["pressure"] = heldPressure
	}
	return carried
}
