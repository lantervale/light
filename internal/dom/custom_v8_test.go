//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

const defining = `const thrown = (fn) => { try { fn(); return "none" } catch (e) { return e.name } };
	class Frame extends HTMLElement {
		constructor() { super(); this.delegate = { built: (this.delegate ? this.delegate.built : 0) + 1 }; }
	}
	customElements.define("turbo-frame", Frame);`

func TestAnElementOfAPagesOwnIsBuiltByItsClass(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{"createElement builds it", defining + `(() => { const f = document.createElement("turbo-frame");
			return [f instanceof Frame, f instanceof HTMLElement, f.delegate.built, f.localName, f.isConnected,
			Object.getPrototypeOf(f.delegate) === Object.prototype].join("|") })()`,
			"true|true|1|turbo-frame|false|true"},
		{"new builds one", defining + `(() => { const f = new Frame();
			return [f instanceof Frame, f.delegate.built, f.localName, f.ownerDocument === document,
			document.createElement("turbo-frame") !== f].join("|") })()`,
			"true|1|turbo-frame|true|true"},
		{"one of the markup is built when a script first meets it", defining + `(() => {
			const f = document.getElementById("parsed");
			return [f instanceof Frame, f.delegate.built, f === document.querySelector("turbo-frame")].join("|") })()`,
			"true|1|true"},
		{"HTMLElement alone builds nothing", defining + `(() => { class Button extends HTMLElement {}
			customElements.define("fancy-button", Button, { extends: "button" });
			return [thrown(() => new HTMLElement()), thrown(() => new (class extends HTMLElement {})()),
			thrown(() => new Button())].join("|") })()`,
			"TypeError|TypeError|TypeError"},
		{"what its constructor throws reaches createElement", `class Broken extends HTMLElement {
			constructor() { super(); throw new RangeError("no"); } }
			customElements.define("x-broken", Broken);
			(() => { try { document.createElement("x-broken"); return "none" } catch (e) { return e.name } })()`,
			"RangeError"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, `<!DOCTYPE html><body><turbo-frame id="parsed"></turbo-frame><p>after`)
			if got := s.eval(c.script); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestADefinitionIsCheckedAndKept(t *testing.T) {
	s := run(t, `<!DOCTYPE html><body>`)
	got := s.eval(defining + `[
		thrown(() => customElements.define("turbo-frame", class extends HTMLElement {})),
		thrown(() => customElements.define("other-frame", Frame)),
		thrown(() => customElements.define("frame", class extends HTMLElement {})),
		thrown(() => customElements.define("Upper-case", class extends HTMLElement {})),
		thrown(() => customElements.define("font-face", class extends HTMLElement {})),
		thrown(() => customElements.define("x-arrow", () => {})),
		customElements.get("turbo-frame") === Frame, customElements.get("x-none"), customElements.getName(Frame),
		customElements instanceof CustomElementRegistry].join("|")`)
	want := "NotSupportedError|NotSupportedError|SyntaxError|SyntaxError|SyntaxError|TypeError|true||turbo-frame|true"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
