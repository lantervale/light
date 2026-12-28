//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnAddressIsReadWithoutTheSpacesRoundIt(t *testing.T) {
	for field, want := range map[string]string{
		`<input id="f" name="f" type="url">`:            "a@b.test , c@d.test",
		`<input id="f" name="f" type="EMAIL">`:          "a@b.test , c@d.test",
		`<input id="f" name="f" type="email" multiple>`: "a@b.test,c@d.test",
		`<input id="f" name="f" type="text">`:           "  a@b.test , c@d.test ",
		`<textarea id="f" name="f"></textarea>`:         "  a@b.test , c@d.test ",
	} {
		t.Run(field, func(t *testing.T) {
			s := run(t, `<form id="form">`+field+`</form>`)

			s.eval(`document.getElementById("f").value = "  a@b.test , c@d.test "; 0`)

			assert.Equal(t, want, s.eval(`document.getElementById("f").value`))
			assert.Equal(t, want, s.eval(`new FormData(document.getElementById("form")).get("f")`))
		})
	}
}
