//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the page is driven as a reader does, by pointer and by key

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAReaderOpensAndClosesAPopoverByItsButton presses the button with the pointer, then with
// Enter, through light's window: each is told to the page, once.
func TestAReaderOpensAndClosesAPopoverByItsButton(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(siteOfOne(t, `<!DOCTYPE html><title>Popover</title><button id="b" popovertarget="p">Menu</button>
		<div id="p" popover>The menu</div>
		<script>
			const said = [];
			p.addEventListener("beforetoggle", (e) => said.push(e.newState + " by " + e.source.id));
		</script>`))
	const state = `return p.matches(":popover-open") + " " + said.join()`

	d.ok("POST", "/{s}/element/"+d.find("#b")+"/click", "{}")
	d.frame()
	assert.Equal(t, `"true open by b"`, d.run(state))

	d.ok("POST", "/{s}/actions", keys("\uE007"))
	d.frame()
	assert.Equal(t, `"false open by b,closed by b"`, d.run(state))
}
