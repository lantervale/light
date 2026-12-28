//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWhatIsInertTakesNoFocusFromAScript(t *testing.T) {
	const page = `<input id="behind"><div inert><input id="still"></div>
		<dialog id="asks"><input id="name"><div inert><input id="off"></div>
			<x-card id="card"><button id="slotted">Yes</button></x-card></dialog>
		<dialog id="over"><button id="sure">Sure</button></dialog>
		<script>
			const at = (id) => document.getElementById(id);
			const inside = at("card").attachShadow({ mode: "open" });
			inside.innerHTML = "<slot></slot>";
			const active = () => document.activeElement.id || document.activeElement.tagName;
		</script>`
	for name, c := range map[string]struct{ open, focused, want string }{
		"behind a modal dialog":      {`at("asks").showModal()`, "behind", "name"},
		"behind a dialog":            {`at("asks").show()`, "behind", "behind"},
		"in the modal dialog":        {`at("asks").showModal()`, "name", "name"},
		"inert in the modal dialog":  {`at("asks").showModal()`, "off", "name"},
		"in a dialog behind another": {`at("asks").showModal(); at("over").showModal()`, "name", "sure"},
		"once the other has closed":  {`at("asks").showModal(); at("over").showModal(); at("over").close()`, "name", "name"},
		"once the dialog has closed": {`at("asks").showModal(); at("asks").close()`, "behind", "behind"},
		"slotted in a modal dialog":  {`at("asks").showModal()`, "slotted", "slotted"},
		"in an inert element":        {`at("behind").focus()`, "still", "behind"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, page)
			draw := s.window()
			frames := func() {
				for range 3 {
					s.rt.Frame()
					draw()
				}
			}
			frames()
			s.eval(c.open + `;0`)
			frames()

			assert.Equal(t, c.want, s.eval(`at("`+c.focused+`").focus(); active()`))

			frames()
			assert.Equal(t, c.want, s.eval(`active()`), "once drawn")
		})
	}
}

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
