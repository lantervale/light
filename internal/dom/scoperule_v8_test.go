//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAScopeRuleIsReadByScripts has the answers of Chrome 159.
func TestAScopeRuleIsReadByScripts(t *testing.T) {
	const scope = "@scope (.a) to (.x) { p { z-index: 3 } :scope { z-index: 4 } }"
	const limits = `const [scope] = rules; return [scope.start, scope.end].join("|")`
	for name, c := range map[string]struct{ sheet, script, want string }{
		"what it is": {
			scope,
			`const [scope] = rules;
			return [scope instanceof CSSScopeRule, scope instanceof CSSGroupingRule, String(scope), scope.type].join()`,
			"true,true,[object CSSScopeRule],0",
		},
		"its limits":             {scope, limits, ".a|.x"},
		"written closely":        {"@scope ( .a ,.b>p ) to ( > .x ) { p {} }", limits, ".a, .b > p|> .x"},
		"brackets in its limits": {"@scope (:is(.a, .b)) to ([id=')']) { p {} }", limits, `:is(.a, .b)|[id=")"]`},
		"an escaped name":        {`@scope (\28 x, .a\)b) to (.c\,d) { p {} }`, limits, `\(x, .a\)b|.c\,d`},
		"comments":               {"@scope (.a/* ) */) to /* ( */ (.x) { p {} }", limits, ".a|.x"},
		"in a style rule, relative": {
			".b { @scope (.a, > p) to (.x) { p {} } }",
			`const [scope] = rules[0].cssRules; return [scope.start, scope.end].join("|")`,
			"& .a, & > p|.x",
		},
		"without an end":    {"@scope (.a) { p {} }", `return rules[0].start + rules[0].end`, ".anull"},
		"with an end alone": {"@scope to (.x) { p {} }", `return rules[0].start + rules[0].end`, "null.x"},
		"without either":    {"@scope { p {} }", `return rules[0].start + "" + rules[0].end`, "nullnull"},
		"its text": {
			scope,
			`return rules[0].cssText.replaceAll("\n", "/")`,
			"@scope (.a) to (.x) {/  p { z-index: 3; }/  :scope { z-index: 4; }/}",
		},
		"its rules": {
			scope,
			`const [scope] = rules, [inner] = scope.cssRules;
			return [scope.cssRules.length, inner.selectorText, inner.parentRule === scope].join()`,
			"2,p,true",
		},
		"a rule put in": {
			scope,
			`rules[0].insertRule("p { z-index: 9 }", 2);
			return rules[0].cssRules.length + looks()`,
			"3 4/9",
		},
		"a rule taken out": {scope, `rules[0].deleteRule(0); return rules[0].cssRules.length + looks()`, "1 4/auto"},
		"a rule changed":   {scope, `rules[0].cssRules[0].style.zIndex = "7"; return looks()`, " 4/7"},
		"a rule's selector": {
			scope,
			`rules[0].cssRules[0].selectorText = "> p";
			return rules[0].cssRules[0].selectorText + looks()`,
			"> p 4/3",
		},
		"declarations of its own": {
			"@scope (.a) { z-index: 5; p { z-index: 6 } }",
			`return rules[0].cssRules[0].constructor.name + looks()`,
			"CSSNestedDeclarations 5/6",
		},
		"in a style rule": {
			".a { @scope (& > p) { :scope { z-index: 8 } } }",
			`return rules[0].cssRules[0].start + looks()`,
			"& > p auto/8",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<style id="sheet">`+c.sheet+`</style><div class="a"><p><b class="x"></b></p></div>`)

			got := s.eval(`(() => {
				const rules = document.getElementById("sheet").sheet.cssRules;
				const depth = (selector) => getComputedStyle(document.querySelector(selector)).zIndex;
				const looks = () => " " + depth(".a") + "/" + depth("p");
				` + c.script + `
			})()`)

			assert.Equal(t, c.want, got)
			s.quiet()
		})
	}
}
