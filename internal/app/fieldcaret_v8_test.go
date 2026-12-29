//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the fields are typed in through the window

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestTheDriverTypesAfterWhatAFieldHolds sends keys to fields that tell a script no caret too.
func TestTheDriverTypesAfterWhatAFieldHolds(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(siteOfOne(t, `<input id="text" value="12"><input id="number" type="number" value="12">
		<input id="email" type="email" value="12"><textarea id="area">12</textarea>`))

	for _, id := range []string{"text", "number", "email", "area"} {
		d.ok("POST", "/{s}/element/"+d.find("#"+id)+"/value", `{"text":"3"}`)

		assert.Equal(t, `"123"`, d.run("return document.getElementById(arguments[0]).value", id), id)
	}
}

// TestAPageWritesAtTheCaretOfItsReader puts a mark where the reader stands, as an editor's
// toolbar does, and the reader types on after it.
func TestAPageWritesAtTheCaretOfItsReader(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(siteOfOne(t, `<textarea id="area"></textarea>`))
	d.ok("POST", "/{s}/element/"+d.find("#area")+"/value", `{"text":"ab"}`)

	d.run(`area.blur(); area.setSelectionRange(1, 1); area.setRangeText("**", 1, 1, "end"); area.focus()`)
	d.ok("POST", "/{s}/actions", keys("x"))

	assert.Equal(t, `"a**xb"`, d.run(`return area.value`))
}

// TestAFieldTellsThatItsSelectionMoved hears one selectionchange for the changes of a task, and a
// select for each with the frame, none where nothing changed.
func TestAFieldTellsThatItsSelectionMoved(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(siteOfOne(t, `<input id="field" value="abcdefghij"><script>
		const said = [];
		for (const type of ["select", "selectionchange"]) {
			document.addEventListener(type, (e) => {
				if (e.target === field) said.push([type, e.isTrusted, e.cancelable, field.selectionEnd].join(" "));
			});
		}
	</script>`))

	for _, c := range []struct{ script, want string }{
		{`field.setSelectionRange(1, 3)`, `"selectionchange true false 3,select true false 3"`},
		{`field.setSelectionRange(1, 3)`, `""`},
		{
			`field.setSelectionRange(0, 1); field.setSelectionRange(0, 2)`,
			`"selectionchange true false 2,select true false 2,select true false 2"`,
		},
		{`field.setRangeText("xy")`, `""`},
	} {
		d.run(`said.length = 0; ` + c.script)
		d.frame()
		d.frame()

		assert.Equal(t, c.want, d.run(`return [...said].sort((a, b) => b.length - a.length).join()`), c.script)
	}
}
