//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the page is driven as a reader does, by pointer and by key

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAReaderGivesAButtonsCommand presses the button with the pointer, then closes the dialog with
// Enter on the one within: each is told to the page, once.
func TestAReaderGivesAButtonsCommand(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(siteOfOne(t, `<button id="opens" commandfor="asks" command="show-modal">Delete</button>
		<dialog id="asks">Sure?<button id="closes" commandfor="asks" command="close" value="no">No</button></dialog>
		<script>
			const said = [];
			asks.addEventListener("command", (e) => said.push(e.command + " by " + e.source.id));
		</script>`))
	const state = `return [asks.open, asks.matches(":modal"), asks.returnValue, ...said].join()`

	d.ok("POST", "/{s}/element/"+d.find("#opens")+"/click", "{}")
	d.frame()
	assert.Equal(t, `"true,true,,show-modal by opens"`, d.run(state))

	d.run(`closes.focus()`)
	d.ok("POST", "/{s}/actions", keys("\uE007"))
	d.frame()
	assert.Equal(t, `"false,false,no,show-modal by opens,close by closes"`, d.run(state))
}
