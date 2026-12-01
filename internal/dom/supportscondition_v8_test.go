//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestCSSSupportsReadsADeclarationWrittenAlone(t *testing.T) {
	s := run(t, styledPage)
	for condition, want := range map[string]string{
		"display: grid":              "true",
		"container-type:size":        "true",
		"display: nonsense":          "false",
		"color: red) or (nonsense":   "true",
		"(display: flex) and (color": "false",
	} {
		script := `String(CSS.supports(` + "`" + condition + "`" + `))`
		if got := s.eval(script); got != want {
			t.Errorf("CSS.supports(%q) is %s, want %s", condition, got, want)
		}
	}
	s.quiet()
}
