//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // drives the Screen through its unexported parts

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAPageHearsLightsKeysFirstAndMayPreventThem presses light's own keys on a page that prevents
// all it hears, and on one that prevents nothing. Those of a tab and of a window are light's alone,
// as Chrome keeps them.
func TestAPageHearsLightsKeysFirstAndMayPreventThem(t *testing.T) {
	const page = `<script>const heard = [];
		addEventListener("keydown", (e) => { if (e.key.length === 1) heard.push(e.key); if (stops) e.preventDefault(); });
		</script>`
	command := "ctrl"
	if runtime.GOOS == macOS {
		command = "meta"
	}
	for _, c := range []struct {
		key       string
		kept      bool
		happened  func(d *driven) bool
		wantHeard string
	}{
		{"f", false, func(d *driven) bool { return d.doc.Focused(d.shown.find.query) }, `"f"`},
		{"l", false, func(d *driven) bool { return d.doc.Focused(d.address) }, `"l"`},
		{"-", false, func(d *driven) bool { return d.session().zoom != 0 }, `"-"`},
		{"t", true, func(d *driven) bool { return len(d.browser.Tabs) == 2 }, `""`},
	} {
		for _, stops := range []string{"false", "true"} {
			t.Run(c.key+" prevented "+stops, func(t *testing.T) {
				d := drive(t)
				d.begin("{}")
				d.open(siteOfOne(t, `<script>const stops = `+stops+`;</script>`+page))
				d.frame()
				tab := d.browser.Tab()

				d.ok("POST", "/{s}/actions", chord(command, c.key))
				d.frame()
				d.frame()

				assert.Equal(t, c.kept || stops == "false", c.happened(d))
				heard, err := d.sessionOf(tab).scripts.rt.Evaluate(`heard.join()`)
				require.NoError(t, err)
				assert.Equal(t, c.wantHeard, heard)
			})
		}
	}
}
