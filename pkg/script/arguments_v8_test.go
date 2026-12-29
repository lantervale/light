//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/pkg/script"
)

// functionOf is the function a source is the text of.
func functionOf(t *testing.T, ctx script.Context, source string) script.Function {
	t.Helper()
	got, err := ctx.Run("("+source+")", "function.js")
	require.NoError(t, err)
	fn, ok := got.(script.Function)
	require.True(t, ok, "%T is no function", got)

	return fn
}

// TestTheArgumentsOfACallAreNotKept calls a function as often as a page draws frames in some
// seconds, with each kind of argument: neither the engine nor its scripts hold more after.
func TestTheArgumentsOfACallAreNotKept(t *testing.T) {
	const calls = 2000
	long := strings.Repeat("ten bytes ", 1000)
	for name, argument := range map[string]func(i int) any{
		"a text":   func(i int) any { return strconv.Itoa(i) + long },
		"a number": func(i int) any { return float64(i) + 0.5 },
		"an object": func(i int) any {
			return map[string]any{"at": i, "text": strconv.Itoa(i) + long}
		},
		"true":    func(int) any { return true },
		"nothing": func(int) any { return nil },
	} {
		t.Run(name, func(t *testing.T) {
			ctx := open(t, script.Options{})
			fn := functionOf(t, ctx, "(kind, value) => kind + typeof value")
			call := func(times int) {
				for i := range times {
					_, err := fn.Call("tick", argument(i))
					require.NoError(t, err)
				}
			}
			call(10)
			kept, held := script.Retained(ctx), script.HeapUsed(ctx)

			call(calls)

			assert.LessOrEqual(t, script.Retained(ctx), kept+2, "values kept for Go")
			assert.Less(t, script.HeapUsed(ctx), held+200_000, "bytes held by the scripts")
		})
	}
}

// TestAnArgumentAScriptKeepsStays has the script keep what it was handed, and a function be handed
// back to it twice.
func TestAnArgumentAScriptKeepsStays(t *testing.T) {
	ctx := open(t, script.Options{})
	keep := functionOf(t, ctx, "(value) => { globalThis.kept = value; }")
	double := functionOf(t, ctx, "(n) => 2 * n")
	apply := functionOf(t, ctx, "(fn, n) => fn(n)")

	_, err := keep.Call(map[string]any{"list": []int{1, 2, 3}, "name": "kept"})
	require.NoError(t, err)
	script.HeapUsed(ctx)
	got, err := ctx.Run("kept.name + kept.list.length", "kept.js")
	require.NoError(t, err)
	assert.Equal(t, "kept3", got)

	for range 2 {
		got, err = apply.Call(double, 21)
		require.NoError(t, err)
		assert.InDelta(t, 42, got, 0)
	}
}
