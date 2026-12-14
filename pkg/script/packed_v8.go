//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	v8 "github.com/lantervale/v8go-tommie"
)

// packSource makes the function scripts call for a bound one, of its two
// ways into Go. Every argument Go reads is a call into the engine, every
// value it was given another to release: so arguments that are strings,
// numbers, booleans, null or undefined, what light's own calls give, are
// packed into one string, which packed reads in one call. Any other
// value takes the general way, one argument each.
//
// Each argument is a letter: s and the string's length in UTF-16 code
// units, a colon and the string; n, the number's text and a semicolon;
// t, f; u for null and undefined. Negative zero, whose text is "0",
// takes the general way.
const packSource = `((general, packed) => function host(...args) {
	let s = "";
	for (let i = 0; i < args.length; i++) {
		const a = args[i];
		switch (typeof a) {
		case "string": s += "s" + a.length + ":" + a; break;
		case "number":
			if (a === 0 && 1 / a < 0) return general(...args);
			s += "n" + a + ";";
			break;
		case "boolean": s += a ? "t" : "f"; break;
		case "undefined": s += "u"; break;
		default:
			if (a !== null) return general(...args);
			s += "u";
		}
	}
	return packed(s);
})`

// errPacked is a packed call that packSource did not pack.
var errPacked = errors.New("light: a host call's arguments are not packed")

// unpacked reads the arguments packSource packed into s.
func unpacked(s string) ([]any, error) {
	args := make([]any, 0, 4)
	for len(s) > 0 {
		tag := s[0]
		s = s[1:]
		switch tag {
		case 's':
			colon := strings.IndexByte(s, ':')
			units, err := strconv.Atoi(s[:max(colon, 0)])
			if colon < 0 || err != nil {
				return nil, errPacked
			}
			s = s[colon+1:]
			end := utf16End(s, units)
			if end < 0 {
				return nil, errPacked
			}
			args = append(args, s[:end])
			s = s[end:]
		case 'n':
			semi := strings.IndexByte(s, ';')
			if semi < 0 {
				return nil, errPacked
			}
			n, err := strconv.ParseFloat(s[:semi], 64)
			if err != nil {
				return nil, errPacked
			}
			args = append(args, n)
			s = s[semi+1:]
		case 't':
			args = append(args, true)
		case 'f':
			args = append(args, false)
		case 'u':
			args = append(args, nil)
		default:
			return nil, errPacked
		}
	}
	return args, nil
}

// utf16End is where in s, UTF-8, the first units UTF-16 code units of
// the script's string end: a character past U+FFFF is two of them, and
// the replacement character V8 writes for a lone surrogate one. It is
// -1 when s is shorter.
func utf16End(s string, units int) int {
	i := 0
	for units > 0 {
		if i >= len(s) {
			return -1
		}
		if c := s[i]; c < utf8.RuneSelf {
			i++
			units--
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		if r > 0xFFFF {
			units -= 2
		} else {
			units--
		}
	}
	if units < 0 {
		return -1
	}
	return i
}

// packing is the function scripts call for a bound one whose two ways
// in are general and packed (packSource).
func (c *context) packing(general, packed *v8.Function) (*v8.Function, error) {
	if c.packer == nil {
		made, err := c.ctx.RunScript(packSource, "light:pack")
		if err != nil {
			return nil, err
		}
		if c.packer, err = made.AsFunction(); err != nil {
			return nil, err
		}
	}
	both, err := c.packer.Call(v8.Undefined(c.iso), general, packed)
	if err != nil {
		return nil, err
	}
	return both.AsFunction()
}

// boolean is true or false as the engine's, made once per context: each
// value made is a call into the engine, and another to release it.
func (c *context) boolean(b bool) (*v8.Value, error) {
	kept := &c.no
	if b {
		kept = &c.yes
	}
	if *kept == nil {
		made, err := v8.NewValue(c.iso, b)
		if err != nil {
			return nil, err
		}
		*kept = made
	}
	return *kept, nil
}
