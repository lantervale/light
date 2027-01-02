package web_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/gobold"

	"github.com/lantervale/light/internal/web"
)

func TestBytesAreReadAsAFontOrNot(t *testing.T) {
	t.Parallel()

	require.NoError(t, web.ReadFont(gobold.TTF))

	require.Error(t, web.ReadFont(nil))
	require.Error(t, web.ReadFont(make([]byte, 8)))
	assert.Error(t, web.ReadFont(gobold.TTF[:len(gobold.TTF)/2]))
}
