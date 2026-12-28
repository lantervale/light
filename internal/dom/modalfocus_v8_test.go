//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

//nolint:lll // a script is one line of its table
func TestAFocusIsReadBackBeforeTheElementWasDrawn(t *testing.T) {
	const page = `<input id="first"><div id="box" hidden><button id="in">in</button><p id="plain">text</p></div>
		<dialog id="asks"><input id="name"><button id="ok">OK</button></dialog>
		<script>
			const at = (id) => document.getElementById(id);
			const active = () => document.activeElement.id || document.activeElement.tagName;
		</script>`
	for name, c := range map[string]struct{ script, want, drawn string }{
		"a modal dialog":          {`at("asks").showModal()`, "name", "name"},
		"a dialog":                {`at("asks").show()`, "name", "name"},
		"what was just shown":     {`at("box").hidden = false; at("in").focus()`, "in", "in"},
		"what was just made":      {`const made = document.createElement("input"); made.id = "made"; document.body.append(made); made.focus()`, "made", "made"},
		"one that takes no focus": {`at("box").hidden = false; at("plain").focus()`, "first", "first"},
		"then another":            {`at("asks").showModal(); at("ok").focus()`, "ok", "ok"},
		"then none":               {`at("asks").show(); at("name").blur()`, "BODY", "BODY"},
		"then one drawn before":   {`at("asks").show(); at("first").focus()`, "first", "first"},
		"then taken out":          {`at("asks").show(); at("asks").remove()`, "BODY", "BODY"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, page)
			draw := s.window()
			draw()
			s.eval(`at("first").focus();0`)
			draw()

			assert.Equal(t, c.want, s.eval(c.script+`; active()`))

			for range 3 {
				s.rt.Frame()
				draw()
			}
			assert.Equal(t, c.drawn, s.eval(`active()`), "once drawn")
		})
	}
}
