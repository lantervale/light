//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/lantervale/light/pkg/script"
)

// TestABoundFunctionIsGivenStringsAsTheyWere passes the strings a host
// call's arguments are packed with, and those V8 writes in UTF-8 its own
// way: each comes to Go as it was.
func TestABoundFunctionIsGivenStringsAsTheyWere(t *testing.T) {
	ctx := open(t, script.Options{})
	var got []any
	_ = ctx.Bind("host", func(args []any) (any, error) { got = args; return true, nil })
	for _, c := range []struct {
		source string
		want   []any
	}{
		{`host()`, []any{}},
		{`host("")`, []any{""}},
		{`host("", "")`, []any{"", ""}},
		{`host("s3:abc", "n1;", "u", "t", "f")`, []any{"s3:abc", "n1;", "u", "t", "f"}},
		{`host("12:", ":12", "3")`, []any{"12:", ":12", "3"}},
		{`host("é", "日本", "a😀b", "😀")`, []any{"é", "日本", "a😀b", "😀"}},
		{`host("\0", "a\0b", "\n\t")`, []any{"\x00", "a\x00b", "\n\t"}},
		{`host("\uD800", "x\uDC00", "𐀀")`, []any{"�", "x�", "𐀀"}},
		{`host("x".repeat(70000), "y")`, []any{strings.Repeat("x", 70000), "y"}},
	} {
		got = nil
		if _, err := ctx.Run(c.source, "test.js"); err != nil {
			t.Fatalf("%s: %v", c.source, err)
		}
		if fmt.Sprintf("%q", got) != fmt.Sprintf("%q", c.want) {
			t.Errorf("%s gave %q, want %q", c.source, got, c.want)
		}
	}
}

// TestABoundFunctionIsGivenNumbersAsTheyWere passes the numbers whose
// text is not their plainest: each comes to Go as the same float64,
// the sign of zero kept.
func TestABoundFunctionIsGivenNumbersAsTheyWere(t *testing.T) {
	ctx := open(t, script.Options{})
	var got []any
	_ = ctx.Bind("host", func(args []any) (any, error) { got = args; return true, nil })
	_, err := ctx.Run(`host(0, -0, 12, -3.5, 0.1, 1e21, -1e-7, 5e-324, 1.7976931348623157e308, NaN, Infinity, -Infinity,
		"after")`, "test.js")
	if err != nil {
		t.Fatal(err)
	}
	want := []float64{0, math.Copysign(0, -1), 12, -3.5, 0.1, 1e21, -1e-7, 5e-324, math.MaxFloat64, math.NaN(),
		math.Inf(1), math.Inf(-1)}
	if len(got) != len(want)+1 || got[len(want)] != "after" {
		t.Fatalf("the function was given %#v", got)
	}
	for i, w := range want {
		n, is := got[i].(float64)
		same := is && (n == w && math.Signbit(n) == math.Signbit(w) || math.IsNaN(n) && math.IsNaN(w))
		if !same {
			t.Errorf("argument %d came as %#v, want %v", i, got[i], w)
		}
	}
}

// TestABoundFunctionIsGivenMixedValues mixes what packs, a string, a
// number, a boolean, null, with what does not, an object.
func TestABoundFunctionIsGivenMixedValues(t *testing.T) {
	ctx := open(t, script.Options{})
	var got []any
	_ = ctx.Bind("host", func(args []any) (any, error) { got = args; return true, nil })
	for _, c := range []struct {
		source string
		want   []any
	}{
		{`host("a", 1, true, false, null, undefined)`, []any{"a", 1.0, true, false, nil, nil}},
		{`host("a", [1], 2)`, []any{"a", []any{1.0}, 2.0}},
		{`host({k: "v"}, "b")`, []any{map[string]any{"k": "v"}, "b"}},
	} {
		got = nil
		if _, err := ctx.Run(c.source, "test.js"); err != nil {
			t.Fatalf("%s: %v", c.source, err)
		}
		if fmt.Sprintf("%#v", got) != fmt.Sprintf("%#v", c.want) {
			t.Errorf("%s gave %#v, want %#v", c.source, got, c.want)
		}
	}
}

// TestABoundFunctionsAnswersComeBack answers each kind of plain value,
// the same ones many times over: none is lost or kept.
func TestABoundFunctionsAnswersComeBack(t *testing.T) {
	ctx := open(t, script.Options{})
	_ = ctx.Bind("host", func(args []any) (any, error) {
		switch args[0] {
		case "yes":
			return true, nil
		case "no":
			return false, nil
		case "none":
			return nil, nil //nolint:nilnil // null is an answer it tests
		case "n":
			return 7, nil
		}
		return "s", nil
	})
	before := script.Retained(ctx)
	got, err := ctx.Run(`let said = ""; for (let i = 0; i < 300; i++) said = [host("yes"), host("no"), host("none"),
		host("n"), host("s"), host("yes") === true, host("no") === false].join(); said`, "test.js")
	if err != nil || got != "true,false,,7,s,true,true" {
		t.Fatalf("the answers were %v, %v", got, err)
	}
	if after := script.Retained(ctx); after > before+8 {
		t.Fatalf("%d values are kept after 2,100 answers, %d before", after, before)
	}
}
