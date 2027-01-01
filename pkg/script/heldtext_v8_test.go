//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/pkg/script"
)

// tries is what a script's eval gives, or the name of its error.
const tries = `(() => { try { return eval("'runs'"); } catch (e) { return e.name; } })()`

// Whatever became of the one text let through, the next of the script's own is not.
func TestOneTextOfTheHostsIsLetThroughAndNoOther(t *testing.T) {
	c, err := script.New(script.Options{})
	require.NoError(t, err)
	defer c.Close()
	kept, err := c.Run(`globalThis.seen = []; (value) => { seen.push(String(value)); return seen.length; }`, "test.js")
	require.NoError(t, err)
	tells, is := kept.(script.Function)
	require.True(t, is)
	c.Forbid("no text", "")

	for _, text := range []string{"1", "", "// nothing", "this is no code", "throw 1", tries, `null.x`} {
		_, _ = c.Line(text, tells)
		got, failed := c.Run(tries, "test.js")
		require.NoError(t, failed)
		assert.Equal(t, "EvalError", got, "after the line %q", text)

		made, _ := c.Compile("event", text)
		got, failed = c.Run(tries, "test.js")
		require.NoError(t, failed)
		assert.Equal(t, "EvalError", got, "after compiling %q", text)
		if made == nil {
			continue
		}
		_, _ = made.Call(nil)
		made.Release()
	}

	seen, err := c.Run(`seen.join()`, "test.js")
	require.NoError(t, err)
	assert.Equal(t, "1,undefined,undefined,EvalError", seen, "an eval within a line is held")
}

func TestTextsAreLetThroughWhereNothingForbidsThem(t *testing.T) {
	c, err := script.New(script.Options{})
	require.NoError(t, err)
	defer c.Close()

	made, err := c.Compile("event", "return event + 1")
	require.NoError(t, err)
	defer made.Release()
	got, err := made.Call(2)
	require.NoError(t, err)

	assert.InDelta(t, 3, got, 0)
	got, err = c.Run(tries, "test.js")
	require.NoError(t, err)
	assert.Equal(t, "runs", got)
}
