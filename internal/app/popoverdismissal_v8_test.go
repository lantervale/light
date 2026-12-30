//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the page is driven as a reader does, by pointer and by key

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAPageHearsThatEscClosedAPopover has each element told, and what stays open, as in Chrome 158.
func TestAPageHearsThatEscClosedAPopover(t *testing.T) {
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

	for _, c := range []struct{ name, opens, want string }{
		{"a menu", `menu.showPopover()`, "beforetoggle menu,toggle menu, still "},
		{
			"a menu in a menu, the newest alone", `menu.showPopover(); inner.showPopover()`,
			"beforetoggle inner,toggle inner, still menu",
		},
		{"one that stays", `stays.showPopover()`, ", still stays"},
		{
			"one in a modal dialog, which stays", `dialog.showModal(); within.showPopover()`,
			"beforetoggle within,toggle within, still dialog",
		},
		{
			"Esc that the page keeps", `menu.showPopover(); addEventListener("keydown", (e) => e.preventDefault())`,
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

			d.ok("POST", "/{s}/actions", keys("\uE00C"))
			d.frame()
			d.frame()

			assert.Equal(t, fmt.Sprintf("%q", c.want), d.run(`return said.join() + ", still " + open()`))
		})
	}
}

// TestAPageHearsThatAPressDismissedAPopover has the pointer go down in one place and come up in the
// same or in another, as in Chrome 158.
func TestAPageHearsThatAPressDismissedAPopover(t *testing.T) {
	const page = `<style>
		body { margin: 0 }
		[popover], button, #out { position: absolute; inset: auto; left: 0; width: 100px; height: 30px; margin: 0;
			padding: 0; border: 0 }
		#out { top: 300px } #shows { top: 0 } #commands { top: 0; left: 200px } #own { top: 0; left: 400px }
		#mine { top: 0; left: 600px } #given { top: 0; left: 800px }
		#menu { top: 50px; height: 60px } #inner { top: 130px } #stays { top: 200px }
		</style>
		<p id="out">outside</p><button id="shows" popovertarget="menu" popovertargetaction="show">show</button>
		<button id="commands" commandfor="menu" command="show-popover">show</button><button id="own">own</button>
		<button id="mine" commandfor="menu" command="--mine">mine</button><button id="given">given</button>
		<div id="menu" popover>menu<div id="inner" popover>inner</div></div><div id="stays" popover="manual">stays</div>
		<script>
			const said = [];
			for (const type of ["pointerup", "beforetoggle", "click", "toggle"]) {
				addEventListener(type, (e) => said.push(e.newState ? type + " " + e.target.id : type), true);
			}
			const seen = (e) => e.getBoundingClientRect().height > 0;
			const open = () => [menu, inner, stays].filter((e) => e.matches(":popover-open") && seen(e))
				.map((e) => e.id).join(" ");
			own.addEventListener("click", () => menu.showPopover());
			given.popoverTargetElement = menu;
			given.popoverTargetAction = "show";
		</script>`
	outside, inMenu, inInner := [2]int{50, 315}, [2]int{50, 60}, [2]int{50, 145}
	const menu, both = `menu.showPopover()`, `menu.showPopover(); inner.showPopover()`

	for _, c := range []struct {
		name, opens string
		down, up    [2]int
		want        string
	}{
		{"outside", menu, outside, outside, "pointerup,beforetoggle menu,click,toggle menu, still "},
		{
			"outside of two", both, outside, outside,
			"pointerup,beforetoggle inner,beforetoggle menu,click,toggle inner,toggle menu, still ",
		},
		{"in the outer", both, inMenu, inMenu, "pointerup,beforetoggle inner,click,toggle inner, still menu"},
		{"in the inner", both, inInner, inInner, "pointerup,click, still menu inner"},
		{"one that stays", `stays.showPopover()`, outside, outside, "pointerup,click, still stays"},
		{"from it to outside", menu, inMenu, outside, "pointerup,click, still menu"},
		{"from outside into it", menu, outside, inMenu, "pointerup,click, still menu"},
		{"on its button", menu, [2]int{50, 10}, [2]int{50, 10}, "pointerup,click, still menu"},
		{"on a button with its command", menu, [2]int{250, 10}, [2]int{250, 10}, "pointerup,click, still menu"},
		{"on a button with a command of the page's", menu, [2]int{650, 10}, [2]int{650, 10}, "pointerup,click, still menu"},
		{"on a button that a script gave it", menu, [2]int{850, 10}, [2]int{850, 10}, "pointerup,click, still menu"},
		{
			"on a button whose script shows it again", menu, [2]int{450, 10}, [2]int{450, 10},
			"pointerup,beforetoggle menu,click,beforetoggle menu,toggle menu, still menu",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := drive(t)
			d.begin("{}")
			d.open(siteOfOne(t, page))
			d.run(c.opens)
			d.frame()
			d.frame()
			d.run(`said.length = 0`)

			d.ok("POST", "/{s}/actions", fmt.Sprintf(`{"actions": [{"type": "pointer", "id": "mouse", "actions": [
				{"type": "pointerMove", "x": %d, "y": %d}, {"type": "pointerDown", "button": 0},
				{"type": "pointerMove", "x": %d, "y": %d}, {"type": "pointerUp", "button": 0}
			]}]}`, c.down[0], c.down[1], c.up[0], c.up[1]))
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

// TestEscInAFieldClosesItsPopover has the page told, as from anywhere else.
func TestEscInAFieldClosesItsPopover(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(siteOfOne(t, `<p id="out">outside</p><div id="menu" popover><input id="search"></div><script>
		const said = [];
		menu.addEventListener("beforetoggle", (e) => said.push(e.newState));
	</script>`))
	d.ok("POST", "/{s}/element/"+d.find("#out")+"/click", "{}")
	d.run(`menu.showPopover(); search.focus()`)
	d.frame()

	d.ok("POST", "/{s}/actions", keys("a", "\uE00C"))
	d.frame()

	const state = `return said + " " + search.value + " " + menu.matches(":popover-open")`
	assert.Equal(t, `"open,closed a false"`, d.run(state))
}
