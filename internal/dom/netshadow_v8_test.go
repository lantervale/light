//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/platform"
)

// cardPage has a host, whose shadow tree attach makes.
const cardPage = `<!DOCTYPE html><body>` + netTools + `<my-card id="host">text<b id="title" slot="title">T</b>` +
	`<i id="body">B</i></my-card><script>
	const attach = (markup = '<p id="in"><slot id="first" name="title"></slot><slot id="rest"></slot></p>') => {
		const root = $("host").attachShadow({ mode: "open" });
		root.innerHTML = markup;
		return root;
	};
	const given = (root) => Array.from(root.querySelectorAll("slot"), (slot) =>
		slot.id + ":" + names(slot.assignedNodes())).join("|");
	const nest = () => {
		const outer = attach('<section id="inner"><slot id="passing"></slot></section>');
		const inner = outer.getElementById("inner").attachShadow({ mode: "open" });
		inner.innerHTML = '<button id="deep"></button><slot id="last"></slot>';
		return [outer, inner];
	};
</script>`

func TestSlotsFollowTheTreeAsItChanges(t *testing.T) {
	holdNet(t, cardPage, []netCase{
		{
			name:   "as made",
			script: `return given(attach())`,
			want:   "first:title|rest:text body",
		},
		{
			name:   "a child asks for no name any more",
			script: `const root = attach(); $("title").removeAttribute("slot"); return given(root)`,
			want:   "first:|rest:text title body",
		},
		{
			name:   "a child moved before the others",
			script: `const root = attach(); $("host").prepend($("body")); return given(root)`,
			want:   "first:title|rest:body text",
		},
		{
			name: "a child taken out",
			script: `const root = attach(), body = $("body"); body.remove();
				return given(root) + "|" + nameOf(body.assignedSlot)`,
			want: "first:title|rest:text|none",
		},
		{
			name:   "all children written again",
			script: `const root = attach(); $("host").innerHTML = '<u id="new" slot="title"></u>'; return given(root)`,
			want:   "first:new|rest:",
		},
		{
			name:   "a comment asks for none",
			script: `const root = attach(); $("host").append(document.createComment("c")); return given(root)`,
			want:   "first:title|rest:text body",
		},
		{
			name: "a slot takes another name",
			script: `const root = attach(); root.getElementById("first").name = "other";
				return given(root) + "|" + nameOf($("title").assignedSlot)`,
			want: "first:|rest:text body|none",
		},
		{
			name: "a slot taken out",
			script: `const root = attach(); root.getElementById("first").remove();
				return given(root) + "|" + nameOf($("title").assignedSlot)`,
			want: "rest:text body|none",
		},
		{
			name: "another slot of the name comes first",
			script: `const root = attach(), slot = document.createElement("slot"); slot.id = "new"; slot.name = "title";
				root.prepend(slot); return given(root) + "|" + nameOf($("title").assignedSlot)`,
			want: "new:title|first:|rest:text body|new",
		},
		{
			name:   "a slot in a template is none",
			script: `return given(attach('<template><slot id="away"></slot></template><slot id="here"></slot>'))`,
			want:   "here:text body",
		},
		{
			name: "a slot given to a host within",
			script: `const [, inner] = nest(), last = inner.getElementById("last");
				return [names(last.assignedNodes()), names(last.assignedNodes({ flatten: true })),
					nameOf($("body").assignedSlot)].join("|")`,
			want: "passing|text body|passing",
		},
	})
}

func TestASlotTellsItsChangeOnce(t *testing.T) {
	s := run(t, cardPage)
	s.eval(`(() => { window.root = attach(); })()`)
	s.eval(`(() => { window.heard = [];
		root.addEventListener("slotchange", (event) => heard.push(nameOf(event.target)));
		$("host").append(document.createElement("u")); $("host").append(document.createElement("s")); })()`)

	if got := s.eval(`heard.join()`); got != "rest" {
		t.Errorf("two children come: %q is told", got)
	}

	s.eval(`(() => { heard.length = 0; $("title").slot = ""; })()`)
	if got := s.eval(`heard.sort().join()`); got != "first,rest" {
		t.Errorf("a child goes from one slot to the other: %q are told", got)
	}
	s.quiet()
}

func TestAShadowTreeIsATreeOfItsOwn(t *testing.T) {
	holdNet(t, cardPage, []netCase{
		{
			name: "the page's script finds nothing of it",
			script: `const root = attach(); return [document.querySelector("#in"), $("in"),
				document.querySelectorAll("slot").length, document.getElementsByTagName("slot").length,
				$("host").textContent, $("host").contains(root.firstChild), $("host").childNodes.length].join("|")`,
			want: "||0|0|textTB|false|3",
		},
		{
			name: "what its root is",
			script: `const root = attach(); return [root.parentNode, root.nodeType, root.nodeName, root.host.id,
				root.firstChild.parentNode === root, root.firstChild.getRootNode() === root,
				root.firstChild.getRootNode({ composed: true }) === document].join("|")`,
			want: "|11|#document-fragment|host|true|true|true",
		},
		{
			name: "its selectors stop at its root",
			script: `const root = attach(); return [root.querySelector("my-card p"), root.querySelectorAll("p > slot").length,
				root.querySelector("p:only-child").id, root.querySelector(":root")].join("|")`,
			want: "|2|in|",
		},
		{
			name: "its host copied has none",
			script: `attach(); const copy = $("host").cloneNode(true);
				return [copy.shadowRoot, copy.childNodes.length].join("|")`,
			want: "|3",
		},
		{
			name: "its host copied has a copy, where it says so",
			script: `const root = $("host").attachShadow({ mode: "open", clonable: true }); root.innerHTML = "<p>in</p>";
				const copy = $("host").cloneNode(true).shadowRoot; return copy ? copy.innerHTML : "none"`,
			want:  "<p>in</p>",
			today: "none",
			why:   "cloneNode does not read clonable",
		},
		{
			name: "it goes with its host, and back",
			script: `const root = attach(), host = $("host"); host.remove(); const away = root.isConnected;
				document.body.append(host); return [away, root.isConnected, given(root)].join("|")`,
			want: "false|true|first:title|rest:text body",
		},
		{
			name: "a range stays in one tree",
			script: `const root = attach(), range = new Range(); range.setStart(document.body, 0);
				range.setEnd(root.firstChild, 1); return [range.collapsed, nameOf(range.startContainer)].join("|")`,
			want: "true|in",
		},
		{
			name: "a range over all of it",
			script: `const root = attach("<p>a<!--b--></p>c"), range = new Range(); range.selectNodeContents(root);
				return [range.toString(), nameOf(range.commonAncestorContainer), kinds(range.cloneContents())].join("|")`,
			want: "ac|root|P,#text",
		},
		{
			name: "its changes are told in it alone",
			script: `const root = attach(); const outside = told(document, () => root.append("a"));
				return outside + "|" + told(root, () => root.firstChild.remove())`,
			want: "|#document-fragment:+:-P:<>#text",
		},
	})
}

func TestStylesStayOnTheirSideOfAShadowTree(t *testing.T) {
	const styled = `const root = attach('<style>p { color: rgb(1, 2, 3) } :host { display: block; width: 120px }' +
			'::slotted(b) { color: rgb(4, 5, 6) }</style><p id="in"><slot name="title"></slot><slot></slot></p>');
		document.body.insertAdjacentHTML("beforeend", '<style>p { width: 77px }</style><p id="out">out</p>');
		const look = (node) => getComputedStyle(node);`
	const undrawn = "shadow trees are not drawn (light#267), so their sheets are not read"

	holdNet(t, cardPage, []netCase{
		{
			name:   "a rule of the tree does not leave it",
			script: styled + `return look($("out")).color`,
			want:   "rgb(0, 0, 0)",
		},
		{
			name:   "a rule of the page does not go in",
			script: styled + `return String(look(root.getElementById("in")).width === "77px")`,
			want:   "false",
		},
		{
			name:   "a rule of the tree, in it",
			script: styled + `return look(root.getElementById("in")).color`,
			want:   "rgb(1, 2, 3)",
			today:  "",
			why:    undrawn,
		},
		{
			name:   ":host",
			script: styled + `return look($("host")).display`,
			want:   "block",
			today:  "inline",
			why:    undrawn,
		},
		{
			name:   "::slotted",
			script: styled + `return look($("title")).color`,
			want:   "rgb(4, 5, 6)",
			today:  "rgb(0, 0, 0)",
			why:    undrawn,
		},
		{
			name: "a host is as tall as its tree",
			script: `$("host").style.display = "block"; attach('<div style="height: 70px"></div>');
				return $("host").offsetHeight === 70`,
			want:  "true",
			today: "false",
			why:   "a host shows its own children (light#267)",
		},
	})
}

func TestAnEventGoesThroughTwoShadowTrees(t *testing.T) {
	const sent = `const [outer, inner] = nest(), deep = inner.getElementById("deep");
		const send = (node, composed = true) => node.dispatchEvent(new Event("poke", { bubbles: true, composed }));`

	holdNet(t, cardPage, []netCase{
		{
			name: "every step of it",
			script: sent + `let path; deep.addEventListener("poke", (event) => { path = names(event.composedPath()); });
				send(deep); return path`,
			want: "deep root inner root host body html document window",
		},
		{
			name: "its target as each tree sees it, and its phase",
			script: sent + `const seen = []; for (const at of [inner, outer.getElementById("inner"), outer, $("host"),
				document.body]) at.addEventListener("poke", (event) => seen.push(nameOf(event.target) + event.eventPhase));
				send(deep); return seen.join()`,
			want: "deep3,inner2,inner3,host2,host3",
		},
		{
			name: "one that stays in its tree",
			script: sent + `const seen = []; for (const at of [inner, outer.getElementById("inner"), outer, $("host")])
				at.addEventListener("poke", () => seen.push(nameOf(at))); send(deep, false); return seen.join()`,
			want: "root",
		},
		{
			name: "of a node two slots pass on",
			script: sent + `let path; $("body").addEventListener("poke", (event) => { path = names(event.composedPath()); });
				send($("body")); return path`,
			want: "body passing last root inner root host body html document window",
		},
		{
			name: "of a node no slot takes",
			script: sent + `let path; $("title").addEventListener("poke", (event) => { path = names(event.composedPath()); });
				send($("title")); return path`,
			want: "title host body html document window",
		},
		{
			name: "over, its path is empty",
			script: sent + `let kept; deep.addEventListener("poke", (event) => { kept = event; });
				send(deep); return kept.composedPath().length + nameOf(kept.target)`,
			want: "0host",
		},
	})
}

// focusPage has a control before a host, one in its shadow tree, one of its own that a slot
// takes, and one after it.
const focusPage = `<!DOCTYPE html><body>` + netTools + `<button id="before">a</button><div id="host"><button
	id="child">b</button></div><button id="after">c</button><script>
	const root = $("host").attachShadow({ mode: "open", delegatesFocus: true });
	root.innerHTML = '<button id="in">d</button><slot></slot>';
	const active = () => {
		const within = root.activeElement;
		return nameOf(document.activeElement) + (within ? ">" + nameOf(within) : "");
	};
</script>`

func TestTheFocusInAShadowTree(t *testing.T) {
	const undrawn = "what is in a shadow tree is not drawn, so it takes no focus (light#267)"
	for _, c := range []netCase{
		{name: "a control in it", script: `root.getElementById("in").focus()`, want: "host>in", today: "body", why: undrawn},
		{name: "a host that hands it on", script: `$("host").focus()`, want: "host>in", today: "body", why: undrawn},
		{name: "a child of the host", script: `$("child").focus()`, want: "child"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, focusPage)
			draw := s.window()

			s.eval(`(() => { ` + c.script + ` })()`)
			draw()
			s.rt.Frame()

			c.check(t, s.eval(`active()`))
			s.quiet()
		})
	}
}

func TestTabGoesThroughAShadowTree(t *testing.T) {
	s := run(t, focusPage)
	win := platform.NewWindow(platform.Size(800, 600))
	win.Add(s.page.Doc)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)

	s.eval(`$("before").focus()`)
	w.RunFrames(1)
	s.rt.Frame()

	var went string
	for range 3 {
		if strings.HasSuffix(went, "after ") {
			break
		}
		win.Input().SetKey(input.KeyTab, true)
		w.RunFrames(1)
		win.Input().SetKey(input.KeyTab, false)
		w.RunFrames(1)
		s.rt.Frame()
		went += s.eval(`active()`) + " "
	}

	netCase{
		want:  "host>in child after ",
		today: "child after ",
		why:   "what is in a shadow tree is not drawn, so Tab passes it over (light#267)",
	}.check(t, went)
	s.quiet()
}

func TestShadowTreesOfWhatATemplateHolds(t *testing.T) {
	const page = `<!DOCTYPE html><body>` + netTools + `<template id="declares"><div><template shadowrootmode="open"
		shadowrootclonable><p>in</p></template></div></template><template id="plain"><p>a</p><slot></slot></template>`

	const undeclared = "a shadow tree that markup declares inside a template is not made"

	holdNet(t, page, []netCase{
		{
			name: "declared in it",
			script: `const host = $("declares").content.firstChild;
				return [host.shadowRoot ? host.shadowRoot.innerHTML : "none", host.childNodes.length].join("|")`,
			want:  "<p>in</p>|0",
			today: "none|1",
			why:   undeclared,
		},
		{
			name: "declared in it, copied",
			script: `const host = document.importNode($("declares").content, true).firstChild;
				return host.shadowRoot ? host.shadowRoot.innerHTML : "none"`,
			want:  "<p>in</p>",
			today: "none",
			why:   undeclared,
		},
		{
			name: "filled by copies of it, each its own",
			script: `const card = () => { const host = document.createElement("div");
					host.attachShadow({ mode: "open" }).append($("plain").content.cloneNode(true));
					document.body.append(host); return host; };
				const one = card(), other = card(); one.shadowRoot.firstChild.textContent = "b"; one.append("light");
				return [one.shadowRoot.innerHTML, other.shadowRoot.innerHTML, $("plain").innerHTML,
					names(one.shadowRoot.lastChild.assignedNodes()), one.shadowRoot.firstChild.ownerDocument === document].join("|")`,
			want: "<p>b</p><slot></slot>|<p>a</p><slot></slot>|<p>a</p><slot></slot>|light|true",
		},
	})
}
