//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

// TestDefinedHoldsForAnElementOnceItsClassHasBuiltIt holds the answers Chrome 159 gives.
func TestDefinedHoldsForAnElementOnceItsClassHasBuiltIt(t *testing.T) {
	const page = `<!DOCTYPE html>
		<style>
			x-a:not(:defined) {
				width: 1px;
			}

			x-a:defined {
				width: 2px;
			}

			x-a {
				display: block;
			}
		</style>
		<body><x-a id="a"></x-a><x-late id="late"></x-late>`
	const names = `
		const a = document.getElementById("a");
		const defined = (element) => element.matches(":defined");
		const define = (name, more = () => {}) => customElements.define(name, class extends HTMLElement {
			constructor() {
				super();
				more(this);
			}
		});`

	for _, c := range []struct{ name, script, want string }{
		{"before its class", `return [defined(a), getComputedStyle(a).width]`, "false,1px"},
		{"after it", `define("x-a"); return [defined(a), getComputedStyle(a).width]`, "true,2px"},
		{
			"after it, where the width was read before",
			`const was = getComputedStyle(a).width; define("x-a"); return [was, getComputedStyle(a).width]`,
			"1px,2px",
		},
		{"one of no class", `define("x-a"); return defined(document.getElementById("late"))`, "false"},
		{
			"one made before its class, out of the page",
			`const early = document.createElement("x-a"); define("x-a"); return defined(early)`,
			"false",
		},
		{"one made after it", `define("x-a"); return defined(document.createElement("x-a"))`, "true"},
		{"one made by new", `define("x-a"); return defined(new (customElements.get("x-a"))())`, "true"},
		{
			"one made by new is built once",
			`let built = 0;
			define("x-a", () => { built += 1; });
			built = 0;
			const made = new (customElements.get("x-a"))();
			document.body.append(made);
			return built`,
			"1",
		},
		{"a copy", `define("x-a"); return defined(a.cloneNode())`, "true"},
		{
			"one whose class threw",
			`const quiet = (event) => event.preventDefault();
			addEventListener("error", quiet);
			define("x-a", () => { throw new Error("no"); });
			return defined(a)`,
			"false",
		},
		{
			"one in a template",
			`define("x-a");
			const template = document.createElement("template");
			template.innerHTML = "<x-a></x-a>";
			return [
				defined(template.content.firstChild),
				defined(document.importNode(template.content, true).firstChild),
			]`,
			"false,true",
		},
		{"one taken out", `define("x-a"); a.remove(); return defined(a)`, "true"},
		{
			"names that are no page's own",
			`return [
				defined(document.createElementNS("http://www.w3.org/2000/svg", "x-a")),
				defined(document.createElement("font-face")),
				defined(document.createElement("nothing")),
			]`,
			"true,true,true",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, page)

			got := s.eval(`String((() => {` + names + c.script + `})())`)

			if got != c.want {
				t.Errorf("%q, want %q", got, c.want)
			}
		})
	}
}
