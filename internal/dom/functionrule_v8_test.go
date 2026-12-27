//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

//nolint:lll // a script is one line of its table
func TestAScriptReadsAnAtFunctionRule(t *testing.T) {
	s := run(t, `<head><style id="own">
			@function --f(--x type(<length> | auto): 10px, --y, --z <color> /* any */) returns type(<length>) {
				--local: 1px;
				color: red;
				--local: 2px !important;
				@supports (width: 1px) { result: 3px; result: 4px !important; }
				result: var(--x, "a;b");
			}
			@function --g\9 h() { }
			#target { --used: --f(5px, 1, red); }
		</style></head><body><p id="target">x</p></body>
		<script>
			const rule = own.sheet.cssRules[0];
			const other = own.sheet.cssRules[1];
			const locals = rule.cssRules[0].style;
			const used = () => getComputedStyle(target).getPropertyValue("--used");
		</script>`)

	reads := []struct{ name, script, want string }{
		{"its kind", `rule instanceof CSSFunctionRule && rule instanceof CSSGroupingRule`, "true"},
		{"its name", `rule.name`, "--f"},
		{"an escaped name", `other.name === "--g\th" && other.cssText`, `@function --g\9 h() { }`},
		{"its parameters", `JSON.stringify(rule.getParameters())`, `[{"name":"--x","type":"<length> | auto","defaultValue":"10px"},{"name":"--y","type":"*"},{"name":"--z","type":"<color>"}]`},
		{"no parameter", `other.getParameters().length`, "0"},
		{"the type it returns", `rule.returnType + " " + other.returnType`, "<length> *"},
		{"what its body holds", `rule.cssRules.map((held) => held.constructor.name).join()`, "CSSFunctionDeclarations,CSSSupportsRule,CSSFunctionDeclarations"},
		{"what a condition in it holds", `rule.cssRules[1].cssRules[0] instanceof CSSFunctionDeclarations && rule.cssRules[1].cssRules[0].style.result`, "3px"},
		{"the declarations it takes", `locals instanceof CSSFunctionDescriptors && locals.cssText`, "--local: 1px;"},
		{"a descriptor by its place", `locals[0] + " " + locals.item(1) + "." + [...locals].length + (1 in locals)`, "--local .1false"},
		{"a mark inside a string", `rule.cssRules[2].style.result`, `var(--x, "a;b")`},
		{"none of it a nested run", `rule.cssRules[0] instanceof CSSNestedDeclarations`, "false"},
	}
	for _, c := range reads {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}

	writes := []struct{ name, script, want string }{
		{"a value", `locals.setProperty("--local", "7px"); locals.getPropertyValue("--local")`, "7px"},
		{"a name it does not take", `locals.setProperty("color", "red"); locals.length`, "1"},
		{"an important value", `locals.setProperty("--local", "8px", "important"); locals.getPropertyValue("--local")`, "7px"},
		{"a value holding more declarations", `locals.setProperty("--local", "9px; --more: 1px"); locals.cssText`, "--local: 7px;"},
		{"the whole text", `locals.cssText = "--local: 1px; color: red; result: 3px"; locals.cssText`, "--local: 1px; result: 3px;"},
		{"a descriptor taken out", `locals.removeProperty("result") + " " + locals.cssText`, "3px --local: 1px;"},
		{"the same rule after it", `own.sheet.cssRules[0] === rule && rule.cssRules[0].style === locals`, "true"},
		{"the result the page uses", `rule.cssRules[2].style.result = "6px"; used()`, "6px"},
		{"a run put in", `rule.insertRule("result: 9px;", rule.cssRules.length); used()`, "9px"},
		{"a run it does not take", `(() => { try { rule.insertRule("color: red;", 0); return "taken"; } catch (error) { return error.name; } })()`, "SyntaxError"},
	}
	for _, c := range writes {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}
