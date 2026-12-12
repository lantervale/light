//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

// A style rule holding rules is a CSSGroupingRule: its cssRules are the
// rules nested in it, their selectorText as CSSOM writes them, relative
// with their &; a run of declarations after one is a CSSNestedDeclarations
// (css/css-nesting/parsing.html, cssom.html, nested-declarations-cssom).
//
//nolint:lll // a script is one line of its table
func TestAStyleRuleHoldsTheRulesNestedInIt(t *testing.T) {
	s := run(t, `<head><style id="own"></style></head><body><div class="a"><div class="b"></div></div>`)
	for _, c := range []struct{ name, script, want string }{
		{"a style rule is a grouping rule", `String(CSSStyleRule.__proto__ === CSSGroupingRule)`, "true"},
		{"a relative selector gets its &", `(ss => { ss.insertRule(".foo { > .bar { color: green; } }"); const r = ss.cssRules[0]; return r.cssRules.length + " " + r.cssRules[0].selectorText + " " + (r.cssRules[0].parentRule === r) })(own.sheet)`, "1 & > .bar true"},
		{"a list, implicit and explicit", `(ss => { ss.insertRule(".foo { + .bar, .foo, > .baz { color: green; } }", 0); return ss.cssRules[0].cssRules[0].selectorText })(own.sheet)`, "& + .bar, & .foo, & > .baz"},
		{"an invalid nested rule is none", `(ss => { ss.insertRule(".foo { &div { color: green; } }", 0); return String(ss.cssRules[0].cssRules.length) })(own.sheet)`, "0"},
		{"the text lines its parts", `(ss => { while (ss.cssRules.length) ss.deleteRule(0); ss.insertRule(".a { color: red; }"); ss.cssRules[0].insertRule("& .b { color: green; }"); ss.cssRules[0].insertRule("& .c { color: blue; }", 1); return ss.cssRules[0].cssText })(own.sheet)`, ".a {\n  color: red;\n  & .b { color: green; }\n  & .c { color: blue; }\n}"},
		{"a nested rule is deleted", `(ss => { ss.cssRules[0].deleteRule(0); return ss.cssRules[0].cssText })(own.sheet)`, ".a {\n  color: red;\n  & .c { color: blue; }\n}"},
		{"a nested rule's selector is set", `(ss => { ss.cssRules[0].cssRules[0].selectorText = "div.c .d &"; return ss.cssRules[0].cssText })(own.sheet)`, ".a {\n  color: red;\n  div.c .d & { color: blue; }\n}"},
		{"a rule among the declarations set is none", `(ss => { ss.cssRules[0].style = "color: olivedrab; &.d { color: peru; }"; return ss.cssRules[0].cssText })(own.sheet)`, ".a {\n  color: olivedrab;\n  div.c .d & { color: blue; }\n}"},
		{"declarations after a nested rule", `(ss => { while (ss.cssRules.length) ss.deleteRule(0); ss.insertRule(".a { & { --x: 1; } --x: 2; }"); const r = ss.cssRules[0]; return r.cssRules.length + " | " + r.cssRules[0].cssText + " | " + r.cssRules[1].cssText + " | " + r.cssRules[1].style.getPropertyValue("--x") })(own.sheet)`, "2 | & { --x: 1; } | --x: 2; | 2"},
		{"an index out of range throws", `(ss => { try { ss.cssRules[0].insertRule("& .e {}", 5) } catch (e) { return e.name } })(own.sheet)`, "IndexSizeError"},
		{"the nested rules apply", `(ss => { while (ss.cssRules.length) ss.deleteRule(0); ss.insertRule(".a { .b { width: 70px; } }"); return getComputedStyle(document.querySelector(".b")).width })(own.sheet)`, "70px"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}
