//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

const svgFilter = `<!doctype html><svg><filter id="f" x="10%"><feBlend in="SourceGraphic" mode="color-dodge"/>
<feFuncR type="table" tableValues="0 0.5 1"/><feTurbulence numOctaves="3" baseFrequency="0.2"/></filter></svg>`

func TestAnSVGFiltersElementsHaveTheirOwnClasses(t *testing.T) {
	s := run(t, svgFilter)
	for _, c := range []struct{ script, want string }{
		{`[document.querySelector("filter") instanceof SVGFilterElement,
			document.querySelector("feBlend") instanceof SVGFEBlendElement,
			document.querySelector("feFuncR") instanceof SVGComponentTransferFunctionElement,
			document.querySelector("feBlend") instanceof SVGElement,
			document.querySelector("svg") instanceof SVGFilterElement].join()`, "true,true,true,true,false"},
		{`[SVGFEBlendElement.SVG_FEBLEND_MODE_COLOR_DODGE, SVGFEBlendElement.prototype.SVG_FEBLEND_MODE_NORMAL,
			Object.getPrototypeOf(SVGFEFuncRElement.prototype) === SVGComponentTransferFunctionElement.prototype].join()`,
			"7,1,true"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s\n= %q, want %q", c.script, got, c.want)
		}
	}
}

func TestAnSVGFiltersAttributesAreAnimatedValues(t *testing.T) {
	s := run(t, svgFilter)
	for _, c := range []struct{ script, want string }{
		{`(b => [b.in1.baseVal, b.mode.baseVal, b.mode.animVal, b.in1 === b.in1].join())(
			document.querySelector("feBlend"))`, "SourceGraphic,7,7,true"},
		{`(b => { b.mode.baseVal = SVGFEBlendElement.SVG_FEBLEND_MODE_HARD_LIGHT; return b.getAttribute("mode"); })(
			document.querySelector("feBlend"))`, "hard-light"},
		{`[document.querySelector("feFuncR").tableValues.baseVal.join(" "),
			document.querySelector("feTurbulence").numOctaves.baseVal,
			document.querySelector("feTurbulence").baseFrequencyX === undefined,
			document.querySelector("filter").x.baseVal].join("|")`, "0 0.5 1|3|false|10"},
		{`(() => { try { return Object.getOwnPropertyDescriptor(SVGFEBlendElement.prototype, "mode").get.call({}); }
			catch (e) { return e.constructor.name; } })()`, "TypeError"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s\n= %q, want %q", c.script, got, c.want)
		}
	}
}
