//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
)

// TestAnOptionChosenByHandKeepsItsChoice has scripts choose options and write their selected
// attributes, take them out and put them back. The answers are Chrome 159's.
func TestAnOptionChosenByHandKeepsItsChoice(t *testing.T) {
	const three = "<option>a<option>b<option>c"
	const marked = "<option>a<option selected>b<option>c"
	for name, c := range map[string]struct{ attrs, options, script, want string }{
		"chosen, then marked and not": {"", three, `s.selectedIndex = 1; b.setAttribute("selected", "");
			b.removeAttribute("selected")`, "b"},
		"marked, chosen again, and no longer marked": {"", marked, `s.selectedIndex = 1;
			b.removeAttribute("selected")`, "b"},
		"marked alone, and no longer":          {"", marked, `b.removeAttribute("selected")`, "a"},
		"another marked after":                 {"", three, `s.selectedIndex = 1; c.setAttribute("selected", "")`, "c"},
		"let go of, then marked":               {"multiple", three, `b.selected = true; b.selected = false; b.setAttribute("selected", "")`, ""},
		"the mark of one not chosen":           {"", marked, `s.selectedIndex = 2; b.removeAttribute("selected")`, "c"},
		"and on again":                         {"", marked, `s.selectedIndex = 2; b.toggleAttribute("selected"); b.toggleAttribute("selected")`, "b"},
		"a form reset, then the mark off":      {"", marked, `s.selectedIndex = 1; f.reset(); b.removeAttribute("selected")`, "a"},
		"a list whose mark goes":               {"size=3", marked, `b.removeAttribute("selected")`, ""},
		"out and back":                         {"", three, `s.selectedIndex = 1; b.remove(); said.push(b.selected, s.value); s.append(b)`, "true,a,b"},
		"out, unmarked, and back":              {"", marked, `b.remove(); b.removeAttribute("selected"); s.append(b)`, "a"},
		"the first, chosen by none, and back":  {"", three, `a.remove(); s.prepend(a)`, "a"},
		"a group out and back":                 {"", "<option>a<optgroup id=g><option>b<option>c", `s.selectedIndex = 2; g.remove(); s.append(g)`, "c"},
		"made chosen by the constructor":       {"", three, `const n = new Option("n", "n", true, false); s.add(n); n.selected = true; n.defaultSelected = false`, "n"},
		"no list any longer, with none chosen": {"size=3", three, `s.size = 1`, "a"},
		"one within a separator, not its own":  {"", three, `const h = document.createElement("hr"); const n = new Option("n", "n", false, true); h.append(n); s.append(h); said.push(s.length, n.index)`, "3,0,a"},
		"one in a group inside a group":        {"", "<optgroup id=g><option>a", `const h = document.createElement("optgroup"); h.append(new Option("n")); g.append(h); said.push(s.length)`, "1,a"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<form id="f"><select id="s" `+c.attrs+`>`+c.options+`</select></form><script>
				const said = [], s = document.getElementById("s"), f = s.form, g = document.getElementById("g");
				const [a, b, c] = s.options;
				`+c.script+`;
				said.push(...[...s.selectedOptions].map((option) => option.value));</script>`)

			assert.Equal(t, c.want, s.eval(`said.join()`))
		})
	}
}

// TestAnOptionTheReaderClicksIsChosenByHand clicks an option of a list that its markup chose.
func TestAnOptionTheReaderClicksIsChosenByHand(t *testing.T) {
	s := run(t, `<select id="s" size="3"><option>a<option id="b" selected>b<option>c</select><script></script>`)

	s.rt.Click(s.byID("b"), 1, 1, dom.Keys{})
	s.rt.Frame()

	assert.Equal(t, "b", s.eval(`document.getElementById("b").removeAttribute("selected"), s.value`))
}
