//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestATextThatIsNoSelectorLeavesTheRule has a rule at the top of a sheet, in a group and in another
// rule given a selector, and then a declaration: what it is called, how many rules stand beside it,
// whether it is the same, and the z-index of a paragraph and of the b in it. The answers are Chrome
// 159's.
func TestATextThatIsNoSelectorLeavesTheRule(t *testing.T) {
	const top, group, nested = ".a { z-index: 1 }", "@media all { .x {} .a { z-index: 1 } .y {} }",
		".a { color: red; .x {} b { z-index: 1 } .y {} }"
	for _, c := range []struct{ sheet, rule, selector, want string }{
		{top, "rules[0]", "b", "b 1 true auto/2"},
		{top, "rules[0]", "b::first-letter", "b::first-letter 1 true auto/auto"},
		{top, "rules[0]", ":nope", ".a 1 true 2/auto"},
		{top, "rules[0]", "", ".a 1 true 2/auto"},
		{top, "rules[0]", "b,", ".a 1 true 2/auto"},
		{top, "rules[0]", "b {", ".a 1 true 2/auto"},
		{top, "rules[0]", "> b", ".a 1 true 2/auto"},
		{top, "rules[0]", "q|b", ".a 1 true 2/auto"},
		{group, "rules[0].cssRules[1]", "b", "b 3 true auto/2"},
		{group, "rules[0].cssRules[1]", ":nope", ".a 3 true 2/auto"},
		{group, "rules[0].cssRules[1]", "> b", ".a 3 true 2/auto"},
		{nested, "rules[0].cssRules[1]", "> b", "& > b 3 true auto/2"},
		{nested, "rules[0].cssRules[1]", ":nope", "& b 3 true auto/2"},
		{nested, "rules[0].cssRules[1]", "b,", "& b 3 true auto/2"},
		{nested, "rules[0].cssRules[1]", "color: red; :is(p)", "& b 3 true auto/2"},
		{nested, "rules[0].cssRules[1]", "@media all", "& b 3 true auto/2"},
		{nested, "rules[0].cssRules[1]", "b } p", "& b 3 true auto/2"},
		{nested, "rules[0].cssRules[1]", "b /* ; */", "& b 3 true auto/2"},
		{top, "rules[0]", "[id='a;b{}']", `[id="a;b{}"] 1 true auto/auto`},
	} {
		s := run(t, `<style id="sheet">`+c.sheet+`</style><p class="a"><b></b></p>`)

		got := s.eval(`((selector) => {
			const rules = document.getElementById("sheet").sheet.cssRules, rule = ` + c.rule + `;
			rule.selectorText = selector;
			rule.style.zIndex = "2";
			const beside = rule.parentRule ? rule.parentRule.cssRules : rules;
			const looks = ["p", "b"].map((name) => getComputedStyle(document.querySelector(name)).zIndex);
			return [rule.selectorText, beside.length, ` + c.rule + ` === rule, looks.join("/")].join(" ");
		})("` + c.selector + `")`)

		assert.Equal(t, c.want, got, "%q for %s", c.selector, c.sheet)
	}
}
