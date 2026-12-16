package devtools

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

// The kinds of value a page's script packs for its databases, by the
// byte that begins each (internal/dom/js/58-indexeddb.js, V).
const (
	cloneUndefined byte = iota
	cloneNull
	cloneTrue
	cloneFalse
	cloneNumber
	cloneLatin
	cloneText
	cloneBigint
	cloneAgain
	cloneBoxed
	cloneDate
	cloneRegexp
	cloneBuffer
	cloneView
	cloneMap
	cloneSet
	cloneDOMException
	cloneError
	cloneBlob
	cloneFile
	cloneArray
	cloneObject
)

// deepestClone is how deep a stored value is read before it is given up.
const deepestClone = 64

// jsonNull is JSON's null, what undefined, NaN and the infinities are.
const jsonNull = "null"

// errorName and errorMessage are the fields an error is read as.
const (
	errorName    = "name"
	errorMessage = "message"
)

var errClone = errors.New("a stored value light did not write")

// field is a member of an object read, in its order.
type field struct {
	name  string
	value any
}

// object is an object read: its fields in their order.
type object []field

// words is what JSON has no form of, said as a string.
type words string

// reading reads the bytes of a value.
type reading struct {
	b   []byte
	at  int
	err error
}

// readClone is a stored value as the developer tools show it: nil for
// null and undefined, a bool, a float64, a string, a time.Time, a []any,
// an object, or words for the rest.
func readClone(b []byte) (any, error) {
	r := &reading{b: b}
	value := r.value(0)
	if r.err == nil && r.at != len(b) {
		r.err = errClone
	}
	return value, r.err
}

func (r *reading) take(n int) []byte {
	if r.err != nil || n < 0 || r.at+n > len(r.b) {
		r.err = errClone
		return nil
	}
	taken := r.b[r.at : r.at+n]
	r.at += n
	return taken
}

func (r *reading) byte() byte {
	taken := r.take(1)
	if taken == nil {
		return 0
	}
	return taken[0]
}

func (r *reading) count() int {
	taken := r.take(4)
	if taken == nil {
		return 0
	}
	return int(binary.BigEndian.Uint32(taken))
}

func (r *reading) float() float64 {
	taken := r.take(8)
	if taken == nil {
		return 0
	}
	return math.Float64frombits(binary.BigEndian.Uint64(taken))
}

// text reads a text of kind: Latin-1 bytes, or UTF-16 units.
func (r *reading) text(kind byte) string {
	length := r.count()
	if kind == cloneLatin {
		latin := r.take(length)
		runes := make([]rune, len(latin))
		for i, b := range latin {
			runes[i] = rune(b)
		}
		return string(runes)
	}
	wide := r.take(length * 2)
	units := make([]uint16, len(wide)/2)
	for i := range units {
		units[i] = uint16(wide[2*i]) | uint16(wide[2*i+1])<<8
	}
	return string(utf16.Decode(units))
}

// string reads a text with its kind before it.
func (r *reading) string() string {
	kind := r.byte()
	if kind != cloneLatin && kind != cloneText {
		r.err = errClone
		return ""
	}
	return r.text(kind)
}

func (r *reading) value(depth int) any {
	if depth > deepestClone {
		r.err = errClone
		return nil
	}
	kind := r.byte()
	switch kind {
	case cloneUndefined, cloneNull:
		return nil
	case cloneTrue:
		return true
	case cloneFalse:
		return false
	case cloneNumber:
		return r.float()
	case cloneLatin, cloneText:
		return r.text(kind)
	case cloneBigint:
		return words(r.string() + "n")
	case cloneAgain:
		r.count()
		return words("(the same object again)")
	case cloneBoxed:
		return r.value(depth + 1)
	case cloneDate:
		return time.UnixMilli(int64(r.float())).UTC()
	case cloneRegexp:
		source := r.string()
		return words("/" + source + "/" + r.string())
	case cloneBuffer:
		return words("ArrayBuffer (" + strconv.Itoa(len(r.take(r.count()))) + " bytes)")
	}
	return r.composite(kind, depth)
}

// composite reads the values made of others.
func (r *reading) composite(kind byte, depth int) any {
	switch kind {
	case cloneView:
		r.byte()
		r.value(depth + 1)
		r.count()
		return words("a typed array of " + strconv.Itoa(r.count()))
	case cloneMap:
		return r.mapped(depth)
	case cloneSet:
		items := make([]any, r.count())
		for i := range items {
			items[i] = r.value(depth + 1)
		}
		return items
	case cloneDOMException:
		message := r.string()
		return object{{errorName, r.string()}, {errorMessage, message}}
	case cloneError:
		return r.error(depth)
	case cloneBlob, cloneFile:
		return r.blob(kind)
	case cloneArray, cloneObject:
		return r.members(kind, depth)
	}
	r.err = errClone
	return nil
}

// mapped reads a Map: an object when its keys are strings, else its
// pairs.
func (r *reading) mapped(depth int) any {
	size := r.count()
	fields := object{}
	var pairs []any
	named := true
	for range size {
		key := r.value(depth + 1)
		value := r.value(depth + 1)
		name, ok := key.(string)
		named = named && ok
		fields = append(fields, field{name, value})
		pairs = append(pairs, []any{key, value})
	}
	if named {
		return fields
	}
	return pairs
}

func (r *reading) error(depth int) any {
	name := r.string()
	message := r.string()
	r.value(depth + 1)
	if r.byte() != 0 {
		r.value(depth + 1)
	}
	return object{{errorName, name}, {errorMessage, message}}
}

func (r *reading) blob(kind byte) any {
	name := ""
	if kind == cloneFile {
		name = r.string() + ", "
		r.float()
	}
	media := r.string()
	size := len(r.take(r.count()))
	what := "Blob ("
	if kind == cloneFile {
		what = "File ("
	}
	return words(what + name + media + ", " + strconv.Itoa(size) + " bytes)")
}

// members reads an array's items or an object's fields: an array keeps
// its length, its items by their index.
func (r *reading) members(kind byte, depth int) any {
	length := 0
	if kind == cloneArray {
		length = r.count()
	}
	fields := object{}
	for left := r.count(); left > 0 && r.err == nil; left-- {
		name := r.string()
		fields = append(fields, field{name, r.value(depth + 1)})
	}
	if kind == cloneObject {
		return fields
	}
	items := make([]any, min(length, len(fields)))
	for _, f := range fields {
		if i, err := strconv.Atoi(f.name); err == nil && i >= 0 && i < len(items) {
			items[i] = f.value
		}
	}
	return items
}

// cloneJSON is a value read as JSON, each level indented by indent, on
// one line when indent is "".
func cloneJSON(value any, indent string) string {
	var b strings.Builder
	writeJSON(&b, value, indent, "")
	return b.String()
}

func writeJSON(b *strings.Builder, value any, indent, at string) {
	inner := at + indent
	open := func(mark byte) {
		b.WriteByte(mark)
	}
	gap := func(first bool) {
		if !first {
			b.WriteByte(',')
		}
		if indent != "" {
			b.WriteString("\n" + inner)
		}
	}
	end := func(mark byte, empty bool) {
		if indent != "" && !empty {
			b.WriteString("\n" + at)
		}
		b.WriteByte(mark)
	}
	switch v := value.(type) {
	case object:
		open('{')
		for i, f := range v {
			gap(i == 0)
			b.WriteString(quoted(f.name))
			b.WriteByte(':')
			if indent != "" {
				b.WriteByte(' ')
			}
			writeJSON(b, f.value, indent, inner)
		}
		end('}', len(v) == 0)
	case []any:
		open('[')
		for i, item := range v {
			gap(i == 0)
			writeJSON(b, item, indent, inner)
		}
		end(']', len(v) == 0)
	default:
		b.WriteString(scalarJSON(value))
	}
}

// scalarJSON is a value that holds no other as JSON.
func scalarJSON(value any) string {
	switch v := value.(type) {
	case nil:
		return jsonNull
	case bool:
		return strconv.FormatBool(v)
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return jsonNull
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	case string:
		return quoted(v)
	case words:
		return quoted(string(v))
	case time.Time:
		return quoted(v.Format("2006-01-02T15:04:05.000Z"))
	}
	return jsonNull
}

func quoted(text string) string {
	data, err := json.Marshal(text)
	if err != nil {
		return `""`
	}
	return string(data)
}

// fieldAt is the value at a dotted path in an object read, nil when
// there is none.
func fieldAt(value any, path string) any {
	for name := range strings.SplitSeq(path, ".") {
		fields, ok := value.(object)
		if !ok {
			return nil
		}
		value = nil
		for _, f := range fields {
			if f.name == name {
				value = f.value
			}
		}
	}
	return value
}
