//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

//nolint:lll // a script is one line of its table
func TestOnlyWhatIsShownTakesTheFocus(t *testing.T) {
	const page = `<input id="first"><div id="around"><button id="in">in</button><p id="text" tabindex="0">text</p></div>
		<script>
			const at = (id) => document.getElementById(id);
			const asked = (id) => {
				at("first").focus();
				at(id).focus();
				return document.activeElement.id;
			};
		</script>`
	for name, c := range map[string]struct{ script, want string }{
		"shown":                               {``, "text"},
		"hidden itself":                       {`at("text").style.display = "none"`, "first"},
		"in what is hidden":                   {`at("around").style.display = "none"`, "first"},
		"in what a hidden attribute hides":    {`at("around").hidden = true`, "first"},
		"invisible":                           {`at("text").style.visibility = "hidden"`, "first"},
		"in an invisible one, itself visible": {`at("around").style.visibility = "hidden"; at("text").style.visibility = "visible"`, "text"},
		"in contents that are skipped":        {`at("around").style.contentVisibility = "hidden"`, "first"},
		"skipped only while out of view":      {`at("around").style.contentVisibility = "auto"`, "text"},
		"in one skipped, in one itself shown": {`const inner = document.createElement("div"); inner.style.contentVisibility = "auto"; at("around").append(inner); inner.append(at("text")); at("around").style.contentVisibility = "hidden"`, "first"},
		"shown again in the same task":        {`at("around").hidden = true; asked("text"); at("around").hidden = false`, "text"},
		"empty":                               {`at("text").textContent = ""; at("text").style.height = "0"`, "text"},
		"of no size":                          {`at("text").style.cssText = "width: 0; height: 0"`, "text"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, page)
			s.window()()

			s.eval(c.script + `;0`)

			assert.Equal(t, c.want, s.eval(`asked("text")`))
		})
	}
}
