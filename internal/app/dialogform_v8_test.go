//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the page is driven as a reader does, by pointer and by key

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAReaderClosesADialogByItsForm presses the button of a modal dialog's form through light's
// window, as Chrome 158 was pressed.
func TestAReaderClosesADialogByItsForm(t *testing.T) {
	const closed = `"false false yes submit,beforetoggle,close"`
	for name, c := range map[string]struct{ form, button, want string }{
		"method":     {form: `method="dialog"`, want: closed},
		"formmethod": {form: `action="/away"`, button: `formmethod="dialog"`, want: closed},
		"method, prevented": {
			form: `method="dialog" onsubmit="event.preventDefault()"`,
			want: `"true true  submit"`,
		},
		"formmethod, prevented": {
			form:   `action="/away" onsubmit="event.preventDefault()"`,
			button: `formmethod="dialog"`,
			want:   `"true true  submit"`,
		},
		"formmethod of a plain button": {button: `type="button" formmethod="dialog"`, want: `"true true  "`},
	} {
		for _, byKey := range []bool{false, true} {
			way := ", by the pointer"
			if byKey {
				way = ", by Enter"
			}
			t.Run(name+way, func(t *testing.T) {
				d := drive(t)
				d.begin("{}")
				d.open(siteOfOne(t, `<dialog id="d"><form `+c.form+`><button id="b" value="yes" `+c.button+`>OK</button></form>
					</dialog><script>
						d.showModal();
						const said = [];
						for (const type of ["submit", "beforetoggle", "close"]) d.addEventListener(type, () => said.push(type));
					</script>`))

				if byKey {
					d.ok("POST", "/{s}/actions", keys("\uE007"))
				} else {
					d.ok("POST", "/{s}/element/"+d.find("#b")+"/click", "{}")
				}
				d.frame()
				d.frame()

				got := d.run(`return [d.open, d.matches(":modal"), d.returnValue, said.join()].join(" ")`)
				assert.Equal(t, c.want, got)
			})
		}
	}
}
