//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestAPagesMarkupGivesItsHostsShadowRoots(t *testing.T) {
	s := run(t, `<!DOCTYPE html><body><div id="host"><template shadowrootmode="open" shadowrootdelegatesfocus><p
		id="in">in</p><section><template shadowrootmode="closed">deep</template></section></template>child</div>
		<div id="twice"><template shadowrootmode="open">one</template><template shadowrootmode="open">two</template></div>
		<div id="wrong"><template shadowrootmode="ajar">no</template></div>
		<div id="plain"><template>no</template></div>
		<button id="button"><template shadowrootmode="open">no</template></button>
		<script>
			const $ = (id) => document.getElementById(id);
			const first = $("host").shadowRoot ? "seen by the first script" : "not there";
		</script>`)
	for _, c := range []struct{ name, script, want string }{
		{"before any script", `first`, "seen by the first script"},
		{"its content", `$("host").shadowRoot.querySelector("#in").textContent + "|" + $("host").innerHTML`, "in|child"},
		{"its options", `[$("host").shadowRoot.mode, $("host").shadowRoot.delegatesFocus].join("|")`, "open|true"},
		{"one within, closed", `(() => { const section = $("host").shadowRoot.querySelector("section");
			return [section.shadowRoot, section.innerHTML].join("|") })()`, "|"},
		{"the first of two", `$("twice").shadowRoot.textContent + "|" + $("twice").childElementCount`, "one|1"},
		{"an unknown mode", `[$("wrong").shadowRoot, $("wrong").firstChild.shadowRootMode].join("|")`, "|"},
		{"a template of the usual kind", `$("plain").shadowRoot + $("plain").innerHTML`, "null<template>no</template>"},
		{"an element that has none", `$("button").shadowRoot + $("button").firstChild.shadowRootMode`, "nullopen"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := s.eval(c.script); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestAClassFindsTheRootTheMarkupGaveItsElement(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{"in its constructor", `customElements.define("x-card", class extends HTMLElement {
			constructor() { super(); said = this.shadowRoot.textContent; } })`, "written"},
		{"attached again, emptied, once", `customElements.define("x-card", class extends HTMLElement {
			constructor() { super(); const root = this.shadowRoot; const again = this.attachShadow({ mode: "open" });
				said = [again === root, again.childNodes.length].join(" ");
				try { this.attachShadow({ mode: "open" }) } catch (e) { said += " " + e.name } } })`,
			"true 0 NotSupportedError"},
		{"not in another mode", `customElements.define("x-card", class extends HTMLElement {
			constructor() { super(); try { this.attachShadow({ mode: "closed" }) } catch (e) { said = e.name } } })`,
			"NotSupportedError"},
	} {
		markup := `<x-card><template shadowrootmode="open">written</template></x-card>`
		t.Run(c.name+", by the page", func(t *testing.T) {
			s := run(t, `<!DOCTYPE html><body>`+markup+`<script>let said = "nothing"; `+c.script+`</script>`)
			if got := s.eval(`said`); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
		t.Run(c.name+", by a script", func(t *testing.T) {
			s := run(t, `<!DOCTYPE html><body><script>let said = "nothing"; `+c.script+`;
				document.body.setHTMLUnsafe('`+markup+`')</script>`)
			if got := s.eval(`said`); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestWhichWaysOfWritingMarkupGiveShadowRoots(t *testing.T) {
	const page = `<!DOCTYPE html><body><div id="to"></div><script>
		const to = document.getElementById("to");
		const markup = '<p><template shadowrootmode="open">in</template></p>';
		const rootIn = (node) => { const root = node.querySelector("p").shadowRoot; return root && root.textContent };
	</script>`
	for _, c := range []struct{ name, script, want string }{
		{"innerHTML does not", `to.innerHTML = markup; return String(rootIn(to))`, "null"},
		{"setHTMLUnsafe does", `to.setHTMLUnsafe(markup); return rootIn(to)`, "in"},
		{"for a shadow root too", `const root = to.attachShadow({ mode: "open" }); root.setHTMLUnsafe(markup);
			return rootIn(root)`, "in"},
		{"but not for the element written in", `to.setHTMLUnsafe('<template shadowrootmode="open">in</template>');
			return to.shadowRoot + "|" + to.childElementCount`, "null|1"},
		{"a document of a parser does not", `return String(rootIn(new DOMParser().parseFromString(markup, "text/html")))`,
			"null"},
		{"parseHTMLUnsafe does", `return rootIn(Document.parseHTMLUnsafe(markup))`, "in"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := run(t, page).eval(`(() => { ` + c.script + ` })()`); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
