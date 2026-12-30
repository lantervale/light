//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	declaresSVG  = `@namespace svg url("http://www.w3.org/2000/svg");`
	declaresHTML = `@namespace url("http://www.w3.org/1999/xhtml");`
)

// askedOfASheet runs a script on the rules of a page's sheet, over an a of svg and one of HTML.
func askedOfASheet(t *testing.T, sheet, script string) string {
	t.Helper()
	s := run(t, `<style id="sheet">`+sheet+`</style><svg><a id="drawn"></a></svg><a id="linked"></a>`)

	got := s.eval(`(() => {
		const { sheet } = document.getElementById("sheet");
		const rules = sheet.cssRules;
		const depth = (id) => getComputedStyle(document.getElementById(id)).zIndex;
		const looks = () => " " + depth("drawn") + "/" + depth("linked");
		const said = (act) => { try { return act(); } catch (error) { return error.name; } };
		` + script + `
	})()`)

	return got
}

// TestANamespaceRuleIsReadByScripts has the answers of Chrome 159.
func TestANamespaceRuleIsReadByScripts(t *testing.T) {
	const tells = `const [rule] = rules; return [rule.prefix, rule.namespaceURI, rule.cssText].join("|")`
	for name, c := range map[string]struct{ sheet, script, want string }{
		"what it is": {
			declaresSVG,
			`const [rule] = rules;
			return [rule instanceof CSSNamespaceRule, String(rule), rule.type, CSSRule.NAMESPACE_RULE].join()`,
			"true,[object CSSNamespaceRule],10,10",
		},
		"a prefix":     {`@namespace svg "x";`, tells, `svg|x|@namespace svg url("x");`},
		"the default":  {`@namespace url(x);`, tells, `|x|@namespace url("x");`},
		"no namespace": {`@namespace a "";`, tells, `a||@namespace a url("");`},
		"in capitals":  {`@NameSpace  SVG  URL('x') ;`, tells, `SVG|x|@namespace SVG url("x");`},
		"escapes":      {`@namespace \31 a "q\"u\\o";`, tells, `1a|q"u\o|@namespace \31 a url("q\"u\\o");`},
		"comments":     {`@namespace/**/a/**/"x";`, tells, `a|x|@namespace a url("x");`},
		"a script writes to it": {
			`@namespace a "x";`,
			`rules[0].prefix = "b"; rules[0].namespaceURI = "y"; rules[0].cssText = "z"; return rules[0].cssText`,
			`@namespace a url("x");`,
		},
		"in another rule": {`@media all { @namespace a "x"; a {} }`, `return rules[0].cssRules.length`, "1"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, askedOfASheet(t, c.sheet, c.script))
		})
	}
}

// TestARuleStandsWhereItsKindMay has the answers of Chrome 159.
func TestARuleStandsWhereItsKindMay(t *testing.T) {
	const names = `[...rules].map((rule) => rule.constructor.name.slice(3, 6)).join()`
	for name, c := range map[string]struct{ sheet, script, want string }{
		"a namespace into an empty sheet": {"", `sheet.insertRule('@namespace a "x"', 0)`, "0 Nam"},
		"beside another":                  {declaresSVG, `sheet.insertRule('@namespace a "x";', 0)`, "0 Nam,Nam"},
		"beside a style rule":             {"a {}", `sheet.insertRule('@namespace a "x";', 0)`, "InvalidStateError Sty"},
		"beside a layer": {
			"@layer x;", `sheet.insertRule('@namespace a "x";', 1)`, "InvalidStateError Lay",
		},
		"after a layer that opens a sheet": {
			"@layer x;" + declaresSVG, `sheet.insertRule('@namespace a "x";', 2)`, "2 Lay,Nam,Nam",
		},
		"one that is none":                {"a {}", `sheet.insertRule('@namespace a;', 0)`, "SyntaxError Sty"},
		"a namespace taken out":           {declaresSVG, `sheet.deleteRule(0)`, "undefined "},
		"from beside a style rule":        {declaresSVG + "a {}", `sheet.deleteRule(0)`, "InvalidStateError Nam,Sty"},
		"a style rule before a namespace": {declaresSVG, `sheet.insertRule('a {}', 0)`, "HierarchyRequestError Nam"},
		"after it":                        {declaresSVG, `sheet.insertRule('a {}', 1)`, "1 Nam,Sty"},
		"before a layer, then a namespace": {
			"@layer x;" + declaresSVG, `sheet.insertRule('a {}', 0)`, "HierarchyRequestError Lay,Nam",
		},
		"before a layer alone": {"@layer x;", `sheet.insertRule('a {}', 0)`, "0 Sty,Lay"},
		"an import after a style rule": {
			"a {}", `sheet.insertRule('@import "data:text/css,";', 1)`, "HierarchyRequestError Sty",
		},
		"before it": {"a {}", `sheet.insertRule('@import "data:text/css,"', 0)`, "0 Imp,Sty"},
		"a layer between two namespaces": {
			declaresSVG + declaresHTML, `sheet.insertRule('@layer x;', 1)`, "HierarchyRequestError Nam,Nam",
		},
		"before them": {declaresSVG, `sheet.insertRule('@layer x', 0)`, "0 Lay,Nam"},
		"a namespace into a group": {
			"@media all { a {} }", `rules[0].insertRule('@namespace a "x";', 0)`, "HierarchyRequestError Med",
		},
		"an import into a style rule": {
			"a { b {} }", `rules[0].insertRule('@import "data:text/css,";', 0)`, "HierarchyRequestError Sty",
		},
	} {
		t.Run(name, func(t *testing.T) {
			script := `return said(() => ` + c.script + `) + " " + ` + names

			assert.Equal(t, c.want, askedOfASheet(t, c.sheet, script))
		})
	}
}

// TestAScriptsSelectorGoesByTheNamespacesOfItsSheet has the answers of Chrome 159.
func TestAScriptsSelectorGoesByTheNamespacesOfItsSheet(t *testing.T) {
	const selects = `const rule = rules[rules.length - 1];
		rule.selectorText = "svg|a";
		return rule.selectorText + looks()`
	const inserts = `return said(() => sheet.insertRule("svg|a { z-index: 2 }", rules.length)) + looks()`
	const groups = `return said(() => rules[rules.length - 1].insertRule("svg|a { z-index: 3 }", 0)) + looks()`

	for name, c := range map[string]struct{ sheet, script, want string }{
		"a selector":    {declaresSVG + "a { z-index: 1 }", selects, "svg|a 1/auto"},
		"after a layer": {"@layer x;" + declaresSVG + "a { z-index: 1 }", selects, "svg|a 1/auto"},
		"after an import": {
			`@import "data:text/css,";` + declaresSVG + "a { z-index: 1 }", selects, "svg|a 1/auto",
		},
		"of a prefix not declared": {"a { z-index: 1 }", selects, "a 1/1"},
		"a rule":                   {declaresSVG, inserts, "1 2/auto"},
		"a rule, not declared":     {"", inserts, "SyntaxError auto/auto"},
		"a rule in a group":        {declaresSVG + "@media all { b {} }", groups, "0 3/auto"},
		"in a group, not declared": {"@media all { b {} }", groups, "SyntaxError auto/auto"},
		"a name under the default": {declaresHTML, `sheet.insertRule("a { z-index: 4 }", 1); return looks()`, " auto/4"},
		"a selector that is no name": {
			declaresSVG + "a { z-index: 1 }",
			`rules[1].selectorText = ":|div"; return rules[1].selectorText`,
			"a",
		},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, askedOfASheet(t, c.sheet, c.script))
		})
	}
}

// TestAScriptsSelectorMayNameAPartOfChromesControls has the answers of Chrome 159, which takes any
// ::-webkit- name.
func TestAScriptsSelectorMayNameAPartOfChromesControls(t *testing.T) {
	const refused = "SyntaxError u"
	for selector, want := range map[string]string{
		"b::-webkit-search-decoration":    "0 b::-webkit-search-decoration",
		"b::-webkit-slider-thumb":         "0 b::-webkit-slider-thumb",
		"b::-webkit-nope":                 "0 b::-webkit-nope",
		"b::-webkit-nope:hover":           "0 b::-webkit-nope:hover",
		"i::-webkit-nope, :nope":          refused,
		"b::-moz-nope":                    refused,
		"b:-webkit-nope":                  refused,
		"b,":                              refused,
		", b":                             refused,
		"b::nope, b::-webkit-search-nope": refused,
	} {
		t.Run(selector, func(t *testing.T) {
			script := `
				const selector = "` + selector + `";
				const put = () => group.insertRule(selector + " { color: red }", 0);
				const [group, other] = rules;
				other.selectorText = selector;
				return said(put) + " " + other.selectorText;`

			assert.Equal(t, want, askedOfASheet(t, "@media all { p {} } u {}", script))
		})
	}
}

// TestAScriptsRuleMayEndTooSoonAndHaveCommentsAroundIt has the answers of Chrome 159, for a rule put
// into a sheet, into a group and into a style rule.
func TestAScriptsRuleMayEndTooSoonAndHaveCommentsAroundIt(t *testing.T) {
	const (
		red      = "a { color: red; }"
		taken    = red + "|" + red + "|& " + red
		refused  = "SyntaxError|SyntaxError|SyntaxError"
		stopsOne = "SyntaxError|SyntaxError|& " + red
	)
	for rule, want := range map[string]string{
		`a { color: red`:                   taken,
		`a { color: red /* } */`:           taken,
		`a { color: red } /* x`:            taken,
		`/* { */ a { color: red`:           taken,
		`/* x */ a { color: red } /* y */`: taken,
		`a { content: "x\`:                 `a { content: "x"; }|a { content: "x"; }|& a { content: "x"; }`,
		`a { width: calc(1px`:              "a { width: calc(1px); }|a { width: calc(1px); }|& a { width: calc(1px); }",
		`a[b="c`:                           refused,
		`a /* x`:                           refused,
		`/* a`:                             refused,
		`@media all`:                       refused,
		`a { color: red } b {}`:            refused,
		`a { color: red } /* x */ b {}`:    refused,
		`a { color: red } color: blue`:     refused,
		`a { color: red } b`:               stopsOne,
		`a { color: red };`:                stopsOne,
		`a { color: red } }`:               stopsOne,
		`color: red; a {}`:                 refused,
		`/* x */ color: red`:               "SyntaxError|SyntaxError|color: red;",
	} {
		t.Run(rule, func(t *testing.T) {
			script := `
				const put = (holder) => said(() => {
					const at = holder.insertRule(` + strconv.Quote(rule) + `, 0);

					return holder.cssRules[at].cssText;
				});
				const [group, holder] = rules;

				return [put(sheet), put(group), put(holder)].join("|");`

			assert.Equal(t, want, askedOfASheet(t, "@media all { p {} } u { i {} }", script))
		})
	}
}

func TestABraceInACommentOpensNoBlock(t *testing.T) {
	const script = `
		const [group] = rules;
		group.insertRule("a /* { */ { color: red }", 0);

		return group.cssRules[0].style.color;`

	assert.Equal(t, "red", askedOfASheet(t, "@media all { p {} }", script))
}

// TestManyCommentsAroundARuleCostNothing puts in more than a pattern that tries every way to share
// out the blanks between them ends with in the time that a page has.
func TestManyCommentsAroundARuleCostNothing(t *testing.T) {
	const script = `
		const comments = " /* x */ ".repeat(40);
		const [group] = rules;
		group.insertRule(comments + "a { color: red }" + comments, 0);
		sheet.insertRule(comments + "b { color: red }" + comments, 0);
		sheet.insertRule(comments + "@layer c;" + comments, 0);

		return [rules[0].cssText, rules[1].selectorText, rules[2].cssRules[0].selectorText].join(" ");`

	assert.Equal(t, "@layer c; b a", askedOfASheet(t, "@media all { p {} }", script))
}
