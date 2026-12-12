//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

//nolint:lll // a script is one line of its table
func TestTypedOMValuesAreThoseOfTheirModule(t *testing.T) {
	s := run(t, `<body>`)
	for _, c := range []struct{ name, script, want string }{
		{"a length", `String(CSS.px(3.14))`, "3.14px"},
		{"a percentage and a number", `CSS.percent(5) + " " + CSS.number(3)`, "5% 3"},
		{"a unit in capitals", `new CSSUnitValue(1, "PX").unit`, "px"},
		{"an unknown unit", `(() => { try { new CSSUnitValue(1, "lemon") } catch (e) { return e.name } })()`, "TypeError"},
		{"a value that is not finite", `(() => { try { CSS.px(Infinity) } catch (e) { return e.name } })()`, "TypeError"},
		{"a sum of one unit", `String(CSS.px(10).add(CSS.px(5), CSS.px(2)))`, "17px"},
		{"a sum of two", `(v => v.constructor.name + " " + v)(CSS.px(1).add(CSS.percent(2)))`, "CSSMathSum calc(1px + 2%)"},
		{"a difference", `String(CSS.px(1).sub(CSS.em(2)))`, "calc(1px + -2em)"},
		{"a product of numbers", `String(CSS.number(10).mul(CSS.px(5), 2))`, "100px"},
		{"a quotient", `String(CSS.px(1).div(CSS.em(2)))`, "calc(1px / 2em)"},
		{"a division by zero", `(() => { try { CSS.px(1).div(0) } catch (e) { return e.name } })()`, "RangeError"},
		{"types that do not add", `(() => { try { CSS.px(1).add(CSS.s(1)) } catch (e) { return e.name } })()`, "TypeError"},
		{"a min", `String(CSS.px(1).min(CSS.em(2)))`, "min(1px, 2em)"},
		{"a type", `JSON.stringify(CSS.px(1).add(CSS.percent(1)).type())`, `{"length":1,"percentHint":"length"}`},
		{"a squared type", `JSON.stringify(CSS.px(1).mul(CSS.px(1)).type())`, `{"length":2}`},
		{"a conversion", `String(CSS.in(1).to("px"))`, "96px"},
		{"a conversion of a sum", `String(new CSSMathSum(CSS.px(1), CSS.cm(1)).to("mm"))`, "10.26458333333333mm"},
		{"a conversion across kinds", `(() => { try { CSS.px(1).to("s") } catch (e) { return e.name } })()`, "TypeError"},
		{"a sum in units", `String(new CSSMathSum(CSS.px(1), CSS.em(2), CSS.in(1)).toSum("px", "em"))`, "calc(97px + 2em)"},
		{"equal values", `CSS.px(1).equals(CSS.px(1)) + " " + CSS.px(1).equals(CSS.px(2))`, "true false"},
		{"a negation serialized", `String(new CSSMathSum(new CSSMathNegate(1), 2))`, "calc((-1) + 2)"},
		{"an inversion serialized", `String(new CSSMathProduct(1, new CSSMathInvert(2)))`, "calc(1 / 2)"},
		{"a clamp", `String(new CSSMathClamp(CSS.px(1), CSS.px(2), CSS.px(3)))`, "clamp(1px, 2px, 3px)"},
		{"a math value's values", `(v => v.values.length + " " + v.values[1] + " " + [...v.values].join())(new CSSMathSum(1, 2))`, "2 2 1,2"},
		{"a parsed calc()", `(v => v.constructor.name + " " + v)(CSSNumericValue.parse("calc(1px + 2 * 3em)"))`, "CSSMathSum calc(1px + (2 * 3em))"},
		{"a parsed number", `String(CSSNumericValue.parse(" 5deg "))`, "5deg"},
		{"a parsed sum of one unit, added up", `(v => v.constructor.name + " " + v)(CSSNumericValue.parse("calc(1px + 1in)"))`, "CSSMathSum calc(97px)"},
		{"a parsed difference", `String(CSSNumericValue.parse("calc(9em - 8px + 1vh)"))`, "calc(9em - 8px + 1vh)"},
		{"a refusal to parse is a DOMException", `(() => { try { CSSNumericValue.parse("1 2") } catch (e) { return e instanceof DOMException && e.name } })()`, "SyntaxError"},
		{"the frequency factories", `CSS.Hz(1) + " " + CSS.kHz(2) + " " + CSS.Q(3)`, "1hz 2khz 3q"},
		{"text that is not a number", `(() => { try { CSSNumericValue.parse("auto") } catch (e) { return e.name } })()`, "SyntaxError"},
		{"a keyword", `String(new CSSKeywordValue("auto"))`, "auto"},
		{"an empty keyword", `(() => { try { new CSSKeywordValue("") } catch (e) { return e.name } })()`, "TypeError"},
		{"an unparsed value", `String(new CSSUnparsedValue(["foo", "bar ", new CSSVariableReferenceValue("--a", new CSSUnparsedValue(["1"]))]))`, "foo/**/bar var(--a,1)"},
		{"an unparsed value by index", `(v => { v[1] = "b"; return v.length + " " + v[1] })(new CSSUnparsedValue(["a"]))`, "2 b"},
		{"a variable that is not custom", `(() => { try { new CSSVariableReferenceValue("a") } catch (e) { return e.name } })()`, "TypeError"},
		{"a transform", `String(new CSSTransformValue([new CSSTranslate(CSS.px(1), CSS.percent(2)), new CSSRotate(CSS.deg(90))]))`, "translate(1px, 2%) rotate(90deg)"},
		{"a 3D transform", `new CSSTransformValue([new CSSScale(1, 2, 3)]).is2D`, "false"},
		{"a transform's matrix", `String(new CSSTransformValue([new CSSTranslate(CSS.px(10), CSS.px(5))]).toMatrix())`, "matrix(1, 0, 0, 1, 10, 5)"},
		{"a relative transform has no matrix", `(() => { try { new CSSTranslate(CSS.em(1), CSS.px(0)).toMatrix() } catch (e) { return e.name } })()`, "TypeError"},
		{"a skew of no y", `String(new CSSSkew(CSS.deg(90), CSS.turn(0)))`, "skew(90deg)"},
		{"a negative perspective", `String(new CSSPerspective(CSS.px(-1)))`, "perspective(calc(-1px))"},
		{"a translation that is not a length", `(() => { try { new CSSTranslate(CSS.s(1), CSS.px(0)) } catch (e) { return e.name } })()`, "TypeError"},
		{"an empty transform", `(() => { try { new CSSTransformValue([]) } catch (e) { return e.name } })()`, "TypeError"},
		{"an abstract class", `(() => { try { new CSSStyleValue() } catch (e) { return e.name } })()`, "TypeError"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}
