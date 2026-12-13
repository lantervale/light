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
		{"a run between nested rules is written", `(ss => { ss.insertRule(".a { color: red; & .b { color: green; } z-index: 3; & .c { color: blue; } }"); const t = ss.cssRules[0].cssText; ss.deleteRule(0); return JSON.stringify(t) })(own.sheet)`, `".a {\n  color: red;\n  & .b { color: green; }\n  z-index: 3;\n  & .c { color: blue; }\n}"`},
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
		{"a nested rule light drops throws", `(ss => { try { ss.cssRules[0].insertRule("% {}"); return "no throw" } catch (e) { return e.name + " " + ss.cssRules[0].cssRules.length } })(own.sheet)`, "SyntaxError 2"},
		{"the sheet reset reads its rules again", `(ss => { own.textContent = ".a { color: red; & .b { color: green; } & .c { color: blue; } }"; const r = own.sheet.cssRules[0]; return r.cssRules.length + " " + r.cssRules[1].cssText })(own.sheet)`, "2 & .c { color: blue; }"},
		{"declarations are inserted as a rule of their own", `(ss => { try { ss.cssRules[0].insertRule("z-index: 3;", 1) } catch (e) { return e.name } const r = ss.cssRules[0]; return r.cssRules.length + " " + (r.cssRules[1] instanceof CSSNestedDeclarations) + " " + r.cssRules[1].cssText })(own.sheet)`, "3 true z-index: 3;"},
		{"an emptied run leaves the text", `(ss => { ss.cssRules[0].cssRules[1].style = ""; return ss.cssRules[0].cssText })(own.sheet)`, ".a {\n  color: red;\n  & .b { color: green; }\n  & .c { color: blue; }\n}"},
		{"a group rule nested holds runs too", `(ss => { while (ss.cssRules.length) ss.deleteRule(0); ss.insertRule(".a { @media (width > 1px) { --x: 1; --y: 1; .b { } --z: 1; } --w: 1; }"); const m = ss.cssRules[0].cssRules[0]; return ss.cssRules[0].cssRules.length + " " + m.cssRules.length + " " + m.cssRules[0].cssText + " | " + m.cssRules[1].cssText + " | " + ss.cssRules[0].cssRules[1].cssText })(own.sheet)`, "2 3 --x: 1; --y: 1; | & .b { } | --w: 1;"},
		{"a group rule's children keep their objects and take the text", `(ss => { const m = ss.cssRules[0].cssRules[0]; const first = m.cssRules[0]; for (const c of m.cssRules) c.style = ""; return (m.cssRules[0] === first) + " " + m.cssText })(own.sheet)`, "true @media (width > 1px) {\n  & .b { }\n}"},
		{"declarations in a top-level group rule throw", `(ss => { ss.insertRule("@media screen { .x { color: red; } }", 0); try { ss.cssRules[0].insertRule("width: 1px;"); return "no throw" } catch (e) { return e.name } })(own.sheet)`, "SyntaxError"},
		{"a run inserted first stays a rule of its own", `(ss => { while (ss.cssRules.length) ss.deleteRule(0); ss.insertRule("div { z-index: 1; &.test { color: red; } }"); const r = ss.cssRules[0]; r.insertRule("z-index: 3;"); return r.cssRules.length + " " + (r.cssRules[0] instanceof CSSNestedDeclarations) + " " + r.cssRules[0].cssText })(own.sheet)`, "2 true z-index: 3;"},
		{"a run of no valid declaration throws", `(ss => { try { ss.cssRules[0].insertRule("nothing-to-insert: 2;"); return "no throw" } catch (e) { return e.name + " " + ss.cssRules[0].cssRules.length } })(own.sheet)`, "SyntaxError 2"},
		{"a run inserted in an empty rule", `(ss => { while (ss.cssRules.length) ss.deleteRule(0); ss.insertRule(".a {}"); const r = ss.cssRules[0]; r.insertRule("\n  width: 100px;\n  height: 200px;\n"); return r.cssRules.length + " " + r.cssRules[0].cssText })(own.sheet)`, "1 width: 100px; height: 200px;"},
		{"the nested rules apply", `(ss => { while (ss.cssRules.length) ss.deleteRule(0); ss.insertRule(".a { .b { width: 70px; } }"); return getComputedStyle(document.querySelector(".b")).width })(own.sheet)`, "70px"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}
