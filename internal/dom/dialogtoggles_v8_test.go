//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"fmt"
	"testing"
)

// toggledDialog is a page of a dialog d, a popover p and buttons for d, which keeps in seen what
// they are told of their toggles.
const toggledDialog = `<dialog id="d">d <button id="in">in</button></dialog><div id="p" popover>p</div>
	<button id="shows" commandfor="d" command="show-modal">show</button>
	<button id="closes" commandfor="d" command="close">close</button>
	<button id="asks" commandfor="d" command="request-close">ask</button>
	<script>
		const [d, p] = document.querySelectorAll("dialog, [popover]");
		const seen = [];
		const told = (event) => {
			const { type, target, oldState, newState, cancelable, source } = event;
			const stops = cancelable ? "!" : "";
			const by = source ? " by " + source.id : "";
			seen.push(type + " " + target.id + " " + oldState + ">" + newState + stops + by);
		};
		for (const element of [d, p]) {
			for (const type of ["beforetoggle", "toggle"]) element.addEventListener(type, told);
		}
		const within = (element, note) => element.addEventListener("beforetoggle", (e) => seen.push(note(e)), { once: true });
		const isOpen = () => [d.open && "open", d.matches(":modal") && "modal", d.matches(":popover-open") && "shown",
			p.matches(":popover-open") && "p"].filter(Boolean).join(" ");
		const rest = () => new Promise((done) => setTimeout(done, 30));
		let result = "";
		const ask = async (run) => {
			let threw = "";
			try { await run(); } catch (e) { threw = e.name + " "; }
			const state = threw + isOpen();
			await rest();
			result = state + " | " + seen.join(", ");
		};
	</script>`

// asksDialog runs a script on that page and is what is open then and what was told.
func asksDialog(t *testing.T, script string) string {
	t.Helper()
	s := run(t, toggledDialog)
	s.eval(fmt.Sprintf(`ask(async () => { %s }), ""`, script))
	s.frames("the answer", func() bool { return s.eval("result") != "" })
	s.quiet()

	return s.eval("result")
}

// TestADialogTellsOfItsTogglesAsInChrome asks what Chrome 158 was asked.
func TestADialogTellsOfItsTogglesAsInChrome(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{
			name:   "show() and close()",
			script: `d.show(); await rest(); d.close()`,
			want: ` | beforetoggle d closed>open!, toggle d closed>open, ` +
				`beforetoggle d open>closed, toggle d open>closed`,
		},
		{
			name:   "showModal() and close()",
			script: `d.showModal(); await rest(); d.close()`,
			want: ` | beforetoggle d closed>open!, toggle d closed>open, ` +
				`beforetoggle d open>closed, toggle d open>closed`,
		},
		{
			name:   "both at once",
			script: `d.show(); d.close()`,
			want:   ` | beforetoggle d closed>open!, beforetoggle d open>closed, toggle d closed>closed`,
		},
		{
			name:   "by its attribute",
			script: `d.open = true; await rest(); d.open = false`,
			want:   ` | `,
		},
		{
			name:   "show() twice",
			script: `d.show(); d.show()`,
			want:   `open | beforetoggle d closed>open!, toggle d closed>open`,
		},
		{
			name:   "show() prevented",
			script: `d.addEventListener("beforetoggle", (e) => e.preventDefault()); d.show()`,
			want:   ` | beforetoggle d closed>open!`,
		},
		{
			name:   "showModal() prevented",
			script: `d.addEventListener("beforetoggle", (e) => e.preventDefault()); d.showModal()`,
			want:   ` | beforetoggle d closed>open!`,
		},
		{
			name:   "opened before it opens",
			script: `within(d, () => { d.open = true; return "opened" }); d.showModal()`,
			want:   `open | beforetoggle d closed>open!, opened`,
		},
		{
			name:   "taken out before it opens",
			script: `within(d, () => { d.remove(); return "out" }); d.showModal()`,
			want:   ` | beforetoggle d closed>open!, out`,
		},
		{
			name: "closed again before it closes",
			script: `d.show(); await rest();
				within(d, () => { d.close("inner"); return "closes" }); d.close("outer"); seen.push(d.returnValue)`,
			want: ` | beforetoggle d closed>open!, toggle d closed>open, ` +
				`beforetoggle d open>closed, closes, outer, toggle d open>closed`,
		},
		{
			name:   "open still, and its value the old one, before it closes",
			script: `d.show(); within(d, () => d.open + " [" + d.returnValue + "]"); d.close("v"); seen.push(d.returnValue)`,
			want: ` | beforetoggle d closed>open!, beforetoggle d open>closed, true [], v, ` +
				`toggle d closed>closed`,
		},
		{
			name:   "a button that shows it",
			script: `shows.click()`,
			want:   `open modal | beforetoggle d closed>open! by shows, toggle d closed>open by shows`,
		},
		{
			name:   "a button that closes it",
			script: `d.open = true; closes.click()`,
			want:   ` | beforetoggle d open>closed by closes, toggle d open>closed by closes`,
		},
		{
			name:   "a button that asks it to close",
			script: `d.open = true; asks.click()`,
			want:   ` | beforetoggle d open>closed by asks, toggle d open>closed by asks`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := asksDialog(t, c.script); got != c.want {
				t.Errorf("got  %s\nwant %s", got, c.want)
			}
		})
	}
}

// TestADialogAndAPopoverAsInChrome asks what Chrome 158 was asked of a dialog that opens with a
// popover open, and of one that is a popover too.
func TestADialogAndAPopoverAsInChrome(t *testing.T) {
	const pShows, dShows = `beforetoggle p closed>open!, `, `beforetoggle d closed>open!, `
	const pCloses = pShows + dShows + `beforetoggle p open>closed, toggle d closed>open, toggle p closed>closed`
	const bothStay = pShows + dShows + `toggle p closed>open, toggle d closed>open`
	for _, c := range []struct{ name, script, want string }{
		{name: "show()", script: `p.showPopover(); d.show()`, want: `open | ` + pCloses},
		{name: "showModal()", script: `p.showPopover(); d.showModal()`, want: `open modal | ` + pCloses},
		{name: "a hint", script: `p.popover = "hint"; p.showPopover(); d.show()`, want: `open | ` + pCloses},
		{name: "a manual one", script: `p.popover = "manual"; p.showPopover(); d.show()`, want: `open p | ` + bothStay},
		{name: "in the popover", script: `p.append(d); p.showPopover(); d.show()`, want: `open p | ` + bothStay},
		{
			name:   "it is open as the popover closes, and has no focus yet",
			script: `p.showPopover(); within(p, () => isOpen() + " " + d.contains(document.activeElement)); d.showModal()`,
			want: `open modal | ` + pShows + dShows + `beforetoggle p open>closed, open modal p false, ` +
				`toggle d closed>open, toggle p closed>closed`,
		},
		{
			name:   "closed as the popover closes",
			script: `p.showPopover(); within(p, () => { d.close(); return "closed" }); d.showModal()`,
			want: ` | ` + pShows + dShows + `beforetoggle p open>closed, beforetoggle d open>closed, closed, ` +
				`toggle d closed>closed, toggle p closed>closed`,
		},
		{
			name:   "an open dialog shown as a popover",
			script: `d.popover = "auto"; d.show(); d.showPopover()`,
			want:   `open shown | ` + dShows + dShows + `toggle d closed>open, toggle d closed>open`,
		},
		{
			name:   "a modal dialog shown as a popover",
			script: `d.popover = "auto"; d.showModal(); d.showPopover()`,
			want:   `InvalidStateError open modal | ` + dShows + `toggle d closed>open`,
		},
		{
			name:   "a dialog shown as a popover, then by show()",
			script: `d.popover = "auto"; d.showPopover(); d.show()`,
			want: `open | ` + dShows + dShows + `beforetoggle d open>closed, toggle d closed>open, ` +
				`toggle d closed>closed`,
		},
		{
			name:   "an open dialog shown as a popover, then closed",
			script: `d.popover = "auto"; d.show(); d.showPopover(); d.close()`,
			want: `shown | ` + dShows + dShows + `beforetoggle d open>closed, toggle d closed>open, ` +
				`toggle d closed>closed`,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := asksDialog(t, c.script); got != c.want {
				t.Errorf("got  %s\nwant %s", got, c.want)
			}
		})
	}
}
