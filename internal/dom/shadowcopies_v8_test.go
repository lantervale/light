//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestACopyOfAHostHasItsShadowTreeWhereItIsClonable(t *testing.T) {
	const page = `<!DOCTYPE html><body>` + netTools + `<div id="host"><b>light</b></div><script>
		const attach = (host, options = {}) => host.attachShadow({ mode: "open", clonable: true, ...options });
		const inside = (host) => (host.shadowRoot ? host.shadowRoot.innerHTML : "none");
	</script>`

	holdNet(t, page, []netCase{
		{
			name: "whole, though the copy is not deep",
			script: `attach($("host")).innerHTML = "<p>a<i>b</i></p>"; const copy = $("host").cloneNode();
				return [inside(copy), copy.childNodes.length].join("|")`,
			want: "<p>a<i>b</i></p>|0",
		},
		{
			name: "with what it was attached with",
			script: `attach($("host"), { delegatesFocus: true, serializable: true, slotAssignment: "manual" });
				const { mode, delegatesFocus, clonable, serializable, slotAssignment } =
				$("host").cloneNode().shadowRoot; return [mode, delegatesFocus, clonable, serializable, slotAssignment].join("|")`,
			want: "open|true|true|true|manual",
		},
		{
			name: "of its own",
			script: `const root = attach($("host")); root.innerHTML = "<p>a</p>"; const copy = $("host").cloneNode(true);
				copy.shadowRoot.firstChild.textContent = "b";
				return [inside($("host")), inside(copy), copy.shadowRoot.host === copy,
				copy.innerHTML].join("|")`,
			want: "<p>a</p>|<p>b</p>|true|<b>light</b>",
		},
		{
			name: "of a host below what is copied",
			script: `attach($("host")).innerHTML = "<p>a</p>"; const copy = document.body.cloneNode(true);
				return inside(copy.querySelector("#host"))`,
			want: "<p>a</p>",
		},
		{
			name: "and of one in it, where that one is clonable too",
			script: `const root = attach($("host")); root.innerHTML = "<div></div><section></section>";
				attach(root.firstChild).innerHTML = "<p>a</p>"; attach(root.lastChild, { clonable: false }).innerHTML = "<p>b</p>";
				const copy = $("host").cloneNode().shadowRoot; return [inside(copy.firstChild), inside(copy.lastChild)].join("|")`,
			want: "<p>a</p>|none",
		},
		{
			name: "of a host a template holds",
			script: `const template = document.createElement("template"); template.innerHTML = "<div></div>";
				attach(template.content.firstChild).innerHTML = "<p>a</p>";
				return inside(template.cloneNode(true).content.firstChild)`,
			want: "<p>a</p>",
		},
		{
			name: "in a range's copy",
			script: `attach($("host")).innerHTML = "<p>a</p>"; const range = new Range(); range.selectNode($("host"));
				return inside(range.cloneContents().firstChild)`,
			want: "<p>a</p>",
		},
		{
			name: "there as its class builds it",
			script: `customElements.define("x-own", class extends HTMLElement { constructor() { super();
				if (this.shadowRoot) this.found = inside(this); else attach(this).innerHTML = "<p>own</p>"; } });
				const own = document.createElement("x-own"); own.shadowRoot.firstChild.textContent = "changed";
				const copy = own.cloneNode(true); return [copy.found, inside(copy)].join("|")`,
			want: "<p>changed</p>|<p>changed</p>",
		},
		{
			name: "whatever a class in it makes of cloneNode",
			script: `customElements.define("x-in", class extends HTMLElement { cloneNode() { return new Text("not this"); } });
				attach($("host")).innerHTML = "<x-in><i>a</i></x-in>"; const range = new Range();
				range.selectNodeContents($("host").shadowRoot); return [inside($("host").cloneNode()),
				range.cloneContents().firstChild.localName,
				document.importNode($("host").shadowRoot.firstChild).localName].join("|")`,
			want: "<x-in><i>a</i></x-in>|x-in|x-in",
		},
		{
			name: "and classes build what it holds",
			script: `customElements.define("x-in", class extends HTMLElement {
				constructor() { super(); this.built = "built"; } });
				attach($("host")).innerHTML = "<x-in></x-in>"; $("host").append(document.createElement("x-in"));
				const copy = $("host").cloneNode(true); return [copy.shadowRoot.firstChild.built, copy.lastChild.built].join("|")`,
			want: "built|built",
		},
	})
}

func TestMarkupDeclaresShadowTreesInTemplates(t *testing.T) {
	const page = `<!DOCTYPE html><body>` + netTools + `<template id="deep"><template><div><template shadowrootmode="open"
		><p>in</p></template></div></template></template><template id="straight"><template shadowrootmode="open"
		>no host</template></template><div id="to"></div><script>
		const inside = (host) => (host.shadowRoot ? host.shadowRoot.innerHTML : "none");
	</script>`

	holdNet(t, page, []netCase{
		{
			name:   "in one a template holds",
			script: `return inside($("deep").content.firstChild.content.firstChild)`,
			want:   "<p>in</p>",
		},
		{
			name: "not where a template holds the declaration itself",
			script: `const kept = $("straight").content.firstChild;
				return [kept.localName, kept.innerHTML, $("straight").shadowRoot].join("|")`,
			want: "template|no host|",
		},
		{
			name: "by setHTMLUnsafe",
			script: `$("to").setHTMLUnsafe('<template><div><template shadowrootmode="open">a</template></div></template>');
				return inside($("to").firstChild.content.firstChild)`,
			want: "a",
		},
		{
			name: "not by innerHTML",
			script: `$("to").innerHTML = '<template><div><template shadowrootmode="open">a</template></div></template>';
				return inside($("to").firstChild.content.firstChild)`,
			want: "none",
		},
	})
}

func TestTheTitleOfAPageWrittenInItsBody(t *testing.T) {
	s := run(t, `<!DOCTYPE html><body><p>words</p><title>below</title>`)

	if got := s.eval(`document.title`); got != "below" {
		t.Errorf("the title is %q, want below", got)
	}
}

func TestTheTitleIsTheFirstTitleOfTheDocument(t *testing.T) {
	const page = `<!DOCTYPE html><head><title> A  name </title></head><body>` + netTools + `<p id="p">words</p>`

	holdNet(t, page, []netCase{
		{
			name:   "in the head",
			script: `return document.title`,
			want:   "A name",
		},
		{
			name: "in the body, once the head has none",
			script: `document.querySelector("title").remove(); const none = document.title;
				$("p").innerHTML = "<title>below</title><title>second</title>"; return none + "|" + document.title`,
			want: "|below",
		},
		{
			name: "set there",
			script: `document.querySelector("title").remove(); $("p").innerHTML = "<title>below</title>";
				document.title = "set"; return [$("p").textContent, document.head.children.length].join("|")`,
			want: "set|0",
		},
		{
			name: "not one of an svg, nor one a template holds",
			script: `document.querySelector("title").remove();
				$("p").innerHTML = "<svg><title>drawing</title></svg><template><title>held</title></template>";
				return document.title`,
			want: "",
		},
		{
			name: "set with none and no head",
			script: `document.head.remove(); document.title = "set";
				return document.title + document.querySelectorAll("title").length`,
			want: "0",
		},
	})
}
