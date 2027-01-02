package dom

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// TestAScriptAsksForEachStateThatChromeKnows: each answer is Chrome 159's, on the same elements.
func TestAScriptAsksForEachStateThatChromeKnows(t *testing.T) {
	t.Parallel()
	markup := `<div id="all"><video id="film"></video><audio id="song" muted></audio><p id="text" muted></p></div>`
	nodes, err := webdom.ParseFragment(markup, webdom.Within{Name: "body"}, true)
	require.NoError(t, err)
	root := nodes[0]

	matched := func(t *testing.T, selector string) string {
		t.Helper()
		parsed, unread := parseSelectors(selector)
		require.NoError(t, unread)

		var ids []string
		each(root, func(n *webdom.Node) {
			if parsed.matches(n, matcher{scope: root}) {
				ids = append(ids, web.IDOf(n))
			}
		})

		return strings.Join(ids, " ")
	}

	for _, state := range strings.Fields(`:fullscreen :picture-in-picture :playing :seeking :buffering :stalled
		:volume-locked :active-view-transition :active-view-transition-type(a) :active-view-transition-type(a,b)
		:target-current :target-before :target-after :interest-source :interest-target :xr-overlay :-webkit-drag
		:-webkit-full-screen :-webkit-full-screen-ancestor :-webkit-full-page-media :FullScreen ::details-content`) {
		t.Run(state, func(t *testing.T) {
			t.Parallel()

			assert.Empty(t, matched(t, state))
		})
	}

	assert.Equal(t, "film song", matched(t, ":paused"), "light plays nothing, and p can play nothing")
	assert.Equal(t, "song", matched(t, ":muted"), "its markup says so, and p has no sound")
	assert.Equal(t, "all film song text", matched(t, ":not(:fullscreen)"))
}

func TestAStateThatChromeDoesNotKnowIsRefused(t *testing.T) {
	t.Parallel()

	for _, selector := range []string{":foo", ":playing(a)", ":fullscreen()", ":active-view-transition-type",
		":active-view-transition-type()", ":active-view-transition-type(a,)", ":active-view-transition-type(a b)",
		":details-content"} {
		_, err := parseSelectors(selector)

		assert.Error(t, err, selector)
	}
}
