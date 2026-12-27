package devtools_test

import (
	"encoding/hex"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"
)

// rgba is a colour as ui computes it, its channels from 0 to 1.
type rgba struct{ r, g, b, a float64 }

func colourOf(t *testing.T, computed string) rgba {
	t.Helper()
	switch {
	case computed == "transparent":
		return rgba{}
	case strings.HasPrefix(computed, "#") && (len(computed) == 7 || len(computed) == 9):
		channels, err := hex.DecodeString(computed[1:])
		if err != nil {
			t.Fatalf("a colour that does not read: %q", computed)
		}

		share := func(i int) float64 { return float64(channels[i]) / 255 }
		read := rgba{share(0), share(1), share(2), 1}
		if len(channels) == 4 {
			read.a = share(3)
		}
		return read
	case !strings.Contains(computed, "("):
		t.Fatalf("a colour that does not read: %q", computed)
	}
	inner := computed[strings.Index(computed, "(")+1 : strings.LastIndex(computed, ")")]
	parts := strings.FieldsFunc(inner, func(r rune) bool { return r == ',' || r == ' ' || r == '/' })
	c := rgba{a: 1}
	for i, part := range parts {
		v, err := strconv.ParseFloat(part, 64)
		if err != nil {
			t.Fatalf("a colour that does not read: %q", computed)
		}
		switch i {
		case 0:
			c.r = v / 255
		case 1:
			c.g = v / 255
		case 2:
			c.b = v / 255
		case 3:
			c.a = v
		}
	}
	return c
}

// over is c laid over below.
func (c rgba) over(below rgba) rgba {
	mix := func(top, bottom float64) float64 { return top*c.a + bottom*(1-c.a) }
	return rgba{mix(c.r, below.r), mix(c.g, below.g), mix(c.b, below.b), 1}
}

func (c rgba) luminance() float64 {
	linear := func(v float64) float64 {
		if v <= 0.03928 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.r) + 0.7152*linear(c.g) + 0.0722*linear(c.b)
}

func contrast(a, b rgba) float64 {
	la, lb := a.luminance(), b.luminance()
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

// backgroundOf is what n's text is drawn over: the backgrounds of n
// and of its ancestors laid over one another, the panel's last.
func (s *shown) backgroundOf(n *ui.Node) rgba {
	var layers []rgba
	for at := n; at != nil; at = at.Parent() {
		if value, ok := css.ComputedValue(s.doc, at, "background-color"); ok && value != "" {
			c := colourOf(s.t, value)
			if c.a > 0 {
				layers = append(layers, c)
			}
			if c.a == 1 {
				break
			}
		}
	}
	shown := rgba{1, 1, 1, 1}
	for i := len(layers) - 1; i >= 0; i-- {
		shown = layers[i].over(shown)
	}
	return shown
}

// selectedLight is the light theme's selected row, the mockup's.
//
//nolint:gochecknoglobals // a colour
var selectedLight = rgba{0xdf / 255.0, 0xe9 / 255.0, 0xfd / 255.0, 1}

// readable checks every text of row against what it is drawn over, and
// that the row is the mockup's light blue in the light theme.
func (s *shown) readable(theme, row string) {
	s.t.Helper()
	if ground := s.backgroundOf(s.node(row)); theme == "light" && ground != selectedLight {
		s.t.Errorf("light, %s: selected on %v, not the mockup's #dfe9fd", row, ground)
	}
	s.node(row).Walk(func(n *ui.Node) bool {
		if !n.IsText() || strings.TrimSpace(n.Text()) == "" {
			return true
		}
		element := n.Parent()
		value, _ := css.ComputedValue(s.doc, element, "color")
		ink := colourOf(s.t, value)
		ground := s.backgroundOf(element)
		if got := contrast(ink.over(ground), ground); got < 4.5 {
			s.t.Errorf("%s, %s: %q reads at %.2f:1, under 4.5:1 (%s over %v)", theme, row, n.Text(), got, value,
				ground)
		}
		return true
	})
}

func TestASelectedRowReadsInTheLightAndTheDarkTheme(t *testing.T) {
	s := show(t)
	s.load()
	s.click("dt-row-2")
	if !s.node("dt-row-2").HasClass("selected") {
		t.Fatal("the row is not selected")
	}
	for _, dark := range []bool{false, true} {
		theme := map[bool]string{false: "light", true: "dark"}[dark]
		s.panel.SetDark(dark)
		s.frame()
		s.readable(theme, "dt-row-2")
	}
	s.clean()
}

func TestAChosenCostAndLaneReadInTheLightAndTheDarkTheme(t *testing.T) {
	s := show(t)
	s.tall()
	s.click("dt-tab-performance")
	s.recordFrames()
	chosen := ""
	for _, row := range s.node("dt-perf-costs").Children() {
		if row.HasClass("dt-chosen") {
			row.SetAttr("id", "dt-test-chosen-cost")
			chosen = row.ID()
		}
	}
	if chosen == "" {
		t.Fatal("no cost is chosen")
	}
	for _, dark := range []bool{false, true} {
		theme := map[bool]string{false: "light", true: "dark"}[dark]
		s.panel.SetDark(dark)
		s.frame()
		s.readable(theme, chosen)
	}
	s.openChart(0.75)
	s.click("dt-perf-lane-gpu")
	for _, dark := range []bool{false, true} {
		theme := map[bool]string{false: "light", true: "dark"}[dark]
		s.panel.SetDark(dark)
		s.frame()
		s.readable(theme, "dt-perf-lane-gpu")
	}
	s.clean()
}
