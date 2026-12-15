//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"
)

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

func TestAnElementMetBeforeItsDefinitionIsUpgradedByIt(t *testing.T) {
	s := run(t, `<!DOCTYPE html><body><turbo-frame id="early"></turbo-frame>
		<div id="box"><turbo-frame></turbo-frame></div>`)
	s.eval(`var early = document.getElementById("early"), loose = document.createElement("turbo-frame");
		var plain = early instanceof HTMLElement && !("delegate" in early);
		var seen = [];
		customElements.whenDefined("turbo-frame").then((c) => seen.push(c === customElements.get("turbo-frame")));
		` + defining + `
		var Built = Frame;`)
	got := s.eval(`[plain, early instanceof Built, early.delegate.built, early === document.getElementById("early"),
		document.querySelector("#box turbo-frame") instanceof Built, loose instanceof Built].join("|")`)
	if want := "true|true|1|true|true|false"; got != want {
		t.Errorf("in the page: got %q, want %q", got, want)
	}
	s.frames("whenDefined resolved", func() bool { return s.eval(`seen.join()`) == "true" })
	got = s.eval(`(() => { customElements.upgrade(loose); const twice = loose.delegate.built;
		customElements.upgrade(loose); return [loose instanceof Built, twice, loose.delegate.built].join("|") })()`)
	if want := "true|1|1"; got != want {
		t.Errorf("upgraded by hand: got %q, want %q", got, want)
	}
}

func TestAnElementWhoseConstructorThrewIsLeftAsItIs(t *testing.T) {
	s := run(t, `<!DOCTYPE html><body><x-broken id="b"></x-broken>`)
	got := s.eval(`(() => { const b = document.getElementById("b"); let runs = 0;
		customElements.define("x-broken", class extends HTMLElement {
			constructor() { runs++; super(); throw new Error("no"); } });
		customElements.upgrade(b); return [runs, b.localName].join("|") })()`)
	if want := "1|x-broken"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if !strings.Contains(s.said(), "no") {
		t.Errorf("the console says %q, not the constructor's error", s.said())
	}
}

const telling = `var told = [];
	class Told extends HTMLElement {
		static observedAttributes = ["state"];
		constructor() { super(); told.push("built " + this.id); }
		connectedCallback() { told.push("connected " + this.id); }
		disconnectedCallback() { told.push("disconnected " + this.id); }
		attributeChangedCallback(name, was, is, space) { told.push([name, was, is, space].join(" ")); }
	}`

func TestAnElementOfAPagesOwnIsToldOfWhatBefallsIt(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{"one in the page when it is defined", telling + `
			customElements.define("x-told", Told); told.join(",")`,
			"built a,state  on ,connected a"},
		{"one put in the page and taken out", telling + `customElements.define("x-told", Told); told.length = 0;
			(() => { const e = document.createElement("x-told"); e.id = "b"; document.body.append(e); e.remove();
			return told.join(",") })()`,
			"built ,connected b,disconnected b"},
		{"one written in by innerHTML, then wiped by textContent", telling + `customElements.define("x-told", Told);
			told.length = 0; const box = document.getElementById("box");
			box.innerHTML = '<x-told id="c" state="up"></x-told>'; box.textContent = ""; told.join(",")`,
			"built c,state  up ,connected c,disconnected c"},
		{"what it observes of its attributes", telling + `customElements.define("x-told", Told); told.length = 0;
			(() => { const e = document.getElementById("a"); e.setAttribute("state", "down"); e.setAttribute("other", "1");
			e.removeAttribute("state"); return told.join(",") })()`,
			"state on down ,state down  "},
		{"one out of the page hears nothing of its place", telling + `customElements.define("x-told", Told);
			told.length = 0; (() => { const e = document.createElement("x-told"); const d = document.createElement("div");
			d.append(e); d.remove(); return told.join(",") })()`,
			"built "},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, `<!DOCTYPE html><body><x-told id="a" state="on"></x-told><div id="box"></div>`)
			if got := s.eval(c.script); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
