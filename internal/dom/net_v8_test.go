//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

// The tests of net…_v8_test.go hold what a page's scripts see and what is drawn where light keeps
// a tree of its own beside ember's (lantervale/ember#1656): they pass on two trees and on one.
// What each wants is the standard's answer, never what light gave as it was written.

// netCase is a script and what the standard has it give.
type netCase struct {
	name string
	// script is the body of a function.
	script string
	want   string
	// why says why light gives another answer, today, and is "" where it gives what is wanted.
	today, why string
}

// netTools are what the scripts of these tests share.
const netTools = `<script>
	const $ = (id) => document.getElementById(id);
	const nameOf = (node) => (node === window ? "window" : node === document ? "document" :
		node instanceof ShadowRoot ? "root" : node === null ? "none" : node.id || node.localName || node.data);
	const names = (nodes) => Array.from(nodes, nameOf).join(" ");
	const kinds = (node) => Array.from(node.childNodes, (child) => child.nodeName).join();
	const SVG = "http://www.w3.org/2000/svg", XLINK = "http://www.w3.org/1999/xlink";
	const make = (tag, attributes = {}, ...children) => {
		const made = document.createElementNS(SVG, tag);
		for (const name in attributes) made.setAttribute(name, attributes[name]);
		made.append(...children);
		return made;
	};
	const everything = { childList: true, subtree: true, attributeOldValue: true, characterDataOldValue: true };
	const told = (watched, run) => {
		const observer = new MutationObserver(() => {});
		observer.observe(watched, everything);
		run();
		return observer.takeRecords().map(tell).join(" ");
	};
	const tell = (record) => {
		const target = record.target.nodeName;
		if (record.type === "characterData") return target + "~" + record.oldValue;
		if (record.type === "attributes") {
			const space = record.attributeNamespace ? record.attributeNamespace.slice(-5) + ":" : "";
			return target + "@" + space + record.attributeName + "=" + record.oldValue;
		}
		const list = (nodes) => Array.from(nodes, (node) => node.nodeName).join();
		const beside = (node) => (node ? node.nodeName : "");
		return target + ":+" + list(record.addedNodes) + ":-" + list(record.removedNodes) + ":" +
			beside(record.previousSibling) + "<>" + beside(record.nextSibling);
	};
</script>`

// holdNet runs each case on a page of its own.
func holdNet(t *testing.T, page string, cases []netCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, page)
			c.check(t, s.eval(`(() => { `+c.script+` })()`))
			s.quiet()
		})
	}
}

// check fails for an answer that is neither wanted nor known, and for a known difference that is
// no more.
func (c netCase) check(t *testing.T, got string) {
	t.Helper()
	switch {
	case c.why == "" && got != c.want:
		t.Errorf("\n got %q\nwant %q", got, c.want)
	case c.why == "":
	case got == c.want:
		t.Errorf("light gives %q as it should: take its known difference off", got)
	case got != c.today:
		t.Errorf("\n  got %q\n want %q\nknown %q: %s", got, c.want, c.today, c.why)
	default:
		t.Logf("known: %q for %q: %s", got, c.want, c.why)
	}
}
