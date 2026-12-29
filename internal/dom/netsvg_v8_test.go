//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// iconPage has a sprite of two symbols, an icon that uses one, and a place to move it to.
const iconPage = `<!DOCTYPE html><body style="margin: 0">` + netTools + `<svg id="sprite" style="display: none">` +
	`<symbol id="dot" viewBox="0 0 16 16"><path id="shape" d="M0 0h16v16z"/></symbol>` +
	`<symbol id="bar" viewBox="0 0 16 16"><path d="M1 1h2v2z"/></symbol></svg>` +
	`<div id="one"><svg id="icon" width="24" height="24" viewBox="0 0 24 24"><use id="use" href="#dot"/></svg></div>` +
	`<div id="two"></div>` +
	`<template id="kept"><svg id="copied" width="10" height="12"><path d="M5 5h5v5z"/></svg></template>`

const (
	dotPath = `d="M0 0h16v16z"`
	barPath = `d="M1 1h2v2z"`
)

// drawnSvg is an svg after a script: the size of its box, what is in the picture drawn of it,
// and what is not.
type drawnSvg struct {
	name    string
	script  string
	id      string
	size    string
	in, out string
}

func TestAnSvgIsDrawnAsAScriptLeavesIt(t *testing.T) {
	for _, c := range []drawnSvg{
		{
			name: "built whole",
			script: `$("two").append(make("svg", { id: "made", width: "32", height: "16", viewBox: "0 0 8 8" },
				make("g", {}, make("path", { d: "M0 0h8v8z" }))))`,
			id:   "made",
			size: "32 by 16",
			in:   `<g><path d="M0 0h8v8z"></path></g>`,
		},
		{
			name: "put in the page empty, then filled",
			script: `const made = make("svg", { id: "made" }); $("two").append(made);
				made.setAttribute("height", "16"); made.setAttribute("width", "32"); made.append(make("path", { d: "M0 0h8v8z" }))`,
			id:   "made",
			size: "32 by 16",
			in:   `d="M0 0h8v8z"`,
		},
		{
			name:   "written as markup",
			script: `$("two").innerHTML = '<svg id="made" viewbox="0 0 4 2" width="40"><rect width="4" height="2"/></svg>'`,
			id:     "made",
			size:   "40 by 20",
			in:     `<rect width="4" height="2">`,
		},
		{
			name: "what it holds written as markup",
			script: `$("icon").innerHTML = '<defs><lineargradient id="fade"/></defs>' +
				'<path fill="url(#fade)" d="M9 9h9v9z"/>'`,
			id:   "icon",
			size: "24 by 24",
			in:   `<linearGradient id="fade"></linearGradient></defs><path fill="url(#fade)" d="M9 9h9v9z">`,
			out:  "xhtml",
		},
		{
			name:   "copied out of a template",
			script: `$("two").append($("kept").content.cloneNode(true))`,
			id:     "copied",
			size:   "10 by 12",
			in:     `d="M5 5h5v5z"`,
		},
		{
			name:   "what it uses is changed",
			script: `$("shape").setAttribute("d", "M7 7h1v1z")`,
			id:     "icon",
			size:   "24 by 24",
			in:     `d="M7 7h1v1z"`,
			out:    dotPath,
		},
		{
			name:   "what it uses is filled further",
			script: `$("dot").append(make("circle", { r: "3" }))`,
			id:     "icon",
			size:   "24 by 24",
			in:     `<circle r="3">`,
		},
		{
			name:   "it uses another",
			script: `$("use").setAttribute("href", "#bar")`,
			id:     "icon",
			size:   "24 by 24",
			in:     barPath,
			out:    dotPath,
		},
		{
			name:   "by the older attribute",
			script: `$("use").removeAttribute("href"); $("use").setAttributeNS(XLINK, "xlink:href", "#bar")`,
			id:     "icon",
			size:   "24 by 24",
			in:     barPath,
			out:    dotPath,
		},
		{
			name:   "what it uses is gone",
			script: `$("dot").remove()`,
			id:     "icon",
			size:   "24 by 24",
			in:     `<use id="use"`,
			out:    dotPath,
		},
		{
			name: "what it uses comes later",
			script: `$("use").setAttribute("href", "#late");
				$("two").innerHTML = '<svg style="display: none"><symbol id="late"><path d="M9 9h9v9z"/></symbol></svg>'`,
			id:   "icon",
			size: "24 by 24",
			in:   `d="M9 9h9v9z"`,
			out:  dotPath,
		},
		{
			name:   "what it uses is moved to another svg",
			script: `$("two").append(make("svg", { width: "0", height: "0" }, $("dot"))); $("sprite").remove()`,
			id:     "icon",
			size:   "24 by 24",
			in:     dotPath,
		},
		{
			name:   "moved to another parent",
			script: `$("two").append($("icon"))`,
			id:     "icon",
			size:   "24 by 24",
			in:     dotPath,
		},
		{
			name:   "out of the page and back",
			script: `const icon = $("icon"); icon.remove(); icon.setAttribute("width", "48"); $("one").prepend(icon)`,
			id:     "icon",
			size:   "48 by 24",
			in:     dotPath,
		},
		{
			name:   "its parent written again",
			script: `$("one").innerHTML = $("one").innerHTML`,
			id:     "icon",
			size:   "24 by 24",
			in:     dotPath,
		},
		{
			name: "given a shape of another svg",
			script: `$("two").append(make("svg", { id: "other", width: "9", height: "9" },
				make("path", { id: "p", d: "M3 3h3v3z" })));
				$("icon").append($("p"))`,
			id:   "icon",
			size: "24 by 24",
			in:   `d="M3 3h3v3z"`,
		},
		{
			name: "its text",
			script: `$("icon").append(make("text", { id: "words" }, "Hello")); $("words").firstChild.data = "Bye & all";
				$("words").append(document.createComment("not said"), make("tspan", {}, "now"))`,
			id:   "icon",
			size: "24 by 24",
			in:   `Bye &amp; all`,
			out:  "Hello",
		},
		{
			name:   "its width",
			script: `$("icon").setAttribute("width", "60")`,
			id:     "icon",
			size:   "60 by 24",
			in:     dotPath,
		},
		{
			name: "its height by its viewBox",
			script: `const icon = $("icon"); icon.removeAttribute("height"); icon.setAttribute("viewBox", "0 0 10 20");
				icon.style.width = "30px"`,
			id:   "icon",
			size: "30 by 60",
			in:   dotPath,
		},
		{
			name:   "its height with no viewBox left",
			script: `$("icon").removeAttribute("viewBox"); $("icon").removeAttribute("height")`,
			id:     "icon",
			size:   "24 by 150",
			in:     dotPath,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := &scripted{t: t}
			s.start(iconPage, dom.Host{})

			s.eval(`(() => { ` + c.script + ` })()`)

			s.frames("the picture of the svg", func() bool {
				picture := s.picture(c.id)
				return strings.Contains(picture, c.in) && (c.out == "" || !strings.Contains(picture, c.out))
			})
			s.layout()
			box := s.eval(`(() => { const box = $("` + c.id + `").getBoundingClientRect();
				return box.width + " by " + box.height })()`)
			if box != c.size {
				t.Errorf("its box is %s, want %s", box, c.size)
			}
			s.quiet()
		})
	}
}

func TestAScriptReadsAnSvgBack(t *testing.T) {
	holdNet(t, iconPage, []netCase{
		{
			name: "built whole",
			script: `const made = make("svg", { viewBox: "0 0 8 8" }, make("linearGradient", { id: "g" }), "t",
				document.createComment("c")); $("two").append(made); return $("two").innerHTML`,
			want: `<svg viewBox="0 0 8 8"><linearGradient id="g"></linearGradient>t<!--c--></svg>`,
		},
		{
			name: "names keep their case, and markup's are put right",
			script: `$("two").innerHTML = '<svg viewbox="0 0 1 1"><LINEARGRADIENT gradientunits="x"/><clippath/></svg>';
				const svg = $("two").firstChild; return [svg.tagName, svg.firstChild.tagName, svg.lastChild.localName,
				svg.getAttribute("viewBox"), svg.getAttribute("viewbox"), svg.firstChild.attributes[0].name].join("|")`,
			want: "svg|linearGradient|clipPath|0 0 1 1||gradientUnits",
		},
		{
			name: "an attribute's name keeps its case on it alone",
			script: `const p = document.createElement("p"), g = make("g"); p.setAttribute("aBc", "1");
				g.setAttribute("aBc", "1"); return p.outerHTML + g.outerHTML`,
			want: `<p abc="1"></p><g aBc="1"></g>`,
		},
		{
			name: "markup written in it is SVG's",
			script: `const icon = $("icon"); icon.innerHTML = '<g><circle r="1"/></g><title>t</title>';
				return [icon.innerHTML, icon.firstChild.firstChild.namespaceURI === SVG, icon.lastChild.namespaceURI === SVG,
				kinds(icon)].join("|")`,
			want: `<g><circle r="1"></circle></g><title>t</title>|true|true|g,title`,
		},
		{
			name: "HTML in a foreignObject",
			script: `const icon = $("icon"); icon.innerHTML = '<foreignObject><p>a</p></foreignObject>';
				const p = icon.firstChild.firstChild; return [icon.innerHTML, p.namespaceURI.slice(-5), p.tagName].join("|")`,
			want: "<foreignObject><p>a</p></foreignObject>|xhtml|P",
		},
		{
			name: "names and attributes in small letters",
			script: `const icon = $("icon"); icon.innerHTML = '<lineargradient gradientunits="x"></lineargradient>';
				const made = icon.firstChild;
				return [made.localName, made.namespaceURI === SVG, made.attributes[0].name].join("|")`,
			want: `linearGradient|true|gradientUnits`,
		},
		{
			name: "HTML that leaves the svg",
			script: `const icon = $("icon"); icon.innerHTML = "<circle/><p>a</p><rect/>";
				return kinds(icon) + [...icon.children].map((made) => made.namespaceURI === SVG)`,
			want: `circle,P,recttrue,false,true`,
		},
		{
			name: "markup put beside what it has",
			script: `const icon = $("icon"); icon.innerHTML = "<g></g>"; icon.insertAdjacentHTML("beforeend", "<rect/>");
				icon.firstChild.outerHTML = "<path/>"; return kinds(icon) + (icon.firstChild.namespaceURI === SVG)`,
			want: `path,recttrue`,
		},
		{
			name: "a fragment for a range in it",
			script: `const icon = $("icon"); const range = document.createRange(); range.selectNodeContents(icon);
				return range.createContextualFragment("<circle/>").firstChild.namespaceURI === SVG`,
			want: `true`,
		},
		{
			name: "HTML written in its title",
			script: `const icon = $("icon"); icon.innerHTML = "<title></title>"; icon.firstChild.innerHTML = "<b>x</b>";
				return icon.firstChild.firstChild.nodeName`,
			want: `B`,
		},
		{
			name: "HTML written in a foreignObject",
			script: `const icon = $("icon"); icon.innerHTML = "<foreignObject></foreignObject>";
				icon.firstChild.innerHTML = "<p>a</p><circle/>";
				return kinds(icon.firstChild)`,
			want: `P,CIRCLE`,
		},
		{
			name: "an attribute of a namespace",
			script: `const use = $("use"); use.setAttributeNS(XLINK, "xlink:href", "#bar");
				return [use.getAttribute("xlink:href"), use.getAttributeNS(XLINK, "href"), use.getAttribute("href"),
				use.outerHTML].join("|")`,
			want: `#bar|#bar|#dot|<use id="use" href="#dot" xlink:href="#bar"></use>`,
		},
		{
			name: "found by selectors",
			script: `$("two").innerHTML = "<svg><linearGradient></linearGradient></svg>";
				const one = (selector) => document.querySelector(selector);
				return [one("svg > use").id, one("symbol:nth-child(2)").id, one("symbol + symbol").id,
				one("linearGradient") !== null, one("#one > svg:only-child").id,
				$("use").closest("div").id].join("|")`,
			want: "use|bar|bar|true|icon|one",
		},
		{
			name: "moved, both parents say so",
			script: `$("two").append($("icon")); return [$("one").childNodes.length, $("two").firstChild === $("icon"),
				$("icon").parentNode.id, $("use").closest("div").id, $("icon").previousSibling].join("|")`,
			want: "0|true|two|two|",
		},
		{
			name: "moved, its boxes follow",
			script: `const icon = $("icon"), before = icon.getBoundingClientRect(); $("two").append(icon);
				$("one").style.height = "100px"; const now = icon.getBoundingClientRect();
				return [before.top, now.top, now.width, $("two").offsetHeight >= 24].join("|")`,
			want: "0|100|24|true",
		},
		{
			name:   "it has no offsetWidth",
			script: `return typeof $("icon").offsetWidth + " " + $("icon").getBoundingClientRect().width`,
			want:   "undefined 24",
		},
		{
			name: "resized, its parent follows at once",
			script: `const icon = $("icon"); icon.style.display = "block"; icon.setAttribute("height", "40");
				return $("one").offsetHeight`,
			want: "40",
		},
		{
			name: "its text",
			script: `const text = make("text", {}, "a", document.createComment("b"), make("tspan", {}, "c"));
				$("icon").append(text); text.lastChild.textContent = "d";
				return [text.textContent, $("one").textContent, kinds(text)].join("|")`,
			want: "ad|ad|#text,#comment,tspan",
		},
		{
			name: "a range in it",
			script: `const icon = $("icon"), range = new Range(); range.selectNodeContents(icon);
				const copy = range.cloneContents().firstChild, made = range.createContextualFragment('<circle r="1"/>');
				range.insertNode(made); return [copy.namespaceURI === SVG, icon.firstChild.namespaceURI === SVG, kinds(icon),
				range.startOffset, range.endOffset].join("|")`,
			want: "true|true|circle,use|0|2",
		},
		{
			name: "its content put in a group",
			script: `const icon = $("icon"), range = new Range(); range.selectNodeContents(icon);
				range.surroundContents(make("g")); return icon.innerHTML`,
			want: `<g><use id="use" href="#dot"></use></g>`,
		},
		{
			name: "what changed of its attributes",
			script: `return told($("icon"), () => { $("icon").setAttribute("viewBox", "0 0 1 1");
				$("use").setAttributeNS(XLINK, "xlink:href", "#bar"); $("use").removeAttribute("href") })`,
			want: "svg@viewBox=0 0 24 24 use@xlink:href=null use@href=#dot",
		},
		{
			name:   "what changed as it moved",
			script: `return told(document.body, () => $("two").append($("icon")))`,
			want:   "DIV:+:-svg:<> DIV:+svg:-:<>",
		},
		{
			name: "a style and a title of SVG",
			script: `$("two").innerHTML = "<svg><title>name</title><style>p { width: 9px }</style></svg><p>a</p>";
				const [title, style] = $("two").firstChild.children; return [title.namespaceURI === SVG,
				style.namespaceURI === SVG, document.title].join("|")`,
			want: "true|true|",
		},
		{
			name: "a style of SVG counts for the page",
			script: `$("two").innerHTML = "<svg><style>p { width: 9px }</style></svg><p>a</p>";
				return getComputedStyle($("two").lastChild).width`,
			want:  "9px",
			today: "800px",
			why:   "a style in an svg is read for its picture alone",
		},
	})
}
