//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAFrozenNodeWorksAsAnyOther has a page freeze a node, as a library that keeps states does with
// all it is given, and then use it. The answers are Chrome 159's, and those of a node left alone.
func TestAFrozenNodeWorksAsAnyOther(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"its parent": {`return node.parentNode.id + node.parentElement.id`, "boxbox"},
		"its owner":  {`return node.ownerDocument === document`, "true"},
		"its children": {
			`return node.childNodes.length + node.firstChild.nodeName + (node.childNodes === node.childNodes)`,
			"2#texttrue",
		},
		"its neighbour": {`return node.nextSibling.nodeName`, "I"},
		"an event": {
			`node.dispatchEvent(new Event("told", {bubbles: true}));
			return heard.join()`,
			"node,box",
		},
		"a click": {`node.click(); return heard.join()`, "node,box"},
		"taken out and put": {
			`node.remove();
			const out = node.parentNode; box.append(node); return out + node.parentNode.id`,
			"nullbox",
		},
		"moved": {
			`const to = document.createElement("div");
			to.append(node); return (node.parentNode === to) + "" + node.isConnected`,
			"truefalse",
		},
		"given a child": {
			`const child = document.createElement("u");
			node.append(child); return (child.parentNode === node) + node.lastChild.nodeName`,
			"trueU",
		},
		"adopted": {
			`const other = document.implementation.createHTMLDocument("");
			other.adoptNode(node); const there = node.ownerDocument === other;
			document.adoptNode(node); return there + "" + (node.ownerDocument === document)`,
			"truetrue",
		},
		"its look and its classes": {
			`node.style.width = "3px"; node.classList.add("a"); return node.getAttribute("style") + node.className`,
			"width: 3px;a",
		},
		"the box emptied": {`box.textContent = ""; return node.parentNode + "" + box.childNodes.length`, "null0"},
		"marked by the page": {
			`"use strict"; try { node.mark = 1 } catch (error) { return error.name } return "marked"`,
			"TypeError",
		},
	} {
		for _, asked := range []string{"", "node.parentNode; node.ownerDocument; node.childNodes;"} {
			for _, way := range []string{"freeze", "seal", "preventExtensions"} {
				t.Run(name+" "+way, func(t *testing.T) {
					s := run(t, `<div id="box"><p id="node">one<b>two</b></p><i></i></div>`)

					got := s.eval(`(() => {
						const box = document.getElementById("box"), node = document.getElementById("node");
						const heard = [];
						for (const type of ["told", "click"]) {
							for (const at of [node, box]) at.addEventListener(type, () => heard.push(at.id));
						}
						` + asked + `
						Object.` + way + `(node);
						return String((() => { ` + c.script + ` })());
					})()`)

					assert.Equal(t, c.want, got)
				})
			}
		}
	}
}

// TestWhatElseAPageFreezes has nodes of other kinds, as Chrome 159 answers for them.
func TestWhatElseAPageFreezes(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"a text": {
			`const text = document.createTextNode("ab"); Object.freeze(text); box.replaceChildren(text);
			text.data = "cd"; const rest = text.splitText(1);
			return text.parentNode.id + box.textContent + (rest.parentNode === box) + box.childNodes.length`,
			"boxcdtrue2",
		},
		"a fragment": {
			`const all = document.createDocumentFragment();
			Object.freeze(all); all.append("a", document.createElement("i"));
			box.replaceChildren(all); return all.childNodes.length + box.innerHTML`,
			"0a<i></i>",
		},
		"the document": {
			`Object.preventExtensions(document);
			const node = document.createElement("p"); document.body.append(node);
			return (node.ownerDocument === document) + document.body.lastChild.nodeName + document.implementation`,
			"trueP[object DOMImplementation]",
		},
		"a document of its own": {
			`const other = document.implementation.createHTMLDocument("t"); Object.preventExtensions(other);
			const node = other.createElement("p"); other.body.append(node);
			return other.title + other.body.firstChild.nodeName + (node.ownerDocument === other) + other.contentType`,
			"tPtruetext/html",
		},
		"a shadow root": {
			`const host = document.createElement("div"), root = host.attachShadow({mode: "open"});
			Object.freeze(root);
			box.replaceChildren(host); root.innerHTML = "<slot></slot><b></b>";
			return (root.host === host) + "" + root.childNodes.length + root.lastChild.isConnected`,
			"true2true",
		},
		"an element, by its own class": {
			`const told = [];
			customElements.define("x-own", class extends HTMLElement {
				static observedAttributes = ["k"];
				constructor() { super(); Object.freeze(this); }
				connectedCallback() { told.push("in"); }
				disconnectedCallback() { told.push("out"); }
				attributeChangedCallback(name, was, value) { told.push(name + value); }
			});
			box.innerHTML = "<x-own k=1></x-own>"; const own = box.firstChild;
			own.setAttribute("k", "2"); own.remove(); box.append(own);
			return told.join()`,
			"k1,in,k2,out,in",
		},
		"an element before it has a class": {
			`const told = []; box.innerHTML = "<x-late></x-late>"; const late = box.firstChild; Object.freeze(late);
			customElements.define("x-late", class extends HTMLElement {
				connectedCallback() { told.push("in"); }
				disconnectedCallback() { told.push("out"); }
			});
			late.remove(); return told.join()`,
			"in,out",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<div id="box"></div>`)

			got := s.eval(`(() => { const box = document.getElementById("box"); ` + c.script + ` })()`)

			assert.Equal(t, c.want, got)
			s.quiet()
		})
	}
}
