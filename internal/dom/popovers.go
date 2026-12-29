package dom

import (
	"slices"
	"strings"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// popoverOps are the operations of the page's popovers (js/43-popovers.js).
func (r *Runtime) popoverOps() {
	r.ops["popoverOpen"] = r.of(r.popoverOpen)
	r.ops["showPopover"] = r.of(r.showPopover)
	r.ops["hidePopover"] = r.of(r.hidePopover)
}

// escapes reports whether Esc is the page's now: its script closes the dialog shown modal or the
// popover that opened last, at once or when it is free, and ui none.
func (r *Runtime) escapes() bool {
	return len(r.modals) > 0 || slices.ContainsFunc(r.doc.OpenPopovers(), dismissible)
}

// dismissed are the kinds of popover that their reader closes. Any other is a manual one.
const dismissed = "auto hint"

// dismissible reports whether the reader closes the popover n.
func dismissible(n *ui.Node) bool {
	kind, _ := n.Attr("popover")

	return kind == "" || slices.Contains(strings.Fields(dismissed), strings.ToLower(kind))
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
