//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
)

// popoverButtons is a page of popovers and of buttons for them, which keeps what it was told.
const popoverButtons = `
	<button id="b" popovertarget="p">b</button>
	<button id="show" popovertarget="p" popovertargetaction="show">s</button>
	<button id="hide" popovertarget="p" popovertargetaction="hide">h</button>
	<button id="off" popovertarget="p" disabled>o</button>
	<form id="f">
		<button id="sends" popovertarget="p">x</button>
		<button id="plain" type="button" popovertarget="p">y</button>
		<button id="resets" type="reset" popovertarget="p">z</button>
	</form>
	<input id="input" type="button" popovertarget="p">
	<input id="text" popovertarget="p">
	<button id="none" popovertarget="nobody">n</button>
	<button id="same" popovertarget="d">d</button>
	<button id="kid" popovertarget="p"><i id="i">i</i></button>
	<div id="p" popover>in <button id="inner" popovertarget="p">close</button></div>
	<div id="q" popover>q</div><button id="toq" popovertarget="q">q</button>
	<div id="m" popover="manual">m</div><button id="tom" popovertarget="m">m</button>
	<div id="d">d</div>
	<button id="own" popover popovertarget="own">its own</button>
	<button id="holds" popovertarget="held">h<div id="held" popover>held <i id="deep">i</i></div></button>
	<script>
		const said = [];
		const isOpen = () => [...document.querySelectorAll(":popover-open")].map((e) => e.id);
		for (const popover of document.querySelectorAll("[popover]")) {
			for (const type of ["beforetoggle", "toggle"]) {
				popover.addEventListener(type, (e) => said.push(type + " " + popover.id + " " + e.newState));
			}
		}
		document.addEventListener("reset", () => said.push("reset"));
		document.addEventListener("submit", (e) => {
			e.preventDefault();
			said.push("submit");
		});
	</script>`

// TestAButtonShowsItsPopoverAsInChrome asks what Chrome 158 was asked: what the page is told, then
// the popovers that are open.
func TestAButtonShowsItsPopoverAsInChrome(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{
			name:   "a script's click",
			script: `b.click()`,
			want:   `beforetoggle p open,toggle p open | p`,
		},
		{
			name:   "twice",
			script: `b.click(); b.click()`,
			want:   `beforetoggle p open,beforetoggle p closed,toggle p closed | `,
		},
		{
			name:   "show, twice",
			script: `show.click(); show.click()`,
			want:   `beforetoggle p open,toggle p open | p`,
		},
		{
			name:   "hide, when closed",
			script: `hide.click()`,
			want:   ` | `,
		},
		{
			name:   "hide, when open",
			script: `p.showPopover(); hide.click()`,
			want:   `beforetoggle p open,beforetoggle p closed,toggle p closed | `,
		},
		{
			name:   "disabled",
			script: `off.click()`,
			want:   ` | `,
		},
		{
			name:   "a button that sends",
			script: `sends.click()`,
			want:   `submit | `,
		},
		{
			name:   "a plain one in a form",
			script: `plain.click()`,
			want:   `beforetoggle p open,toggle p open | p`,
		},
		{
			name:   "one that resets a form",
			script: `resets.click()`,
			want:   `reset | `,
		},
		{
			name:   "an input",
			script: `input.click()`,
			want:   `beforetoggle p open,toggle p open | p`,
		},
		{
			name:   "a text field",
			script: `text.click()`,
			want:   ` | `,
		},
		{
			name:   "no such popover",
			script: `none.click()`,
			want:   ` | `,
		},
		{
			name:   "no popover",
			script: `same.click()`,
			want:   ` | `,
		},
		{
			name:   "on what is in it",
			script: `i.click()`,
			want:   `beforetoggle p open,toggle p open | p`,
		},
		{
			name:   "prevented",
			script: `b.addEventListener('click', (e) => e.preventDefault()); b.click()`,
			want:   ` | `,
		},
		{
			name:   "the opening prevented",
			script: `p.addEventListener('beforetoggle', (e) => e.preventDefault()); b.click()`,
			want:   `beforetoggle p open | `,
		},
		{
			name:   "its own popover",
			script: `own.click()`,
			want:   `beforetoggle own open,toggle own open | own`,
		},
		{
			name:   "in the popover that it holds",
			script: `held.showPopover(); deep.click()`,
			want:   `beforetoggle held open,toggle held open | held`,
		},
		{
			name:   "from inside",
			script: `p.showPopover(); inner.click()`,
			want:   `beforetoggle p open,beforetoggle p closed,toggle p closed | `,
		},
		{
			name:   "a second closes the first",
			script: `b.click(); toq.click()`,
			want:   `beforetoggle p open,beforetoggle q open,beforetoggle p closed,toggle p closed,toggle q open | q`,
		},
		{
			name:   "a manual one closes none",
			script: `b.click(); tom.click()`,
			want:   `beforetoggle p open,beforetoggle m open,toggle p open,toggle m open | p,m`,
		},
		{
			name:   "an event sent",
			script: `b.dispatchEvent(new MouseEvent('click'))`,
			want:   `beforetoggle p open,toggle p open | p`,
		},
		{
			name: "the element set",
			script: `b.popoverTargetElement = q;
				said.push(b.getAttribute('popovertarget'), b.popoverTargetElement === q);
				b.click()`,
			want: `,true,beforetoggle q open,toggle q open | q`,
		},
		{
			name: "the element set, then the attribute",
			script: `b.popoverTargetElement = q;
				b.setAttribute('popovertarget', 'm');
				said.push(b.popoverTargetElement.id);
				b.click()`,
			want: `m,beforetoggle m open,toggle m open | m`,
		},
		{
			name: "the element unset",
			script: `b.popoverTargetElement = null;
				said.push(b.hasAttribute('popovertarget'), b.popoverTargetElement);
				b.click()`,
			want: `false, | `,
		},
		{
			name: "an element out of the page",
			script: `const o = document.createElement('div');
				o.popover = 'auto';
				b.popoverTargetElement = o;
				said.push(b.popoverTargetElement);
				document.body.append(o);
				said.push(b.popoverTargetElement === o)`,
			want: `,true | `,
		},
		{
			name:   "no element",
			script: `try { b.popoverTargetElement = 'p' } catch (e) { said.push(e.name) }`,
			want:   `TypeError | `,
		},
		{
			name: "the target read",
			script: `for (const of of [b, text, none, same, input]) {
				const target = of.popoverTargetElement;
				said.push(target && target.id);
			}`,
			want: `p,p,,d,p | `,
		},
		{
			name: "the action",
			script: `said.push(b.popoverTargetAction, show.popoverTargetAction);
				for (const v of ['HIDE', 'garbage', null, undefined, '']) { b.popoverTargetAction = v;
				said.push(b.getAttribute('popovertargetaction'), b.popoverTargetAction) }`,
			want: `toggle,show,HIDE,hide,garbage,toggle,null,toggle,undefined,toggle,,toggle | `,
		},
		{
			name: "who has them",
			script: `said.push('popoverTargetElement' in HTMLButtonElement.prototype);
				said.push('popoverTargetAction' in HTMLInputElement.prototype);
				said.push('popoverTargetElement' in HTMLDivElement.prototype)`,
			want: `true,true,false | `,
		},
		{
			name: "the source told",
			script: `p.addEventListener('beforetoggle', (e) => said.push('by ' + (e.source ? e.source.id : e.source)));
				p.addEventListener('toggle', (e) => said.push('after ' + (e.source ? e.source.id : e.source)));
				b.click();
				b.click()`,
			want: `beforetoggle p open,by b,beforetoggle p closed,by b,toggle p closed,after b | `,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, popoverButtons)
			s.eval("(() => { " + c.script + "; })()")
			for range 6 {
				s.rt.Frame()
			}

			assert.Equal(t, c.want, s.eval(`said.join() + " | " + isOpen()`))
		})
	}
}

// TestAButtonOutOfThePageNamesWhatIsBesideIt asks each button on a page without a shadow tree and
// on one with, by which light looks ids up otherwise. The answers are Chrome 159's.
func TestAButtonOutOfThePageNamesWhatIsBesideIt(t *testing.T) {
	const makes = `const button = document.createElement("button");
		button.setAttribute("popovertarget", "p");
		const named = () => String(button.popoverTargetElement && button.popoverTargetElement.className);
		const div = document.createElement("div");`
	for name, c := range map[string]struct{ script, want string }{
		"in nothing":       {`return named()`, "null"},
		"in a div that is": {`div.append(button); return named()`, "null"},
		"beside a popover of the id": {
			script: `div.innerHTML = '<i id="p" class="own" popover></i>';
				div.append(button);
				return named()`,
			want: "own",
		},
		"in the popover of the id, in nothing": {`div.id = "p"; div.className = "root"; div.append(button); return named()`, "null"},
		"in a fragment":                        {`document.createDocumentFragment().append(button); return named()`, "null"},
		"in the page":                          {`document.body.append(button); return named()`, "page"},
		"clicked, in nothing":                  {`button.click(); return String(p.matches(":popover-open"))`, "false"},
	} {
		for _, shadow := range []string{"", `document.body.append(document.createElement("section"));
			document.body.lastChild.attachShadow({ mode: "open" });`} {
			t.Run(name, func(t *testing.T) {
				s := run(t, `<div id="p" class="page" popover>p</div><script></script>`)

				assert.Equal(t, c.want, s.eval("(() => { "+shadow+makes+c.script+" })()"))
			})
		}
	}
}

// TestAReadersClickOnAPopoversButtonIsToldToThePage clicks as light does for a reader: the page
// hears of it, may prevent it, and ui does nothing beside.
func TestAReadersClickOnAPopoversButtonIsToldToThePage(t *testing.T) {
	const opens = "beforetoggle p open"
	for name, c := range map[string]struct {
		id, script string
		left       bool
		want       string
	}{
		"opens":            {id: "b", left: true, want: opens + ",toggle p open | p"},
		"on what is in it": {id: "i", left: true, want: opens + ",toggle p open | p"},
		"prevented": {
			id:     "b",
			script: "p.addEventListener('beforetoggle', (e) => e.preventDefault())",
			left:   true,
			want:   opens + " | ",
		},
		"disabled":             {id: "off", want: " | "},
		"sends its form":       {id: "sends", want: "submit | "},
		"no popover of the id": {id: "none", want: " | "},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, popoverButtons)
			s.eval("(() => { " + c.script + " })()")

			left := s.rt.Click(s.byID(c.id), 1, 1, dom.Keys{})
			for range 6 {
				s.rt.Frame()
			}

			assert.Equal(t, c.left, left, "ui leaves the click")
			assert.Equal(t, c.want, s.eval(`said.join() + " | " + isOpen()`))
		})
	}
}
