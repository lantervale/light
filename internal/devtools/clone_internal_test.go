package devtools

import (
	"encoding/binary"
	"math"
	"testing"
	"time"
	"unicode/utf16"
)

// packed writes values as a page's script packs them for its database.
type packed []byte

func (p packed) kind(k byte) packed { return append(p, k) }

func (p packed) count(n int) packed {
	return binary.BigEndian.AppendUint32(p, uint32(n))
}

func (p packed) float(f float64) packed {
	return binary.BigEndian.AppendUint64(p, math.Float64bits(f))
}

func (p packed) latin(text string) packed {
	return append(p.kind(cloneLatin).count(len(text)), text...)
}

func (p packed) wide(text string) packed {
	units := utf16.Encode([]rune(text))
	p = p.kind(cloneText).count(len(units))
	for _, unit := range units {
		p = append(p, byte(unit), byte(unit>>8))
	}
	return p
}

func TestAStoredValueIsReadAsJSONInTheOrderOfItsFields(t *testing.T) {
	at := time.Date(2026, 12, 16, 9, 12, 0, 0, time.UTC)
	value := packed{}.kind(cloneObject).count(5).
		latin("id").latin("n_8f3k2").
		latin("title").wide("Café ☕").
		latin("updatedAt").kind(cloneDate).float(float64(at.UnixMilli())).
		latin("tags").kind(cloneArray).count(2).count(2).latin("0").latin("home").latin("1").latin("travel").
		latin("done").kind(cloneFalse)
	read, err := readClone(value)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"n_8f3k2","title":"Café ☕","updatedAt":"2026-12-16T09:12:00.000Z","tags":["home","travel"],` +
		`"done":false}`
	if got := cloneJSON(read, ""); got != want {
		t.Fatalf("read as %s\nwant      %s", got, want)
	}
	pretty := cloneJSON(read, "  ")
	if pretty[:15] != "{\n  \"id\": \"n_8f" {
		t.Errorf("indented it starts %q", pretty[:15])
	}
	if got, ok := fieldAt(read, "updatedAt").(time.Time); !ok || !got.Equal(at) {
		t.Errorf("the field updatedAt is %v", fieldAt(read, "updatedAt"))
	}
}

func TestWhatJSONHasNoFormOfIsSaidInWords(t *testing.T) {
	buffer := packed{}.kind(cloneBuffer).count(3)
	buffer = append(buffer, 'a', 'b', 'c')
	cases := []struct {
		value packed
		want  string
	}{
		{packed{}.kind(cloneUndefined), `null`},
		{packed{}.kind(cloneNumber).float(math.NaN()), `null`},
		{packed{}.kind(cloneBigint).latin("12"), `"12n"`},
		{packed{}.kind(cloneRegexp).latin("a+").latin("g"), `"/a+/g"`},
		{buffer, `"ArrayBuffer (3 bytes)"`},
		{packed{}.kind(cloneMap).count(1).latin("a").kind(cloneNumber).float(1), `{"a":1}`},
		{packed{}.kind(cloneSet).count(1).kind(cloneNumber).float(1), `[1]`},
	}
	for _, c := range cases {
		read, err := readClone(c.value)
		if err != nil {
			t.Errorf("%s: %v", c.want, err)
			continue
		}
		if got := cloneJSON(read, ""); got != c.want {
			t.Errorf("read as %s, want %s", got, c.want)
		}
	}
	if _, err := readClone(packed{}.kind(cloneObject).count(3)); err == nil {
		t.Error("a value cut short reads")
	}
}
