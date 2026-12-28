//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

//nolint:lll // a script is one line of its table
func TestTypedOMStyleMapsReadAndWriteDeclarations(t *testing.T) {
	s := run(t, `<head><style>#ruled { width: 10px; --accent: red }</style></head>
		<body style="margin: 0"><div id="box" style="width: 50px; height: auto; transform: translate(10px, 0) rotate(45deg)">box</div>
		<div id="ruled"></div>
		<div id="moved" style="width: 200px; height: 100px; transform: translate(50%, 10%); background-size: 3.14%"></div>
		<div id="anchor" style="anchor-name: --a; width: 50px; height: 50px"></div>
		<div id="placed" style="position: absolute; position-anchor: --a; position-area: bottom; width: 20px"></div>`)
	for _, c := range []struct{ name, script, want string }{
		{"a length read", `(v => v.constructor.name + " " + v)(box.attributeStyleMap.get("width"))`, "CSSUnitValue 50px"},
		{"a keyword read", `(v => v.constructor.name + " " + v.value)(box.attributeStyleMap.get("height"))`, "CSSKeywordValue auto"},
		{"a transform read", `(v => v.constructor.name + " " + v.length + " " + v[1].constructor.name)(box.attributeStyleMap.get("transform"))`, "CSSTransformValue 2 CSSRotate"},
		{"a property not set", `String(box.attributeStyleMap.get("color")) + " " + box.attributeStyleMap.has("color")`, "undefined false"},
		{"what CSS has not", `(() => { try { box.attributeStyleMap.get("lemon") } catch (e) { return e.name } })()`, "TypeError"},
		{"the map is the element's own", `box.attributeStyleMap === box.attributeStyleMap`, "true"},
		{"a length written", `box.attributeStyleMap.set("width", CSS.px(30)); box.style.width`, "30px"},
		{"a negative length is wrapped", `box.attributeStyleMap.set("width", CSS.px(-3)); box.style.width + " " + box.attributeStyleMap.get("width").constructor.name`, "calc(-3px) CSSMathSum"},
		{"a number where a length goes", `(() => { try { box.attributeStyleMap.set("width", CSS.number(0)) } catch (e) { return e.name } })()`, "TypeError"},
		{"a time where a length goes", `(() => { try { box.attributeStyleMap.set("width", CSS.s(1)) } catch (e) { return e.name } })()`, "TypeError"},
		{"a CSS-wide keyword", `box.attributeStyleMap.set("width", new CSSKeywordValue("inherit")); box.style.width`, "inherit"},
		{"a string", `box.attributeStyleMap.set("width", "calc(1px + 2em)"); box.attributeStyleMap.get("width").constructor.name`, "CSSMathSum"},
		{"a var() reference", `box.attributeStyleMap.set("width", new CSSUnparsedValue([new CSSVariableReferenceValue("--w")])); box.attributeStyleMap.get("width").constructor.name`, "CSSUnparsedValue"},
		{"a list where one value goes", `(() => { try { box.attributeStyleMap.set("width", CSS.px(1), CSS.px(2)) } catch (e) { return e.name } })()`, "TypeError"},
		{"a list appended", `box.attributeStyleMap.set("transition-duration", CSS.s(1)); box.attributeStyleMap.append("transition-duration", CSS.ms(2)); box.attributeStyleMap.getAll("transition-duration").join("|")`, "1s|2ms"},
		{"a property deleted", `box.attributeStyleMap.delete("height"); box.style.height === ""`, "true"},
		{"the properties walked", `[...box.attributeStyleMap.keys()].join()`, "width,transform,transition-duration"},
		{"an entry", `(([name, values]) => name + " " + values.length)([...box.attributeStyleMap][0])`, "width 1"},
		{"the size", `box.attributeStyleMap.size`, "3"},
		{"cleared", `box.attributeStyleMap.clear(); box.attributeStyleMap.size + " " + (box.getAttribute("style") || "")`, "0 "},
		{"var() appended", `(() => { try { box.attributeStyleMap.append("transition-duration", "var(--d)") } catch (e) { return e.name } })()`, "TypeError"},
		{"a keyword among values", `(() => { try { box.attributeStyleMap.set("transition-duration", "1s", "inherit") } catch (e) { return e.name } })()`, "TypeError"},
		{"a bare zero length", `CSSStyleValue.parse("width", "0").unit + " " + CSSStyleValue.parse("line-height", "0").unit`, "px number"},
		{"an empty custom property", `(() => { try { CSSStyleValue.parse("--foo", "") } catch (e) { return e.name } })()`, "TypeError"},
		{"a value of another property", `(() => { try { box.attributeStyleMap.set("height", CSSStyleValue.parse("width", "1px 2px")) } catch (e) { return e.name } })()`, "TypeError"},
		{"a computed length", `String(ruled.computedStyleMap().get("width"))`, "10px"},
		{"a computed transform keeps its functions", `(v => v[0].constructor.name + " " + v)(moved.computedStyleMap().get("transform"))`, "CSSTranslate translate(50%, 10%)"},
		{"a computed inset under position-area", `(v => v.constructor.name + " " + v)(placed.computedStyleMap().get("top"))`, "CSSKeywordValue auto"},
		{"a computed background-size of one value", `(v => v.constructor.name + " " + v)(moved.computedStyleMap().get("background-size"))`, "CSSUnitValue 3.14%"},
		{"getComputedStyle still resolves", `getComputedStyle(moved).transform`, "matrix(1, 0, 0, 1, 100, 10)"},
		{"a rule's declarations", `(m => String(m.get("width")) + " " + m.get("--accent").constructor.name)(document.styleSheets[0].cssRules[0].styleMap)`, "10px CSSUnparsedValue"},
		{"a rule written", `document.styleSheets[0].cssRules[0].styleMap.set("width", CSS.px(20)); ruled.getBoundingClientRect().width`, "20"},
		{"a value parsed", `(v => v.constructor.name + " " + v)(CSSStyleValue.parse("width", "calc(1% + 2em)"))`, "CSSMathSum calc(1% + 2em)"},
		{"a value parsed that the property refuses", `(() => { try { CSSStyleValue.parse("width", "red") } catch (e) { return e.name } })()`, "TypeError"},
		{"a list parsed", `CSSStyleValue.parseAll("transition-duration", "1s, 2s").length`, "2"},
		{"a shorthand's CSS-wide keyword", `(v => v.constructor.name + " " + v.value)(CSSStyleValue.parse("margin-block", "inherit"))`, "CSSKeywordValue inherit"},
		{"a colour's name", `[CSSStyleValue.parse("color", "red"), CSSStyleValue.parse("color", "currentcolor"), CSSStyleValue.parse("animation-name", "red")].map(v => v.constructor.name).join()`, "CSSStyleValue,CSSKeywordValue,CSSKeywordValue"},
		{"a value that has no object", `Object.getPrototypeOf(CSSStyleValue.parse("margin", "1px 2px")) === CSSStyleValue.prototype`, "true"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}

// Typed OM has auto alone for a grid line, a number is no value of its own,
// and so for others.
func TestTypedOMHasNoNumberForSomeProperties(t *testing.T) {
	s := run(t, `<p id="i">text</p><script>
		const map = document.getElementById("i").attributeStyleMap;
		const kind = (property, text) => {
			map.set(property, text);
			const value = map.get(property);
			return value.constructor.name + " " + value;
		};
		const refused = (property, value) => {
			try { map.set(property, value); return "taken"; } catch (error) { return error.constructor.name; }
		};
		const again = (property, text) => {
			map.set(property, CSSStyleValue.parse(property, text));
			return String(map.get(property));
		};
	</script>`)

	for _, property := range []string{"grid-row-start", "grid-row-end", "grid-column-start", "grid-column-end"} {
		for expression, want := range map[string]string{
			`kind("` + property + `", "3")`:                            "CSSStyleValue 3",
			`kind("` + property + `", "span 2")`:                       "CSSStyleValue span 2",
			`kind("` + property + `", "auto")`:                         "CSSKeywordValue auto",
			`refused("` + property + `", CSS.number(3))`:               "TypeError",
			`refused("` + property + `", new CSSMathSum(1, 2))`:        "TypeError",
			`refused("` + property + `", new CSSKeywordValue("auto"))`: "taken",
			`again("` + property + `", "3")`:                           "3",
		} {
			assert.Equal(t, want, s.eval(expression), expression)
		}
	}
	for expression, want := range map[string]string{
		`refused("scale", CSS.number(2))`:              "TypeError",
		`kind("scale", "2")`:                           "CSSStyleValue 2",
		`refused("transform-origin", CSS.px(2))`:       "TypeError",
		`refused("mask-size", CSS.percent(2))`:         "TypeError",
		`refused("column-rule-width", CSS.px(2))`:      "taken",
		`kind("column-rule-width", "2px")`:             "CSSStyleValue 2px",
		`refused("border-image-slice", CSS.number(2))`: "taken",
		`kind("order", "3")`:                           "CSSUnitValue 3",
		`kind("vertical-align", "2px")`:                "CSSUnitValue 2px",
	} {
		assert.Equal(t, want, s.eval(expression), expression)
	}
}
