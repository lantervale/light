//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// wandering changes the page at random, some steps a task, and asks after
// each what contains what: the answer is held against the place of the two
// nodes, which light works out each time.
const wandering = `<main><section><ul><li>one</li><li>two <b>deep</b></li></ul></section>
	<aside><p>text</p></aside></main>
	<template id="kept"><div><i>kept</i></div></template><script>
	let state = 1;
	const pick = (n) => { state = (state * 48271) % 2147483647; return state % n; };
	const wrong = [];
	const other = new DOMParser().parseFromString("<div><p>other</p></div>", "text/html");
	const held = [document.createElement("div")];
	const everywhere = () => {
		const trees = [document, other, document.getElementById("kept").content, ...held.slice(-6)];
		const nodes = [];
		for (const tree of trees) {
			const walker = document.createTreeWalker(tree);
			for (let node = tree; node; node = walker.nextNode()) nodes.push(node);
		}
		return nodes;
	};
	const asks = (when) => {
		const nodes = everywhere();
		const target = nodes[pick(nodes.length)];
		for (let i = 0; i < 6; i++) {
			const node = pick(4) === 0 && target.parentNode ? target.parentNode : nodes[pick(nodes.length)];
			const place = node.compareDocumentPosition(target);
			const holds = node === target || Boolean(place & Node.DOCUMENT_POSITION_CONTAINED_BY);
			if (node.contains(target) !== holds) wrong.push(when + ": " + node.nodeName + " and " + target.nodeName);
		}
	};
	const changes = [
		(node, into) => into.appendChild(node),
		(node, into) => into.insertBefore(node, into.firstChild),
		(node) => node.remove(),
		(node) => { held.push(node); node.remove(); },
		(node, into) => { into.innerHTML = "<p>new <b>" + pick(9) + "</b></p>"; },
		(node, into) => { into.textContent = "words"; },
		(node, into) => { into.replaceChildren(node); },
		(node) => { held.push(node.cloneNode(true)); },
		(node) => { held.push(document.adoptNode(node)); },
		(node, into) => { into.setAttribute("title", String(pick(9))); },
		(node, into) => { const made = document.createDocumentFragment(); made.append("a", node); into.append(made); },
		(node, into) => { into.outerHTML = "<section><b>out</b></section>"; },
	];
	// unmet puts in markup that no script has met, and meets it a node at a
	// time between the questions about one of its nodes.
	let marks = 0;
	const unmet = (into) => {
		const from = marks;
		const nest = (depth) => depth === 0 ? "end" : "<div n=" + marks++ + ">" + nest(depth - 1) + "</div>" +
			(pick(2) ? "<p n=" + marks++ + ">beside</p>" : "");
		into.innerHTML = nest(4 + pick(4));
		const made = marks - from;
		const at = () => into.querySelector("[n='" + (from + pick(made)) + "']");
		const target = at();
		into.contains(target);
		into.contains(target);
		for (let i = 0; i < 8; i++) {
			const node = pick(3) === 0 ? target.closest("div:not([n='" + (from + pick(made)) + "'])") || into : at();
			const holds = node === target ||
				Boolean(node.compareDocumentPosition(target) & Node.DOCUMENT_POSITION_CONTAINED_BY);
			if (node.contains(target) !== holds) wrong.push("unmet: " + node.outerHTML);
			if (pick(4) === 0) node.setAttribute("title", "asked");
			if (pick(9) === 0 && !node.contains(target)) node.append("moved");
		}
	};
	const step = () => {
		const stays = /^(HTML|HEAD|BODY|SCRIPT|TEMPLATE)$/;
		const nodes = everywhere().filter((n) => n instanceof Element && !stays.test(n.nodeName));
		if (nodes.length < 4) document.body.insertAdjacentHTML("beforeend", "<div><p><b>more</b></p><p></p></div>");
		else {
			const node = nodes[pick(nodes.length)], into = nodes[pick(nodes.length)];
			const kind = pick(changes.length);
			asks("before " + kind);
			try { changes[kind](node, into); } catch (refused) { /* a node is not put in itself */ }
			asks("after " + kind);
			if (into.isConnected) unmet(into);
		}
	};
	new MutationObserver(() => { asks("observer"); if (pick(3) === 0) step(); asks("observer, later"); })
		.observe(document, { childList: true, subtree: true });
	const wander = (seed, steps) => { state = seed; for (let i = 0; i < steps; i++) step(); return wrong.length; };
	</script>`

func TestContainsAgreesWithThePlaceOfTheNodes(t *testing.T) {
	for seed := 1; seed <= 5; seed++ {
		s := run(t, wandering)

		for task := range 60 {
			s.eval(fmt.Sprintf("wander(%d, 12)", seed*7919+task))
			s.rt.Frame()
		}

		assert.Empty(t, s.eval(`wrong.slice(0, 5).join("; ")`), "seed %d", seed)
	}
}
