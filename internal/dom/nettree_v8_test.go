//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// namedPage has nodes that are never drawn on every side of the few that are.
const namedPage = `<!DOCTYPE html><!--top--><html id="html"><head><title id="title">Name</title>` +
	`<style id="style">p { color: rgb(1, 2, 3) }</style></head><!--mid--><body><p id="p">one<!--c-->two</p>` +
	`<template id="t"><i>x</i><!--d-->y</template>` + netTools + `</body></html><!--end-->`

func TestAScriptReadsTheHeadAndTheDocument(t *testing.T) {
	const html = `const html = document.documentElement, head = document.head, body = document.body;`

	holdNet(t, namedPage, []netCase{
		{
			name:   "what the document and its element hold",
			script: html + `return [kinds(document), kinds(html), kinds(head)].join("|")`,
			want:   "html,#comment,HTML,#comment|HEAD,#comment,BODY|TITLE,STYLE",
		},
		{
			name: "what stands beside what",
			script: html + `return [body.previousSibling.data, head.nextSibling.data, body.previousElementSibling === head,
				html.children.length, html.previousSibling.data, html.nextSibling.data].join("|")`,
			want: "mid|mid|true|2|top|end",
		},
		{
			name:   "its markup and its text",
			script: html + `return head.innerHTML + "|" + head.textContent`,
			want: `<title id="title">Name</title><style id="style">p { color: rgb(1, 2, 3) }</style>` +
				`|Namep { color: rgb(1, 2, 3) }`,
		},
		{
			name: "none of it has a box",
			script: html + `return [head.offsetWidth, $("title").offsetHeight, $("style").offsetWidth, $("t").offsetWidth,
				head.getClientRects().length, head.offsetParent].join("|")`,
			want: "0|0|0|0|0|",
		},
		{
			name: "its title changed",
			script: html + `$("title").firstChild.data = "New"; const first = document.title; document.title = "Newer";
				return [first, $("title").textContent, kinds($("title"))].join("|")`,
			want: "New|Newer|#text",
		},
		{
			name: "a style moved to the body, and out",
			script: html + `const color = () => getComputedStyle($("p")).color; body.prepend($("style"));
				const moved = [kinds(head), body.firstChild.id, color()]; $("style").remove();
				return [...moved, color()].join("|")`,
			want: "TITLE|style|rgb(1, 2, 3)|rgb(0, 0, 0)",
		},
		{
			name: "taken out, and put back",
			script: html + `const color = () => getComputedStyle($("p")).color; head.remove();
				const without = [document.head, kinds(html), color()]; html.prepend(head);
				return [...without, document.head === head, document.title, color()].join("|")`,
			want: "|#comment,BODY|rgb(0, 0, 0)|true|Name|rgb(1, 2, 3)",
		},
		{
			name:   "its title once it is out",
			script: html + `head.remove(); return document.title`,
			want:   "",
			today:  "Name",
			why:    "the title is kept as it last was",
		},
		{
			name: "another before it",
			script: html + `const other = document.createElement("head"); html.prepend(other);
				return [document.head === other, kinds(html)].join("|")`,
			want: "true|HEAD,HEAD,#comment,BODY",
		},
		{
			name: "the body replaced",
			script: html + `const other = document.createElement("body"); other.append($("p")); body.replaceWith(other);
				return [document.body === other, kinds(html), $("p").offsetWidth > 0].join("|")`,
			want: "true|HEAD,#comment,BODY|true",
		},
		{
			name: "what changed in it",
			script: html + `return told(document, () => { head.append(document.createElement("meta"));
				$("title").firstChild.data = "x"; $("title").textContent = "y" })`,
			want: "HEAD:+META:-:STYLE<> #text~Name TITLE:+#text:-#text:<>",
		},
		{
			name: "a range from it into the body",
			script: html + `const range = new Range(); range.setStart($("title").firstChild, 1);
				range.setEnd($("p").firstChild, 2);
				return [range.toString(), range.commonAncestorContainer.nodeName, kinds(range.cloneContents())].join("|")`,
			want: "amep { color: rgb(1, 2, 3) }on|HTML|HEAD,#comment,BODY",
		},
	})
}

func TestAWholeDocumentIsWrittenAsItWasRead(t *testing.T) {
	const page = `<html lang="en"><head><title>N</title><!--h--></head><!--m--><body class=""><p>a<!--b--></p>` +
		`<template><i>x</i></template><svg viewBox="0 0 1 1"><title>t</title></svg><table><tbody><tr></tr></tbody></table>` +
		`</body></html>`
	s := run(t, "<!DOCTYPE html>"+page)

	if got := s.eval(`document.documentElement.outerHTML`); got != page {
		t.Errorf("\n got %s\nwant %s", got, page)
	}
}

func TestAScriptReadsWhatATemplateHolds(t *testing.T) {
	holdNet(t, namedPage, []netCase{
		{
			name: "its markup, and nothing under it",
			script: `const t = $("t"); return [t.innerHTML, kinds(t), kinds(t.content), t.textContent,
				t.content.textContent].join("|")`,
			want: "<i>x</i><!--d-->y||I,#comment,#text||xy",
		},
		{
			name:   "a child of its own is not written",
			script: `const t = $("t"); t.append("child"); return [t.innerHTML, kinds(t), t.textContent, t.outerHTML].join("|")`,
			want:   `<i>x</i><!--d-->y|#text|child|<template id="t"><i>x</i><!--d-->y</template>`,
		},
		{
			name: "written again",
			script: `const t = $("t"), content = t.content; t.innerHTML = "<tr><td>z</td></tr>";
				return [kinds(content), content === t.content, kinds(t)].join("|")`,
			want: "TR|true|",
		},
		{
			name:   "copied, deep and not",
			script: `const t = $("t"); return t.cloneNode(true).innerHTML + "|" + t.cloneNode().innerHTML`,
			want:   "<i>x</i><!--d-->y|",
		},
		{
			name: "out of the page's sight",
			script: `const t = $("t"), i = t.content.querySelector("i"); return [document.querySelector("#t i"),
				document.getElementsByTagName("i").length, i.textContent, t.contains(i), i.getRootNode() === t.content,
				i.isConnected, t.content.parentNode, t.content.host].join("|")`,
			want: "|0|x|false|true|false||",
		},
		{
			name:   "of a document of its own",
			script: `return String($("t").content.ownerDocument === document)`,
			want:   "false",
			today:  "true",
			why:    "what a template holds is made in the page's own document",
		},
		{
			name: "put in the page",
			script: `const t = $("t"), i = t.content.firstChild; document.body.append(t.content);
				return [t.innerHTML, i.ownerDocument === document, i.isConnected, i.offsetWidth > 0,
				document.body.lastChild.data].join("|")`,
			want: "|true|true|true|y",
		},
		{
			name: "its changes are told in it alone",
			script: `const t = $("t"); const outside = told(document, () => t.content.append("z"));
				return outside + "|" + told(t.content, () => t.content.append("z"))`,
			want: "|#document-fragment:+#text:-:#text<>",
		},
		{
			name:   "it is told as it is written again",
			script: `const t = $("t"); return told(t.content, () => { t.innerHTML = "<b></b>" })`,
			want:   "#document-fragment:+B:-I,#comment,#text:<>",
			today:  "",
			why:    "innerHTML of a template tells the observers of its content nothing",
		},
		{
			name:   "what the page is told as it comes in",
			script: `return told(document, () => document.body.prepend($("t").content))`,
			want:   "BODY:+I,#comment,#text:-:<>P",
		},
		{
			name: "a range in it, and one round it",
			script: `const t = $("t"), range = new Range(); range.selectNode(t);
				const copy = range.cloneContents().firstChild.innerHTML; range.selectNodeContents(t.content);
				const text = range.toString(), out = kinds(range.extractContents());
				return [copy, text, out, t.innerHTML].join("|")`,
			want: "<i>x</i><!--d-->y|xy|I,#comment,#text|",
		},
	})
}

func TestAScriptReadsCommentsWhereTheyStand(t *testing.T) {
	holdNet(t, namedPage, []netCase{
		{
			name: "between two texts",
			script: `const p = $("p"); return [p.innerHTML, kinds(p), p.children.length, p.textContent, p.innerText,
				p.firstChild.nextSibling.data, p.lastChild.previousSibling.data].join("|")`,
			want: "one<!--c-->two|#text,#comment,#text|0|onetwo|onetwo|c|c",
		},
		{
			name: "the two are as wide as one",
			script: `const p = $("p"); p.style.display = "inline-block"; const width = p.offsetWidth, height = p.offsetHeight;
				p.textContent = "onetwo"; return [width > 0, p.offsetWidth === width, p.offsetHeight === height].join("|")`,
			want: "true|true|true",
		},
		{
			name: "the two are one word",
			script: `const p = $("p"); p.style.width = "1px"; const height = p.offsetHeight; p.textContent = "onetwo";
				return p.offsetHeight === height`,
			want: "true",
		},
		{
			name: "changed, moved, normalized",
			script: `const p = $("p"), c = p.childNodes[1]; c.data = "x-y"; p.normalize(); const kept = p.innerHTML;
				p.append(c); p.normalize(); return kept + "|" + p.innerHTML + "|" + kinds(p)`,
			want: "one<!--x-y-->two|onetwo<!--x-y-->|#text,#comment",
		},
		{
			name: "a range counts them, and does not say them",
			script: `const p = $("p"), range = new Range(); range.setStart(p, 1); range.setEnd(p, 3);
				const text = range.toString(), copy = kinds(range.cloneContents()); p.childNodes[1].remove();
				return [text, copy, range.startOffset, range.endOffset].join("|")`,
			want: "two|#comment,#text|1|2",
		},
		{
			name: "a range deletes one",
			script: `const p = $("p"), range = new Range(); range.selectNode(p.childNodes[1]); range.deleteContents();
				return [kinds(p), range.startOffset, range.collapsed].join("|")`,
			want: "#text,#text|1|true",
		},
		{
			name: "what changed of them",
			script: `const p = $("p"); return told(document, () => { p.insertBefore(document.createComment("n"), p.lastChild);
				p.childNodes[1].data = "z"; p.childNodes[1].remove() })`,
			want: "P:+#comment:-:#comment<>#text #comment~c P:+:-#comment:#text<>#comment",
		},
	})
}

func TestSelectorsBesideWhatIsNotDrawn(t *testing.T) {
	holdNet(t, namedPage, []netCase{
		{
			name: "a script's",
			script: `const one = (selector) => { const found = document.querySelector(selector);
				return found ? found.id || found.localName : "none"; };
				return ["head + body", "title + style", "head > :last-child", "p + template", "body > :nth-child(2)",
				"body > script:last-child", "template:empty", "body > p:first-child"].map(one).join("|")`,
			want: "body|style|style|t|t|script|t|p",
		},
		{
			name: "a sheet's, past a comment",
			script: `$("p").outerHTML = "<!--a--><p id=p></p><!--b--><u id=u></u><!--c-->"; const sheet = document.createElement(
				"style"); sheet.textContent = "p:first-child { width: 11px } p + u { width: 12px; display: block }" +
				"p:empty { height: 13px }"; document.head.append(sheet); const look = (id) => getComputedStyle($(id));
				return [look("p").width, look("u").width, look("p").height].join("|")`,
			want: "11px|12px|13px",
		},
	})
}

func TestAScriptReadsOddMarkupBack(t *testing.T) {
	holdNet(t, namedPage, []netCase{
		{
			name: "an attribute written twice",
			script: `const p = $("p"); p.innerHTML = '<a title="1" TITLE="2" href="">x</a>'; const a = p.firstChild;
				return [p.innerHTML, a.attributes.length, a.title].join("|")`,
			want: `<a title="1" href="">x</a>|2|1`,
		},
		{
			name: "rows put right by markup, and left by a script",
			script: `const div = document.createElement("div"); div.innerHTML = "<table><tr><td>a</table>";
				const table = div.firstChild; table.append(document.createElement("tr")); document.body.append(div);
				return [div.innerHTML, table.rows.length].join("|")`,
			want: "<table><tbody><tr><td>a</td></tr></tbody><tr></tr></table>|2",
		},
		{
			name: "attributes that are there and empty",
			script: `const p = $("p"); for (const name of ["class", "style", "hidden", "title"]) p.setAttribute(name, "");
				return p.cloneNode().outerHTML + p.matches("[class][style][hidden][title]")`,
			want: `<p id="p" class="" style="" hidden="" title=""></p>true`,
		},
		{
			name: "attributes the browser acts on",
			script: `const p = $("p"); p.innerHTML = '<input autofocus disabled><a href="#x">l</a><a>n</a><div popover></div>' +
				'<details open></details><b onclick="void 0" autofocus href="#y"></b>';
				const [input, link, plain, , , b] = p.children;
				return [p.innerHTML, input.autofocus, b.getAttribute("href"), b.hasAttribute("autofocus"), typeof b.onclick,
				link.matches(":link"), plain.matches(":link"), b.matches(":link"), b.matches("[href][autofocus]")].join("|")`,
			want: `<input autofocus="" disabled=""><a href="#x">l</a><a>n</a><div popover=""></div>` +
				`<details open=""></details><b onclick="void 0" autofocus="" href="#y"></b>` +
				`|true|#y|true|function|true|false|false|true`,
		},
	})
}

// TestWhatThePageAloneHoldsOutlivesASweep lets go of all a script held of some nodes, and finds
// them as it left them.
func TestWhatThePageAloneHoldsOutlivesASweep(t *testing.T) {
	s := &scripted{t: t}
	s.start(namedPage+`<div id="box"></div>`, dom.Host{Budget: waitAtMost})
	s.eval(`(() => {
		window.heard = [];
		window.leave = (node, name) => {
			node.mark = name;
			node.addEventListener("poke", () => heard.push(name));
		};
		window.found = (node) => {
			heard.length = 0;
			node.dispatchEvent(new Event("poke"));
			return (node.mark + " " + heard.join()).trim();
		};
		window.away = document.createElement("div");
		away.attachShadow({ mode: "open" }).innerHTML = "<p>a<!--b--></p><svg><path/></svg><template><i>c</i></template>";
		$("box").append(document.createComment("d"), make("svg", {}, make("g")), document.createElement("div"));
		$("box").lastChild.attachShadow({ mode: "open" }).innerHTML = "<button>b</button>";

		leave($("box").firstChild, "comment");
		leave($("box").childNodes[1].firstChild, "g");
		leave($("box").lastChild.shadowRoot.firstChild, "button");
		leave(away.shadowRoot, "root");
		leave(away.shadowRoot.firstChild, "p");
		leave($("t").content.firstChild, "i");
		window.gone = new WeakRef(document.createElement("i"));
	})()`)

	s.frames("a sweep", func() bool {
		s.eval(`new Array(1e6).fill(0).length`)
		s.rt.Sweep()

		return s.eval(`String(gone.deref() === undefined)`) == "true"
	})
	s.rt.Sweep()

	const let = "a node of a tree that is not the page's is let go of with what a script put on it"
	for _, c := range []netCase{
		{
			name:   "the trees",
			script: `[$("box").innerHTML, away.shadowRoot.innerHTML, away.shadowRoot.host === away].join("|")`,
			want: "<!--d--><svg><g></g></svg><div></div>|" +
				"<p>a<!--b--></p><svg><path></path></svg><template><i>c</i></template>|true",
		},
		{name: "a comment", script: `found($("box").firstChild)`, want: "comment comment"},
		{name: "a node of an svg", script: `found($("box").childNodes[1].firstChild)`, want: "g g"},
		{name: "a shadow root", script: `found(away.shadowRoot)`, want: "root root"},
		{
			name:   "a node of a shadow tree of the page",
			script: `found($("box").lastChild.shadowRoot.firstChild)`,
			want:   "button button",
			today:  "undefined",
			why:    let,
		},
		{
			name:   "a node of a shadow tree out of the page",
			script: `found(away.shadowRoot.firstChild)`,
			want:   "p p",
			today:  "undefined",
			why:    let,
		},
		{
			name:   "a node a template holds",
			script: `found($("t").content.firstChild)`,
			want:   "i i",
			today:  "undefined",
			why:    let,
		},
	} {
		t.Run(c.name, func(t *testing.T) { c.check(t, s.eval(c.script)) })
	}
	s.quiet()
}
