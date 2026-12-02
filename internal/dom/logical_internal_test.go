package dom

import "testing"

func TestALogicalLonghandComputesAsItsPhysicalOne(t *testing.T) {
	for _, c := range []struct{ name, writingMode, direction, want string }{
		{"margin-block-start", "horizontal-tb", "ltr", "margin-top"},
		{"padding-inline-end", "horizontal-tb", "ltr", "padding-right"},
		{"padding-inline-end", "horizontal-tb", "rtl", "padding-left"},
		{"inset-block-end", "horizontal-tb", "ltr", "bottom"},
		{"border-inline-start-width", "vertical-rl", "ltr", "border-top-width"},
		{"border-block-start-color", "vertical-rl", "ltr", "border-right-color"},
		{"border-block-start-style", "vertical-lr", "ltr", "border-left-style"},
		{"margin-inline-start", "sideways-lr", "ltr", "margin-bottom"},
		{"scroll-padding-block-end", "horizontal-tb", "ltr", "scroll-padding-bottom"},
		{"border-start-end-radius", "horizontal-tb", "ltr", "border-top-right-radius"},
		{"border-end-start-radius", "horizontal-tb", "rtl", "border-bottom-right-radius"},
		{"border-start-start-radius", "vertical-rl", "ltr", "border-top-right-radius"},
		{"block-size", "horizontal-tb", "ltr", "height"},
		{"max-inline-size", "vertical-rl", "ltr", "max-height"},
		{"min-block-size", "vertical-lr", "ltr", "min-width"},
		{"margin-top", "vertical-rl", "rtl", "margin-top"},
		{"border-block-width", "horizontal-tb", "ltr", "border-block-width"},
	} {
		if got := physicalName(c.name, c.writingMode, c.direction); got != c.want {
			t.Errorf("%s in %s %s is %q, want %q", c.name, c.writingMode, c.direction, got, c.want)
		}
	}
}
