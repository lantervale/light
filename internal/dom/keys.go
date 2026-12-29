package dom

import (
	device "github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// pressed is told of a key pressed in the page before ui acts on it
// (web.Tree.Pressed), and reports whether ui must not: the scripts are
// told at once, when the page hears the keys, of a key that types
// nothing, as keydown then keyup. The keys that type are told with
// their text by the screen, a field's by its own handlers (Tree.Heard).
// Enter and Space on what they click are told at once too, with the click.
// Esc on a dialog shown modal is the page's, and on a popover: its
// script closes it or not, ui nothing.
func (r *Runtime) pressed(e ui.Event) bool {
	if r.closed || !r.hears() {
		return false
	}
	held := Keys{Ctrl: e.Control, Shift: e.Shift, Alt: e.Alt, Meta: e.Super}
	told, prevented := false, false
	r.carried = false
	r.whenFree(func() { told, prevented = r.clickedByKey(e, held) })
	if told || r.carried {
		return prevented || r.carried
	}

	name, silent := named(e.Key)
	if !silent || inField(e.Node) {
		return false
	}
	r.escapeTaken = false
	escapedModal := e.Key == device.KeyEscape && len(r.modals) > 0
	r.whenFree(func() { prevented = r.keyed(name, name, held) })

	return prevented || escapedModal || r.escapeTaken
}

// hears reports whether the page hears the keys pressed in the window.
func (r *Runtime) hears() bool {
	return r.host.Hears == nil || r.host.Hears()
}

// inField reports whether n is a field, whose keys ui tells its own
// handlers of.
func inField(n *ui.Node) bool {
	if n == nil {
		return false
	}
	switch n.TagName() {
	case webdom.Input, webdom.Textarea, webdom.Select:
		return true
	}
	return false
}

// enterKey is Enter as scripts name it, its key and its code.
const enterKey = "Enter"

// named is the name of a key that types nothing, as scripts know it,
// and whether k is one.
func named(k device.Key) (string, bool) {
	switch k { //nolint:exhaustive // only the keys that type nothing are named here
	case device.KeyEnter, device.KeyPadEnter:
		return enterKey, true
	case device.KeyEscape:
		return "Escape", true
	case device.KeyBackspace:
		return "Backspace", true
	case device.KeyTab:
		return "Tab", true
	case device.KeyDelete:
		return "Delete", true
	case device.KeyLeft:
		return "ArrowLeft", true
	case device.KeyRight:
		return "ArrowRight", true
	case device.KeyUp:
		return "ArrowUp", true
	case device.KeyDown:
		return "ArrowDown", true
	case device.KeyHome:
		return "Home", true
	case device.KeyEnd:
		return "End", true
	default:
		return "", false
	}
}
