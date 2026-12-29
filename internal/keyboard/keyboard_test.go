package keyboard_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/input"

	"github.com/lantervale/light/internal/keyboard"
)

// The names and numbers are those that Chrome 158 gives.
func TestAKeyIsNamedAsInABrowser(t *testing.T) {
	for k, want := range map[input.Key]struct { //nolint:exhaustive // one of each kind
		name, typed, shifted, code string
		number, location           int
	}{
		input.KeyA:           {"", "a", "A", "KeyA", 65, 0},
		input.Key1:           {"", "1", "!", "Digit1", 49, 0},
		input.Key0:           {"", "0", ")", "Digit0", 48, 0},
		input.KeyPeriod:      {"", ".", ">", "Period", 190, 0},
		input.KeySpace:       {"", " ", " ", "Space", 32, 0},
		input.KeyPad7:        {"", "7", "7", "Numpad7", 103, keyboard.Pad},
		input.KeyPadEnter:    {"Enter", "", "", "NumpadEnter", 13, keyboard.Pad},
		input.KeyF2:          {"F2", "", "", "F2", 113, 0},
		input.KeyF12:         {"F12", "", "", "F12", 123, 0},
		input.KeyDown:        {"ArrowDown", "", "", "ArrowDown", 40, 0},
		input.KeyRightShift:  {"Shift", "", "", "ShiftRight", 16, keyboard.Right},
		input.KeyLeftSuper:   {"Meta", "", "", "MetaLeft", 91, keyboard.Left},
		input.KeyUnknown:     {"", "", "", "", 0, 0},
		input.KeyGraveAccent: {"", "`", "~", "Backquote", 192, 0},
	} {
		assert.Equal(t, want.name, keyboard.Name(k), k)
		assert.Equal(t, want.typed, keyboard.Typed(k, false), k)
		assert.Equal(t, want.shifted, keyboard.Typed(k, true), k)
		assert.Equal(t, want.code, keyboard.Code(k), k)
		assert.Equal(t, want.number, keyboard.Number(k), k)
		assert.Equal(t, want.location, keyboard.Location(k), k)
	}
}

func TestACharacterIsTypedByItsKey(t *testing.T) {
	for r := rune(' '); r <= '~'; r++ {
		k, shift, known := keyboard.Typing(r)

		assert.True(t, known, string(r))
		assert.Equal(t, string(r), keyboard.Typed(k, shift), string(r))
	}

	_, _, known := keyboard.Typing('é')
	assert.False(t, known)
}
