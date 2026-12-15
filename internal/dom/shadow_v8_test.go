//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestAShadowRootIsKeptForTheScriptsOfItsHost(t *testing.T) {
	s := run(t, `<!DOCTYPE html><body><div id="open"><p>light</p></div><div id="closed"></div><img id="img">`)
	for _, c := range []struct{ name, script, want string }{
		{"an open one", `(() => { const host = document.getElementById("open");
			const root = host.attachShadow({ mode: "open" });
			root.innerHTML = '<span id="in">shadow</span>';
			return [root instanceof ShadowRoot, root instanceof DocumentFragment, root.mode, root.host === host,
			host.shadowRoot === root, root.innerHTML, root.querySelector("#in").textContent, root.childNodes.length,
			root.firstChild.getRootNode() === root, document.getElementById("in"), host.textContent].join("|") })()`,
			`true|true|open|true|true|<span id="in">shadow</span>|shadow|1|true||light`},
		{"a closed one", `(() => { const host = document.getElementById("closed");
			const root = host.attachShadow({ mode: "closed" }); root.append("hidden");
			return [root.mode, host.shadowRoot, root.textContent].join("|") })()`,
			"closed||hidden"},
		{"what may have one, once", `(() => {
			const thrown = (fn) => { try { fn(); return "none" } catch (e) { return e.name } };
			const once = document.createElement("section"); once.attachShadow({ mode: "open" });
			return [thrown(() => document.getElementById("img").attachShadow({ mode: "open" })),
			thrown(() => once.attachShadow({ mode: "open" })), thrown(() => document.createElement("div").attachShadow({})),
			thrown(() => document.createElement("my-card").attachShadow({ mode: "open" })),
			thrown(() => new ShadowRoot())].join("|") })()`,
			"NotSupportedError|NotSupportedError|TypeError|none|TypeError"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := s.eval(c.script); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
