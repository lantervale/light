//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"fmt"
	"testing"
)

// dialogForm is a page of an open dialog d, whose return value is old, and keeps in seen what it is
// told.
const dialogForm = `<dialog id="d">%s</dialog>
	<script>
		const seen = [];
		const button = document.querySelector("button, input[type=submit], input[type=image]");
		const form = document.querySelector("form");
		d.show();
		d.returnValue = "old";
		for (const type of ["submit", "formdata", "beforetoggle", "invalid"]) {
			d.addEventListener(type, () => seen.push(type), true);
		}
		const state = () => [d.open ? "open" : "closed", "[" + d.returnValue + "]", ...seen].join(" ");
	</script>`

// TestAFormClosesItsDialogAsInChrome asks what Chrome 158 was asked.
func TestAFormClosesItsDialogAsInChrome(t *testing.T) {
	const yes = `<form method="dialog"><button value="yes">x</button></form>`
	const formMethod = `<form action="/away"><button value="yes" formmethod="dialog">x</button></form>`
	for _, c := range []struct{ name, body, script, want string }{
		{"a button", yes, `button.click()`, `closed [yes] submit beforetoggle`},
		{
			"a button without a value", `<form method="dialog"><button>x</button></form>`,
			`button.click()`, `closed [old] submit beforetoggle`,
		},
		{
			"a button of an empty value", `<form method="dialog"><button value="">x</button></form>`,
			`button.click()`, `closed [] submit beforetoggle`,
		},
		{
			"an input", `<form method="dialog"><input type="submit" value="go"></form>`,
			`button.click()`, `closed [go] submit beforetoggle`,
		},
		{
			"an image", `<form method="dialog"><input type="image" value="v"></form>`,
			`button.click()`, `closed [0,0] submit beforetoggle`,
		},
		{"submit()", yes, `form.submit()`, `closed [] beforetoggle`},
		{"requestSubmit()", yes, `form.requestSubmit()`, `closed [] submit beforetoggle`},
		{"requestSubmit() of a button", yes, `form.requestSubmit(button)`, `closed [yes] submit beforetoggle`},
		{"prevented", yes, `form.onsubmit = () => false; button.click()`, `open [old] submit`},
		{"formmethod", formMethod, `button.click()`, `closed [yes] submit beforetoggle`},
		{"formmethod, prevented", formMethod, `form.onsubmit = () => false; button.click()`, `open [old] submit`},
		{
			"formmethod of no form", `<button value="yes" formmethod="dialog">x</button>`,
			`button.click()`, `open [old]`,
		},
		{
			"formmethod get", `<form method="dialog"><button value="yes" formmethod="get">x</button></form>`,
			`button.click()`, `open [old] submit formdata`,
		},
		{
			"in capitals", `<form method="DIALOG"><button value="yes">x</button></form>`,
			`button.click()`, `closed [yes] submit beforetoggle`,
		},
		{
			"a field called method", `<form method="dialog"><input name="method"><button value="yes">x</button></form>`,
			`button.click()`, `closed [yes] submit beforetoggle`,
		},
		{
			"an invalid field", `<form method="dialog"><input required><button value="yes">x</button></form>`,
			`button.click()`, `open [old] invalid`,
		},
		{"a closed dialog", yes, `d.open = false; button.click()`, `closed [old] submit`},
		{"closed by its listener", yes, `form.onsubmit = () => d.close("mine"); button.click()`,
			`closed [mine] submit beforetoggle`},
		{"its value changed by its listener", yes, `form.onsubmit = () => { button.value = "later" }; button.click()`,
			`closed [later] submit beforetoggle`},
		{
			"the inner of two dialogs", `<dialog id="e" open>` + yes + `</dialog>`,
			`button.click(); seen.push(e.open, e.returnValue)`, `open [old] submit beforetoggle false yes`,
		},
		{
			"the inner of two, closed", `<dialog id="e">` + yes + `</dialog>`,
			`button.click()`, `open [old] submit`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, fmt.Sprintf(dialogForm, c.body))
			if got := s.eval(c.script + `; state()`); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
			s.quiet()
		})
	}
}
