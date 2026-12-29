//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestWhatIsTypedFollowsAFieldToAnotherType types in an input of one type and gives it another, by
// each way a script writes an attribute. The answers are Chrome 159's.
func TestWhatIsTypedFollowsAFieldToAnotherType(t *testing.T) {
	const says = `(field.value + "|" + field.getAttribute("value"))`
	for name, c := range map[string]struct{ from, change, want string }{
		"a text to a checkbox":        {"text", `field.type = "checkbox"`, "typed|typed"},
		"a text to a button":          {"text", `field.setAttribute("type", "button")`, "typed|typed"},
		"a text to a hidden one":      {"text", `field.setAttributeNS(null, "type", "hidden")`, "typed|typed"},
		"a password to a submit":      {"password", `field.attributes.type.value = "submit"`, "typed|typed"},
		"a text to a password":        {"text", `field.type = "password"`, "typed|written"},
		"a password shown":            {"password", `field.removeAttribute("type")`, "typed|written"},
		"a hidden one to a text":      {"hidden", `field.type = "text"`, "typed|typed"},
		"a text there and back":       {"text", `field.type = "checkbox"; field.type = "text"`, "typed|typed"},
		"a text emptied, to a button": {"text", `field.value = ""; field.type = "button"`, "written|written"},
		"a text to a file":            {"text", `field.type = "file"`, "|written"},
		"a text to the same":          {"text", `field.type = "text"`, "typed|written"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<input id="field" type="`+c.from+`" value="written">
				<script>const field = document.getElementById("field"); field.value = "typed";</script>`)

			got := s.eval(`(() => { ` + c.change + `; return ` + says + `; })()`)

			assert.Equal(t, c.want, got)
		})
	}
}
