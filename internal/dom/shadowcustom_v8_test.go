//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

// customShadowPage has a host, and classes that tell when their elements
// enter and leave the page.
const customShadowPage = `<!DOCTYPE html><body><div id="host"></div><script>
	const told = [];
	const heard = () => told.splice(0).join(" ");
	const teller = (then = () => {}) => class extends HTMLElement {
		constructor() { super(); then(this); }
		connectedCallback() { told.push("+" + (this.id || this.localName)); }
		disconnectedCallback() { told.push("-" + (this.id || this.localName)); }
	};
	const host = document.getElementById("host");
	const attach = (element, markup = "") => {
		const root = element.attachShadow({ mode: "open" });
		root.innerHTML = markup;
		return root;
	};
</script>`

func TestANodeInAShadowTreeIsConnectedByItsHost(t *testing.T) {
	got := run(t, customShadowPage).eval(`(() => {
		const root = attach(host, "<p><b></b></p>"); const inner = root.querySelector("b");
		const nested = attach(root.querySelector("p"), "<i></i>").firstChild;
		const states = () => [root, inner, nested].map((node) => node.isConnected).join(" ");
		const seen = [states(), document.contains(inner), document.contains(root), root.contains(inner)];
		host.remove(); seen.push(states()); return seen.join("|") })()`)
	want := "true true true|false|false|true|false false false"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAHostIsNotPutInItsOwnShadowTree(t *testing.T) {
	s := run(t, `<body><section id="around"><div id="outer"></div></section><p id="free"></p><script>
		const free = document.getElementById("free"), root = outer.attachShadow({ mode: "open" });
		root.innerHTML = "<span></span><div></div>";
		const deep = root.lastChild.attachShadow({ mode: "closed" });
		const put = (into, child) => {
			try { into.append(child); return "let through"; } catch (error) { return error.name; }
		};</script>`)

	for _, refused := range []string{
		"root, outer",
		"root, around",
		"root.firstChild, outer",
		"deep, outer",
		"deep, around",
		"deep, root.lastChild",
	} {
		if got := s.eval(`put(` + refused + `)`); got != "HierarchyRequestError" {
			t.Errorf("put(%s) is %s", refused, got)
		}
	}
	put := s.eval(`put(deep, free) + " " + (free.getRootNode() === deep) + " " + put(root, deep.firstChild)`)
	if put != "let through true let through" {
		t.Errorf("a node of the page put in the shadow trees is %s", put)
	}
	if got := s.eval(`[root.host === outer, outer.isConnected, free.isConnected].join()`); got != "true,true,true" {
		t.Errorf("after it all the host says %s", got)
	}
	s.quiet()
}

func TestCustomElementsLiveInShadowTrees(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{"written in one", `customElements.define("x-in", teller()); attach(host, "<x-in></x-in>"); return heard()`, "+x-in"},
		{"added to one", `customElements.define("x-in", teller()); const root = attach(host);
			root.append(document.createElement("x-in")); return heard()`, "+x-in"},
		{"defined later", `attach(host, "<p><x-in></x-in></p>"); const before = heard();
			customElements.define("x-in", teller()); return before + "|" + heard()`, "|+x-in"},
		{"taken out", `customElements.define("x-in", teller()); const root = attach(host, "<x-in></x-in>"); heard();
			root.firstChild.remove(); return heard()`, "-x-in"},
		{"written over", `customElements.define("x-in", teller()); const root = attach(host, "<x-in></x-in>"); heard();
			root.innerHTML = ""; return heard()`, "-x-in"},
		{"with a host that leaves and comes back", `customElements.define("x-in", teller());
			attach(host, "<x-in></x-in>"); heard();
			host.remove(); const left = heard(); document.body.append(host); return left + "|" + heard()`, "-x-in|+x-in"},
		{"with what holds the host, written over", `customElements.define("x-in", teller());
			attach(host, "<x-in></x-in>"); heard(); document.body.innerHTML = ""; return heard()`, "-x-in"},
		{"in a host out of the page", `customElements.define("x-in", teller()); const away = document.createElement("div");
			attach(away, "<x-in></x-in>"); const before = heard();
			document.body.append(away); return before + "|" + heard()`, "|+x-in"},
		{"one in the tree of another, told once and in order", `customElements.define("x-in", teller());
			customElements.define("x-out", teller((element) => attach(element, "<x-in id=shadow></x-in>")));
			const out = document.createElement("x-out"); out.innerHTML = "<x-in id=child></x-in>";
			document.body.append(out); return heard()`, "+x-out +shadow +child"},
		{"built by the markup", `customElements.define("x-in", teller());
			customElements.define("x-out", teller((element) => attach(element, "<x-in></x-in>")));
			host.innerHTML = "<x-out></x-out>"; return heard()`, "+x-in +x-out"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := run(t, customShadowPage).eval(`(() => { ` + c.script + ` })()`); got != c.want {
				t.Errorf("heard %q, want %q", got, c.want)
			}
		})
	}
}

func TestWhatIsNotDrawnDoesNotOpen(t *testing.T) {
	got := run(t, customShadowPage).eval(`(() => {
		const root = attach(host, "<dialog></dialog><p popover></p>");
		const thrown = (fn) => { try { fn(); return "none" } catch (e) { return e.name } };
		return [thrown(() => root.querySelector("dialog").showModal()),
		thrown(() => root.querySelector("p").showPopover())].join("|") })()`)
	if got != "InvalidStateError|InvalidStateError" {
		t.Errorf("a dialog and a popover of a shadow tree gave %q", got)
	}
}

func TestAControlFindsItsFormInItsOwnTree(t *testing.T) {
	got := run(t, customShadowPage).eval(`(() => {
		document.body.insertAdjacentHTML("beforeend", '<form id="f"></form>');
		const root = attach(host, '<form id="f"></form><input form="f">');
		return [root.querySelector("input").form === root.querySelector("form"),
		root.querySelector("form").elements.length, document.querySelector("form").elements.length].join("|") })()`)
	if got != "true|1|0" {
		t.Errorf("got %q, want true|1|0", got)
	}
}
