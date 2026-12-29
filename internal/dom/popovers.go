package dom

import "github.com/lantervale/light/internal/webdom"

// popoverOps are the operations of the page's popovers (js/43-popovers.js).
func (r *Runtime) popoverOps() {
	r.ops["popoverOpen"] = r.of(r.popoverOpen)
	r.ops["showPopover"] = r.of(r.showPopover)
	r.ops["hidePopover"] = r.of(r.hidePopover)
	r.ops["escapeTaken"] = r.takeEscape
}

// takeEscape is told that the scripts closed a popover for the Esc that is pressed, which ui is to
// leave: it would close the next.
func (r *Runtime) takeEscape(arguments) (any, error) {
	r.escapeTaken = true
	return nothing()
}

// popoverOpen reports whether ui shows n as an open popover.
func (r *Runtime) popoverOpen(n *webdom.Node, _ arguments) (any, error) {
	shown := r.tree.Node(n)
	if shown == nil {
		return false, nil
	}
	return r.doc.PopoverOpen(shown), nil
}

// showPopover shows n as a popover in ui's top layer, the second node, if
// any, its invoker and implicit anchor.
func (r *Runtime) showPopover(n *webdom.Node, a arguments) (any, error) {
	shown := r.tree.Make(n)
	if shown == nil {
		return nothing()
	}
	source := r.tree.Node(r.nodes[int(a.number(1))])
	r.doc.ShowPopover(shown, source)
	return nothing()
}

// hidePopover hides the popover n in ui.
func (r *Runtime) hidePopover(n *webdom.Node, _ arguments) (any, error) {
	shown := r.tree.Node(n)
	if shown == nil {
		return nothing()
	}
	r.doc.HidePopover(shown)
	return nothing()
}
