package webdom_test

import (
	"testing"

	"github.com/lantervale/light/internal/webdom"
)

func TestAnElementIsKnownByItsNameInItsNamespace(t *testing.T) {
	html := webdom.NewElementNS(webdom.NamespaceHTML, webdom.Script)
	capitals := webdom.NewElementNS(webdom.NamespaceHTML, "SCRIPT")
	svg := webdom.FirstChild(parsed(t, `<svg><script></script></svg>`))
	made := webdom.NewElementNS(webdom.NamespaceSVG, webdom.Script)
	other := webdom.NewElementNS("urn:x", webdom.Script)
	instruction := webdom.NewOfKind(webdom.KindInstruction, webdom.Script, "")

	for _, c := range []struct {
		what          string
		n             *webdom.Node
		ofHTML, ofSVG bool
	}{
		{"of HTML", html, true, false},
		{"in capitals", capitals, false, false},
		{"of SVG, parsed", svg, false, true},
		{"of SVG, made", made, false, true},
		{"of another namespace", other, false, false},
		{"an instruction", instruction, false, false},
	} {
		if got := webdom.IsHTML(c.n, webdom.Script); got != c.ofHTML {
			t.Errorf("a script %s is HTML's: %t", c.what, got)
		}
		if got := webdom.IsSVG(c.n, webdom.Script); got != c.ofSVG {
			t.Errorf("a script %s is SVG's: %t", c.what, got)
		}
	}
}
