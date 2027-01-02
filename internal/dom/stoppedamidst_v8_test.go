//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
)

// TestAScriptStoppedAmidstLightsOwnWorkLeavesItWhole has a page's function that never ends called by light in the
// midst of something, which the stop leaves as it stands. Then the page does the same again.
func TestAScriptStoppedAmidstLightsOwnWorkLeavesItWhole(t *testing.T) {
	const (
		loops   = `const forever = () => { for (;;) {} };`
		element = `const named = (name, parts) => {
			const made = class extends HTMLElement {};
			Object.assign(made.prototype, parts);
			customElements.define(name, made);
			return made;
		};
		const filled = (markup) => document.createRange().createContextualFragment(markup);`
	)
	for name, c := range map[string]struct {
		page, stops, again, want string
	}{
		"nodes put in together are told to observers": {
			stops: `named("x-loops", { connectedCallback: forever });
				document.body.append(filled("<x-loops></x-loops><p></p>"));`,
			again: `const observer = new MutationObserver(() => {});
				observer.observe(document.body, { childList: true });
				document.body.append(filled("<p></p><p></p>"));
				return observer.takeRecords().map((record) => record.addedNodes.length).join();`,
			want: "2",
		},
		"a script put in by a script runs": {
			stops: `named("x-loops", { connectedCallback: forever });
				document.body.append(filled("<x-loops></x-loops><p></p>"));`,
			again: `const script = document.createElement("script");
				script.textContent = "window.ran = true";
				document.body.append(script);
				return String(window.ran);`,
			want: "true",
		},
		"a script put in after an element was moved runs": {
			page: `<div id="to"></div><x-moves id="moves"></x-moves>`,
			stops: `named("x-moves", { disconnectedCallback: forever });
				document.getElementById("to").moveBefore(document.getElementById("moves"), null);`,
			again: `const script = document.createElement("script");
				script.textContent = "window.ran = true";
				document.body.append(script);
				return String(window.ran);`,
			want: "true",
		},
		"an element of the page's own is built as itself": {
			page:  `<x-loops></x-loops>`,
			stops: `customElements.define("x-loops", class extends HTMLElement { constructor() { forever(); super(); } });`,
			again: `const made = named("x-own", {});
				return new made().localName;`,
			want: "x-own",
		},
		"an element is defined": {
			stops: `customElements.define("x-loops", class extends HTMLElement {
					attributeChangedCallback() {}
					static get observedAttributes() { return forever(); }
				});`,
			again: `named("x-own", {});
				return String(customElements.get("x-own") !== undefined);`,
			want: "true",
		},
		"a form is sent": {
			page: `<form id="form"><input name="field" value="a"></form>`,
			stops: `const form = document.getElementById("form");
				form.addEventListener("submit", forever, { once: true });
				form.requestSubmit();`,
			again: `let heard = 0;
				const form = document.getElementById("form");
				form.addEventListener("submit", (event) => { heard++; event.preventDefault(); });
				form.requestSubmit();
				return String(heard);`,
			want: "1",
		},
		"what a form sends is listed": {
			page: `<form id="form"><input name="field" value="a"></form>`,
			stops: `const form = document.getElementById("form");
				form.addEventListener("formdata", forever, { once: true });
				new FormData(form);`,
			again: `return new FormData(document.getElementById("form")).get("field");`,
			want:  "a",
		},
		"no event is under way": {
			stops: `document.body.addEventListener("x", forever);
				document.body.dispatchEvent(new Event("x"));`,
			again: `return String(window.event);`,
			want:  "undefined",
		},
		"a field is found by its name": {
			page:  `<form id="form"><input name="field" value="a"></form>`,
			stops: `const form = document.getElementById("form"); for (;;) form.nothing;`,
			again: `return document.getElementById("form").field.value;`,
			want:  "a",
		},
		"an animation is read as its style now is": {
			page: `<style>@keyframes fade { to { opacity: 0 } }</style><p id="fades" style="animation: fade 100s"></p>`,
			stops: `const moved = document.body.animate({ opacity: [0, 1] }, 100000);
				moved._update = () => { moved._update = () => {}; forever(); };`,
			again: `const fades = document.getElementById("fades");
				const [animation] = fades.getAnimations();
				fades.style.animation = "none";
				return String(animation.currentTime);`,
			want: "null",
		},
		"a walker walks on": {
			page: `<div id="in"><p></p></div>`,
			stops: `let first = true;
				window.walker = document.createTreeWalker(document.getElementById("in"), NodeFilter.SHOW_ELEMENT, () => {
					if (first) { first = false; forever(); }
					return NodeFilter.FILTER_ACCEPT;
				});
				walker.nextNode();`,
			again: `return walker.nextNode().localName;`,
			want:  "p",
		},
		"an iterator walks on": {
			page: `<div id="in"><p></p></div>`,
			stops: `let first = true;
				window.iterator = document.createNodeIterator(document.getElementById("in"), NodeFilter.SHOW_ELEMENT, () => {
					if (first) { first = false; forever(); }
					return NodeFilter.FILTER_ACCEPT;
				});
				iterator.nextNode();`,
			again: `return iterator.nextNode().localName;`,
			want:  "div",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := &scripted{t: t}
			s.start(`<body>`+c.page+`<script>`+loops+element+`</script><script>{`+c.stops+`}</script>`,
				dom.Host{Budget: shortBudget})
			s.frames("it is stopped", func() bool { return strings.Contains(s.said(), "stopped") })

			assert.Equal(t, c.want, s.eval(`(() => {`+c.again+`})()`))
		})
	}
}

// TestADatabaseGoesOnAfterAScriptStoppedInOneOfItsListeners has each listener of a database that may loop do so.
func TestADatabaseGoesOnAfterAScriptStoppedInOneOfItsListeners(t *testing.T) {
	for name, stops := range map[string]string{
		"of an upgrade": `indexedDB.open("other", 1).onupgradeneeded = forever;`,
		"of a request": `indexedDB.open("other", 1).onupgradeneeded = ({ target }) => {
				target.result.createObjectStore("s").put(1, "k").onsuccess = forever;
			};`,
		"of a value that is stored": `indexedDB.open("other", 1).onupgradeneeded = ({ target }) => {
				target.result.createObjectStore("s").put({ get looped() { return forever(); } }, "k");
			};`,
		"of a timer":     `setTimeout(forever, 0);`,
		"of its opening": `indexedDB.open("other", 1).onsuccess = forever;`,
	} {
		t.Run(name, func(t *testing.T) {
			s := &scripted{t: t}
			s.start(`<script>const log = [], forever = () => { for (;;) {} };</script><script>`+stops+`</script>`,
				dom.Host{Budget: shortBudget})
			s.frames("it is stopped", func() bool { return strings.Contains(s.said(), "stopped") })

			s.eval(`(() => {
				const keeps = (name) => {
					const asked = indexedDB.open(name, 1);
					asked.onupgradeneeded = () => asked.result.createObjectStore("s").put("kept", "k");
					asked.onerror = () => log.push(name + " " + asked.error.name);
					asked.onsuccess = () => {
						const read = asked.result.transaction("s").objectStore("s").get("k");
						read.onsuccess = () => log.push(name + " " + read.result);
					};
				};
				keeps("fresh");
			})(); 0`)
			s.until(`log.length > 0`)

			assert.Equal(t, "fresh kept", s.eval(`log.join()`))
		})
	}
}
