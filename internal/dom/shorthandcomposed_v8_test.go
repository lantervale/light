//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

//nolint:lll // a script is one line of its table
func TestAStyleWritesAShorthandFromTheLonghandsItSetsOneByOne(t *testing.T) {
	s := run(t, styledPage)
	for _, c := range []struct{ name, script, want string }{
		{"ligatures none alone is none", `box.style.fontVariant = "normal"; box.style.fontVariantLigatures = "none"; box.style.fontVariant`, "none"},
		{"none joins no other longhand", `box.style.fontVariantCaps = "small-caps"; box.style.fontVariant`, ""},
		{"a longhand set after the shorthand", `box.style.fontVariant = "normal"; box.style.fontVariantCaps = "small-caps"; box.style.fontVariant`, "small-caps"},
		{"a wide keyword in one longhand", `box.style.fontVariant = "normal"; box.style.fontVariantLigatures = "inherit"; box.style.fontVariant`, ""},
		{"a wide keyword reaches each longhand", `box.style.fontVariant = "revert"; box.style.fontVariantLigatures + " " + box.style.fontVariant`, "revert revert"},
		{"a system font keeps its longhands", `box.style.font = "menu"; box.style.fontVariantLigatures + "|" + box.style.fontVariant + "|" + box.style.font`, "||menu"},
		{"four sides", `box.style.margin = "1px"; box.style.marginTop = "2px"; box.style.margin`, "2px 1px 1px"},
		{"a side missing", `box.style.removeProperty("margin-left"); box.style.margin`, ""},
		{"a side important alone", `box.style.cssText = ""; box.style.margin = "initial"; box.style.setProperty("margin-left", "initial", "important"); box.style.margin`, ""},
		{"every side important", `box.style.setProperty("margin", "3px", "important"); box.style.margin`, "3px"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}
