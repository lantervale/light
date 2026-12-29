// Package keyboard names the keys of a keyboard as a page's scripts know them: by what they are
// called (key), where they are (code), and the number that older scripts read (keyCode).
package keyboard

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lantervale/ember/input"
)

// The sides a key may be on (KeyboardEvent.location).
const (
	Left = iota + 1
	Right
	Pad
)

// key is a key that is neither a letter nor a digit.
type key struct {
	// name is what a key that types nothing is called, code where it is.
	name, code string
	number     int
	location   int
	// plain and shifted are what it types on a US keyboard.
	plain, shifted rune
}

const enter = "Enter"

const (
	firstFunction, lastFunction = input.KeyF1, input.KeyF24
	functionNumber              = 112
	firstPad, lastPad           = input.KeyPad0, input.KeyPad9
	padNumber                   = 96
)

//nolint:gochecknoglobals,mnd,exhaustive // a table of numbers as browsers give them, for the keys that need one
var keys = map[input.Key]key{
	input.KeySpace:        {code: "Space", number: 32, plain: ' ', shifted: ' '},
	input.KeyApostrophe:   {code: "Quote", number: 222, plain: '\'', shifted: '"'},
	input.KeyComma:        {code: "Comma", number: 188, plain: ',', shifted: '<'},
	input.KeyMinus:        {code: "Minus", number: 189, plain: '-', shifted: '_'},
	input.KeyPeriod:       {code: "Period", number: 190, plain: '.', shifted: '>'},
	input.KeySlash:        {code: "Slash", number: 191, plain: '/', shifted: '?'},
	input.KeySemicolon:    {code: "Semicolon", number: 186, plain: ';', shifted: ':'},
	input.KeyEqual:        {code: "Equal", number: 187, plain: '=', shifted: '+'},
	input.KeyLeftBracket:  {code: "BracketLeft", number: 219, plain: '[', shifted: '{'},
	input.KeyBackslash:    {code: "Backslash", number: 220, plain: '\\', shifted: '|'},
	input.KeyRightBracket: {code: "BracketRight", number: 221, plain: ']', shifted: '}'},
	input.KeyGraveAccent:  {code: "Backquote", number: 192, plain: '`', shifted: '~'},

	input.KeyEscape:      {name: "Escape", code: "Escape", number: 27},
	input.KeyEnter:       {name: enter, code: enter, number: 13},
	input.KeyTab:         {name: "Tab", code: "Tab", number: 9},
	input.KeyBackspace:   {name: "Backspace", code: "Backspace", number: 8},
	input.KeyInsert:      {name: "Insert", code: "Insert", number: 45},
	input.KeyDelete:      {name: "Delete", code: "Delete", number: 46},
	input.KeyRight:       {name: "ArrowRight", code: "ArrowRight", number: 39},
	input.KeyLeft:        {name: "ArrowLeft", code: "ArrowLeft", number: 37},
	input.KeyDown:        {name: "ArrowDown", code: "ArrowDown", number: 40},
	input.KeyUp:          {name: "ArrowUp", code: "ArrowUp", number: 38},
	input.KeyPageUp:      {name: "PageUp", code: "PageUp", number: 33},
	input.KeyPageDown:    {name: "PageDown", code: "PageDown", number: 34},
	input.KeyHome:        {name: "Home", code: "Home", number: 36},
	input.KeyEnd:         {name: "End", code: "End", number: 35},
	input.KeyCapsLock:    {name: "CapsLock", code: "CapsLock", number: 20},
	input.KeyScrollLock:  {name: "ScrollLock", code: "ScrollLock", number: 145},
	input.KeyNumLock:     {name: "NumLock", code: "NumLock", number: 144},
	input.KeyPrintScreen: {name: "PrintScreen", code: "PrintScreen", number: 44},
	input.KeyPause:       {name: "Pause", code: "Pause", number: 19},
	input.KeyMenu:        {name: "ContextMenu", code: "ContextMenu", number: 93},

	input.KeyPadDecimal:  {code: "NumpadDecimal", number: 110, location: Pad, plain: '.', shifted: '.'},
	input.KeyPadDivide:   {code: "NumpadDivide", number: 111, location: Pad, plain: '/', shifted: '/'},
	input.KeyPadMultiply: {code: "NumpadMultiply", number: 106, location: Pad, plain: '*', shifted: '*'},
	input.KeyPadSubtract: {code: "NumpadSubtract", number: 109, location: Pad, plain: '-', shifted: '-'},
	input.KeyPadAdd:      {code: "NumpadAdd", number: 107, location: Pad, plain: '+', shifted: '+'},
	input.KeyPadEqual:    {code: "NumpadEqual", number: 187, location: Pad, plain: '=', shifted: '='},
	input.KeyPadEnter:    {name: enter, code: "NumpadEnter", number: 13, location: Pad},

	input.KeyLeftShift:    {name: "Shift", code: "ShiftLeft", number: 16, location: Left},
	input.KeyLeftControl:  {name: "Control", code: "ControlLeft", number: 17, location: Left},
	input.KeyLeftAlt:      {name: "Alt", code: "AltLeft", number: 18, location: Left},
	input.KeyLeftSuper:    {name: "Meta", code: "MetaLeft", number: 91, location: Left},
	input.KeyRightShift:   {name: "Shift", code: "ShiftRight", number: 16, location: Right},
	input.KeyRightControl: {name: "Control", code: "ControlRight", number: 17, location: Right},
	input.KeyRightAlt:     {name: "Alt", code: "AltRight", number: 18, location: Right},
	input.KeyRightSuper:   {name: "Meta", code: "MetaRight", number: 93, location: Right},
}

// shiftedDigits are what the digits type with Shift held, from 0.
const shiftedDigits = ")!@#$%^&*("

// character is the letter or the digit that names k.
func character(k input.Key) string { return fmt.Sprintf("%c", int(k)) }

func letter(k input.Key) bool { return k >= input.KeyA && k <= input.KeyZ }
func digit(k input.Key) bool  { return k >= input.Key0 && k <= input.Key9 }

// Name is what a key that types nothing is called, "" for one that types.
func Name(k input.Key) string {
	if k >= firstFunction && k <= lastFunction {
		return "F" + strconv.Itoa(int(k-firstFunction)+1)
	}

	return keys[k].name
}

// Typed is what k types on a US keyboard, "" for nothing.
func Typed(k input.Key, shift bool) string {
	typed := keys[k]
	switch {
	case letter(k) && shift:
		return character(k)
	case letter(k):
		return strings.ToLower(character(k))
	case digit(k) && shift:
		return shiftedDigits[k-input.Key0 : k-input.Key0+1]
	case digit(k):
		return character(k)
	case k >= firstPad && k <= lastPad:
		return strconv.Itoa(int(k - firstPad))
	case typed.plain == 0:
		return ""
	case shift:
		return string(typed.shifted)
	}

	return string(typed.plain)
}

// Code is where k is on the keyboard, "" for a key that has no name for it.
func Code(k input.Key) string {
	switch {
	case letter(k):
		return "Key" + character(k)
	case digit(k):
		return "Digit" + character(k)
	case k >= firstPad && k <= lastPad:
		return "Numpad" + strconv.Itoa(int(k-firstPad))
	case k >= firstFunction && k <= lastFunction:
		return Name(k)
	}

	return keys[k].code
}

// Number is the number that older scripts know k by, 0 for none.
func Number(k input.Key) int {
	switch {
	case letter(k), digit(k):
		return int(k)
	case k >= firstPad && k <= lastPad:
		return int(k-firstPad) + padNumber
	case k >= firstFunction && k <= lastFunction:
		return int(k-firstFunction) + functionNumber
	}

	return keys[k].number
}

// Location is the side of the keyboard k is on, 0 for one that is there once.
func Location(k input.Key) int {
	if k >= firstPad && k <= lastPad {
		return Pad
	}

	return keys[k].location
}

// Typing is the key of a US keyboard that types r, and whether with Shift; false for none.
func Typing(r rune) (input.Key, bool, bool) {
	switch {
	case r >= 'a' && r <= 'z':
		return input.Key(r - 'a' + 'A'), false, true
	case r >= 'A' && r <= 'Z':
		return input.Key(r), true, true
	case r >= '0' && r <= '9':
		return input.Key(r), false, true
	}
	if at := strings.IndexRune(shiftedDigits, r); at >= 0 {
		return input.Key0 + input.Key(at), true, true
	}
	for of, typed := range keys {
		if typed.location == Pad {
			continue
		}
		if typed.plain == r {
			return of, false, true
		}
		if typed.shifted == r {
			return of, true, true
		}
	}

	return input.KeyUnknown, false, false
}
