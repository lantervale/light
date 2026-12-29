package dom

import (
	"strings"

	device "github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/keyboard"
	"github.com/lantervale/light/internal/webdom"
)

// pressed is told of a key pressed in the page before ui acts on it
// (web.Tree.Pressed), and reports whether ui must not. The scripts are told
// at once, when the page hears the keys: keydown, then keypress for a key
// that types, then beforeinput for one that edits the field it is in, each
// once no script prevented the one before. Enter and Space on what they
// click are told with the click, and Enter in a field by the field's own
// handlers (heard, breakLine). Esc on a dialog shown modal is the page's:
// its script closes the dialog or not, ui nothing.
func (r *Runtime) pressed(e ui.Event) bool {
	if r.closed || !r.hears() || e.Key == device.KeyUnknown || r.host.Keeps != nil && r.host.Keeps(e) {
		return false
	}
	held := heldWith(e)
	told, prevented := false, false
	r.carried = false
	r.whenFree(func() { told, prevented = r.clickedByKey(e, held) })
	if told || r.carried {
		return prevented || r.carried
	}
	if entersIn(e) {
		return false
	}

	strokes := r.strokesOf(e, held)
	r.whenFree(func() {
		for _, s := range strokes {
			prevented = r.struck(e.Key, s, held) || prevented
		}
	})
	r.keysStopped[e.Key] = prevented

	escapedModal := e.Key == device.KeyEscape && len(r.modals) > 0
	return prevented || escapedModal
}

// KeyPrevented reports whether the scripts prevented what the key k does, the last time it went
// down.
func (r *Runtime) KeyPrevented(k device.Key) bool { return r.keysStopped[k] }

// released is told of a key let go of (web.Tree.Released): the scripts hear of one they heard
// go down.
func (r *Runtime) released(e ui.Event) {
	s, down := r.keysDown[e.Key]
	delete(r.keysDown, e.Key)
	if !down || r.closed || !r.hears() {
		return
	}

	s.repeat = false
	r.waiting = append(r.waiting, func() { r.Fire(r.keyTarget(), "keyup", s.carries(heldWith(e))) })
}

func heldWith(e ui.Event) Keys {
	return Keys{Ctrl: e.Control, Shift: e.Shift, Alt: e.Alt, Meta: e.Super}
}

// hears reports whether the page hears the keys pressed in the window.
func (r *Runtime) hears() bool {
	return r.host.Hears == nil || r.host.Hears()
}

// entersIn reports whether e is Enter in a field that takes it, of which ui tells the field's own
// handlers (web.Tree.Heard).
func entersIn(e ui.Event) bool {
	if e.Node == nil || e.Key != device.KeyEnter && e.Key != device.KeyPadEnter {
		return false
	}
	name := e.Node.TagName()

	return name == webdom.Input || name == webdom.Textarea
}

// enterKey is Enter as scripts name it, its key and its code.
const enterKey = "Enter"

// composingNumber is the number of a key whose character is not made yet: an accent that waits
// for its letter, or what an input method composes.
const composingNumber = 229

// stroke is a key as scripts are told of it.
type stroke struct {
	key, code        string
	number, location int
	// types is the character of its keypress, 0 for a key that has none.
	types  rune
	repeat bool
}

func strokeOf(k device.Key, shift bool) stroke {
	name := keyboard.Name(k)
	if name == "" {
		name = keyboard.Typed(k, shift)
	}

	return stroke{key: name, code: keyboard.Code(k), number: keyboard.Number(k), location: keyboard.Location(k)}
}

// carries is what the stroke's keydown and keyup say, with the keys held.
func (s stroke) carries(held Keys) map[string]any {
	return with(held, map[string]any{
		keyField:   s.key,
		codeField:  s.code,
		"keyCode":  s.number,
		"location": s.location,
		"repeat":   s.repeat,
	})
}

// typing is what its keypress says.
func (s stroke) typing(held Keys) map[string]any {
	told := s.carries(held)
	told["keyCode"], told["charCode"] = int(s.types), int(s.types)

	return told
}

// strokesOf are the keys e tells of: one, but where a slow frame saw several typed. ui gives what
// they typed with the first of them then, and the others without a text.
func (r *Runtime) strokesOf(e ui.Event, held Keys) []stroke {
	s := strokeOf(e.Key, held.Shift)
	s.repeat = e.Repeat
	typed := []rune(e.Text)
	switch {
	case s.key == enterKey && !held.Ctrl && !held.Meta:
		s.types = '\r'
	case keyboard.Name(e.Key) != "" || held.Ctrl || held.Meta:
	case len(typed) == 1:
		s.key, s.types = e.Text, typed[0]
	case len(typed) > 1:
		r.toldAhead = len(typed) - 1
		r.keysDown[e.Key] = s

		return strokesTyping(typed)
	case r.toldAhead > 0:
		r.toldAhead--
		r.keysDown[e.Key] = s

		return nil
	default:
		s.number = composingNumber
		if held.Alt {
			s.key = "Dead"
		}
	}

	return []stroke{s}
}

func strokesTyping(typed []rune) []stroke {
	strokes := make([]stroke, 0, len(typed))
	for _, character := range typed {
		s := stroke{}
		if k, shift, known := keyboard.Typing(character); known {
			s = strokeOf(k, shift)
		}
		s.key, s.types = string(character), character
		strokes = append(strokes, s)
	}

	return strokes
}

// struck tells the scripts of a stroke of the key k as it goes down, and reports whether they
// prevented what it does.
func (r *Runtime) struck(k device.Key, s stroke, held Keys) bool {
	if _, ahead := r.keysDown[k]; !ahead || s.repeat {
		r.keysDown[k] = s
	}
	if r.fired(r.keyTarget(), "keydown", s.carries(held)) {
		return true
	}

	switch deletes := deletion(k, held); {
	case deletes != "":
		return r.edits(deletes, nil)
	case s.types == 0:
		return false
	case r.fired(r.keyTarget(), "keypress", s.typing(held)):
		return true
	case s.types == '\r':
		return false
	}

	return r.edits(insertText, s.key)
}

// insertText is the inputType of a character typed.
const insertText = "insertText"

// deletion is the inputType of what k takes out of a field, "" for a key that takes nothing.
func deletion(k device.Key, held Keys) string {
	way := "Backward"
	switch {
	case k == device.KeyDelete:
		way = "Forward"
	case k != device.KeyBackspace:
		return ""
	}

	switch {
	case held.Alt:
		return "deleteWord" + way
	case held.Meta:
		return "deleteSoftLine" + way
	}

	return "deleteContent" + way
}

// edit is a change ui is about to make in a field, for the input event that comes of it.
type edit struct {
	field *ui.Node
	kind  string
	data  any
}

// edits asks the scripts whether the field that has the focus may change so, by the text that is
// inserted or nil, and reports whether they prevented it.
func (r *Runtime) edits(kind string, inserted any) bool {
	field := r.keyTarget()
	if !r.typedIn(field) {
		return false
	}
	if r.fired(field, "beforeinput", map[string]any{inputTypeField: kind, "data": inserted}) {
		return true
	}

	before, typedBefore := r.editing.data.(string)
	text, types := inserted.(string)
	if types && typedBefore && r.editing.field == field {
		inserted = before + text
	}
	r.editing = edit{field: field, kind: kind, data: inserted}

	return false
}

// typedIn reports whether what is typed on n changes it.
func (r *Runtime) typedIn(n *ui.Node) bool {
	name := n.TagName()
	if name != webdom.Input && name != webdom.Textarea || !r.takesText(n) {
		return false
	}
	_, fixed := n.Attr("readonly")
	kind, _ := n.Attr("type")

	return !fixed && !strings.EqualFold(kind, "range") && !strings.EqualFold(kind, "file")
}

// edited is what the input event of field carries, nil where no key made the change.
func (r *Runtime) edited(field *ui.Node) map[string]any {
	made := r.editing
	if made.field != field {
		return nil
	}
	r.editing = edit{}

	return map[string]any{inputTypeField: made.kind, "data": made.data}
}
