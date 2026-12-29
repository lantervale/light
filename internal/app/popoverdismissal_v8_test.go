//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the page is driven as a reader does, by pointer and by key

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAPageHearsThatItsReaderDismissedAPopover presses outside of what is open, or Esc. What each
// element is told, and what stays open, is as in Chrome 158.
func TestAPageHearsThatItsReaderDismissedAPopover(t *testing.T) {
	const page = `<style>
		body { margin: 0 }
		[popover], dialog, #out { position: absolute; inset: auto; left: 0; width: 100px; height: 30px; margin: 0;
			padding: 0; border: 0 }
		#out { top: 300px } #menu { top: 50px } #inner { top: 130px } #hint { top: 200px } #dialog { left: 200px }
		</style>
		<p id="out">outside</p>
		<div id="menu" popover>menu<div id="inner" popover>inner</div></div>
		<div id="hint" popover="hint">hint</div><div id="stays" popover="manual">stays</div>
		<dialog id="dialog">dialog<div id="within" popover>within</div></dialog>
		<script>
			const said = [];
			for (const type of ["beforetoggle", "toggle", "cancel"]) {
				addEventListener(type, (e) => said.push(type + " " + e.target.id), true);
			}
			const open = () => [menu, inner, hint, stays, within].filter((e) => e.matches(":popover-open"))
				.concat(dialog.open ? [dialog] : []).map((e) => e.id).join(" ");
		</script>`
	const press, esc = "press", "esc"

	for _, c := range []struct{ name, opens, by, want string }{
		{"a menu", `menu.showPopover()`, press, "beforetoggle menu,toggle menu, still "},
		{"a menu by Esc", `menu.showPopover()`, esc, "beforetoggle menu,toggle menu, still "},
		{
			"a menu in a menu", `menu.showPopover(); inner.showPopover()`, press,
			"beforetoggle inner,beforetoggle menu,toggle inner,toggle menu, still ",
		},
		{
			"a menu in a menu by Esc, the newest alone", `menu.showPopover(); inner.showPopover()`, esc,
			"beforetoggle inner,toggle inner, still menu",
		},
		{"a hint", `hint.showPopover()`, press, "beforetoggle hint,toggle hint, still "},
		{"one that stays", `stays.showPopover()`, press, ", still stays"},
		{"one that stays by Esc", `stays.showPopover()`, esc, ", still stays"},
		{
			"one in a modal dialog by Esc, which stays", `dialog.showModal(); within.showPopover()`, esc,
			"beforetoggle within,toggle within, still dialog",
		},
		{
			"Esc that the page keeps", `menu.showPopover(); addEventListener("keydown", (e) => e.preventDefault())`, esc,
			", still menu",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := drive(t)
			d.begin("{}")
			d.open(siteOfOne(t, page))
			d.ok("POST", "/{s}/element/"+d.find("#out")+"/click", "{}")
			d.run(c.opens)
			d.frame()
			d.frame()
			d.run(`said.length = 0`)

			if c.by == esc {
				d.ok("POST", "/{s}/actions", keys("\uE00C"))
			} else {
				d.ok("POST", "/{s}/element/"+d.find("#out")+"/click", "{}")
			}
			d.frame()
			d.frame()

			assert.Equal(t, fmt.Sprintf("%q", c.want), d.run(`return said.join() + ", still " + open()`))
		})
	}
}

// TestEscClosesTheDialogInAPopoverAlone has the dialog open last.
func TestEscClosesTheDialogInAPopoverAlone(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(siteOfOne(t, `<p id="out">outside</p><div id="menu" popover>menu<dialog id="dialog">dialog</dialog></div>`))
	d.ok("POST", "/{s}/element/"+d.find("#out")+"/click", "{}")
	d.run(`menu.showPopover(); dialog.showModal()`)
	d.frame()

	d.ok("POST", "/{s}/actions", keys("\uE00C"))
	d.frame()

	assert.Equal(t, `"false true"`, d.run(`return dialog.open + " " + menu.matches(":popover-open")`))
}
