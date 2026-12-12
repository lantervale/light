//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

//nolint:lll // a script is one line of its table
func TestAPositionTryRuleHoldsOnlyThePropertiesItTakes(t *testing.T) {
	s := run(t, `<head><style id="own">@position-try --pf { top: 10px; color: red; bottom: 1px !important; marginLeft: 1px; left: anchor(right); --x: 2px; }
		@position-try --\{ {}</style></head><body></body><script>var rules = own.sheet.cssRules;</script>`)
	for _, c := range []struct{ name, script, want string }{
		{"the rule is a CSSPositionTryRule", `rules[0] instanceof CSSPositionTryRule && rules[0] instanceof CSSRule`, "true"},
		{"its name", `rules[0].name`, "--pf"},
		{"its escaped name", `rules[1].name`, `--\{`},
		{"its text", `rules[1].cssText`, `@position-try --\{ { }`},
		{"its style is CSSPositionTryDescriptors", `rules[0].style instanceof CSSPositionTryDescriptors`, "true"},
		{"what it takes", `rules[0].style.length + " " + rules[0].style.item(0) + " " + rules[0].style.item(1)`, "2 top left"},
		{"a property it takes", `rules[0].style.left + " " + rules[0].style.getPropertyValue("top")`, "anchor(right) 10px"},
		{"a property it does not take", `rules[0].style.color + " " + rules[0].style.getPropertyValue("color") + "."`, "undefined ."},
		{"set by its camel case name", `rules[0].style.marginTop = "unset"; rules[0].style.getPropertyValue("margin-top")`, "unset"},
		{"set where it is not taken", `rules[0].style.setProperty("position", "static"); rules[0].style.position = "fixed"; rules[0].style.getPropertyValue("position") + "."`, "."},
		{"its text set", `rules[1].style.cssText = "color: red; top: 10px; position-area: top"; rules[1].style.length + " " + rules[1].style.positionArea`, "2 top"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}
