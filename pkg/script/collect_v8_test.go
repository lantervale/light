//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package script_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/pkg/script"
)

func TestCollectFreesWhatAScriptHoldsNoMore(t *testing.T) {
	ctx, err := script.New(script.Options{})
	require.NoError(t, err)
	t.Cleanup(ctx.Close)
	_, err = ctx.Run(`
		globalThis.held = {};
		globalThis.kept = new WeakRef(held);
		globalThis.gone = new WeakRef({});
	`, "page.js")
	require.NoError(t, err)

	ctx.Collect()

	left, err := ctx.Run(`[kept.deref() !== undefined, gone.deref() !== undefined].join()`, "page.js")
	require.NoError(t, err)
	assert.Equal(t, "true,false", left)
}

func TestCollectOnAClosedContextDoesNothing(t *testing.T) {
	ctx, err := script.New(script.Options{})
	require.NoError(t, err)
	ctx.Close()

	assert.NotPanics(t, ctx.Collect)
}
