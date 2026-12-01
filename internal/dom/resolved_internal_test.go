package dom

import "testing"

func TestEveryHexColourOfAComputedValueIsWrittenAsRGB(t *testing.T) {
	for _, c := range []struct{ name, value, want string }{
		{"color", "#ff0000", "rgb(255, 0, 0)"},
		{"color", "#f00a", "rgba(255, 0, 0, 0.667)"},
		{"column-rule-color", "#ff0000, #0000ff", "rgb(255, 0, 0), rgb(0, 0, 255)"},
		{"border-top", "5px solid #0000ff", "5px solid rgb(0, 0, 255)"},
		{"box-shadow", "#00000080 1px 1px, #fff 0px 0px", "rgba(0, 0, 0, 0.502) 1px 1px, rgb(255, 255, 255) 0px 0px"},
		{"background-image", "linear-gradient(#ff0000, #0000ff 50%)", "linear-gradient(rgb(255, 0, 0), rgb(0, 0, 255) 50%)"},
		{"mask-image", "url(#mask)", "url(#mask)"},
		{"content", `"#abc"`, `"#abc"`},
		{"grid-template-areas", "#abcde", "#abcde"},
		{"--accent", "#336699", "#336699"},
	} {
		got := resolved(c.name, c.value, fontSizes{})
		if got != c.want {
			t.Errorf("%s: %s: got %q, want %q", c.name, c.value, got, c.want)
		}
	}
}
