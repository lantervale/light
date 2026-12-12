//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"fmt"
	"testing"
)

func TestAStyleHasTheAttributesOfThePropertiesItTakes(t *testing.T) {
	s := run(t, styledPage+`<style>@font-face { font-family: Own; src: url(own.woff) }</style>`)
	for name, want := range map[string]bool{
		"marginTop":         true,
		"margin-top":        true,
		"cssFloat":          true,
		"cssText":           true,
		"setProperty":       true,
		"toString":          true,
		"noSuchProperty":    false,
		"no-such-property":  false,
		"--custom":          false,
		"MozAnimation":      false,
		"mozAnimation":      false,
		"webkitNoSuchThing": false,
	} {
		script := fmt.Sprintf(`(%q in box.style) + " " + (%q in own.sheet.cssRules[0].style)`, name, name)
		wanted := fmt.Sprint(want, want)
		if got := s.eval(script); got != wanted {
			t.Errorf("%q in a style is %s, want %s", name, got, wanted)
		}
	}
	fontFace := `document.styleSheets[1].cssRules[0].style`
	if got := s.eval(`"unicodeRange" in ` + fontFace); got != "true" {
		t.Errorf("a font face's style has its descriptors: unicodeRange in it is %s", got)
	}
	s.quiet()
}

//nolint:lll // a script is one line of its table
func TestAStylesCSSTextIsItsDeclarationsSerialized(t *testing.T) {
	s := run(t, styledPage)
	for _, c := range []struct{ name, script, want string }{
		{"as the attribute wrote them", `box.setAttribute("style", "color:   #202FF2  ;  width :1px; height: nonsense"); box.style.cssText`, "color: rgb(32, 47, 242); width: 1px;"},
		{"keeping importance", `box.style.cssText = "color: red !important"; box.style.cssText`, "color: red !important;"},
		{"a rule's", `(r => { r.style.color = "#000"; return r.style.cssText })(own.sheet.cssRules[0])`, "width: 100px; height: 10px; color: rgb(0, 0, 0);"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}
