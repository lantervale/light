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
		"chosen, then marked and not": {
			options: three,
			script: `s.selectedIndex = 1;
				b.setAttribute("selected", "");
				b.removeAttribute("selected")`,
			want: "b",
		},
		"marked, chosen again, and no longer marked": {
			options: marked,
			script: `s.selectedIndex = 1;
				b.removeAttribute("selected")`,
			want: "b",
		},
		"marked alone, and no longer": {
			options: marked,
			script:  `b.removeAttribute("selected")`,
			want:    "a",
		},
		"another marked after": {
			options: three,
			script: `s.selectedIndex = 1;
				c.setAttribute("selected", "")`,
			want: "c",
		},
		"let go of, then marked": {
			attrs:   "multiple",
			options: three,
			script: `b.selected = true;
				b.selected = false;
				b.setAttribute("selected", "")`,
			want: "",
		},
		"the mark of one not chosen": {
			options: marked,
			script: `s.selectedIndex = 2;
				b.removeAttribute("selected")`,
			want: "c",
		},
		"and on again": {
			options: marked,
			script: `s.selectedIndex = 2;
				b.toggleAttribute("selected");
				b.toggleAttribute("selected")`,
			want: "b",
		},
		"one enabled where all were off": {
			options: "<option disabled>a<option disabled>b<option disabled>c",
			script: `s.selectedIndex = -1;
				b.disabled = false`,
			want: "b",
		},
		"one enabled of a list nobody touched": {
			options: `<option disabled>a<option disabled>b<option disabled>c`,
			script:  `b.disabled = false`,
			want:    "b",
		},
		"its group enabled": {
			options: `<optgroup id=g disabled><option>a<option>b</optgroup>`,
			script:  `g.disabled = false`,
			want:    "a",
		},
		"one that is disabled out": {
			options: `<option disabled>a<option>b`,
			script: `a.remove();
				said.push(a.selected)`,
			want: "false,b",
		},
		"one that is disabled, into another select": {
			options: `<option disabled>a<option>b`,
			script: `const q = document.createElement("select");
				q.append(b, a);
				said.push(q.value)`,
			want: "b",
		},
		"a group enabled": {
			options: "<optgroup id=g disabled><option>a<option>b",
			script: `s.selectedIndex = -1;
				g.disabled = false`,
			want: "a",
		},
		"a form reset, then the mark off": {
			options: marked,
			script: `s.selectedIndex = 1;
				f.reset();
				b.removeAttribute("selected")`,
			want: "a",
		},
		"a list whose mark goes": {
			attrs:   "size=3",
			options: marked,
			script:  `b.removeAttribute("selected")`,
			want:    "",
		},
		"out and back": {
			options: three,
			script: `s.selectedIndex = 1;
				b.remove();
				said.push(b.selected, s.value);
				s.append(b)`,
			want: "true,a,b",
		},
		"out, unmarked, and back": {
			options: marked,
			script: `b.remove();
				b.removeAttribute("selected");
				s.append(b)`,
			want: "a",
		},
		"the first, chosen by none, and back": {
			options: three,
			script: `a.remove();
				s.prepend(a)`,
			want: "a",
		},
		"the first out, and then the marked one": {
			options: marked,
			script: `a.remove();
				b.remove();
				said.push(a.selected)`,
			want: "false,c",
		},
		"the first out, and then the mark off": {
			options: marked,
			script: `a.remove();
				b.removeAttribute("selected");
				said.push(a.selected)`,
			want: "false,b",
		},
		"all out at once": {
			options: marked,
			script: `s.replaceChildren();
				said.push(a.selected, b.selected)`,
			want: "false,true",
		},
		"all out and into another select": {
			options: marked,
			script: `s.replaceChildren();
				const q = document.createElement("select");
				q.append(b, c, a);
				said.push(q.value)`,
			want: "b",
		},
		"the chosen first out, and then another marked": {
			options: marked,
			script: `b.removeAttribute("selected");
				a.remove();
				c.setAttribute("selected", "");
				said.push(a.selected)`,
			want: "true,c",
		},
		"and back": {
			options: marked,
			script: `b.removeAttribute("selected");
				a.remove();
				c.setAttribute("selected", "");
				s.append(a)`,
			want: "a",
		},
		"the first of a second group out": {
			options: `<optgroup><option>a</optgroup><optgroup id=g><option id=b>b</optgroup>`,
			script: `b.remove();
				said.push(b.selected)`,
			want: "false,a",
		},
		"and into another select": {
			options: `<optgroup><option>a</optgroup><optgroup id=g><option id=b>b</optgroup>`,
			script: `b.remove();
				const q = document.createElement("select");
				q.append(new Option("n"), b);
				said.push(q.value)`,
			want: "n,a",
		},
		"with its group": {
			options: `<optgroup><option>a</optgroup><optgroup id=g><option id=b>b</optgroup>`,
			script: `g.remove();
				said.push(b.selected)`,
			want: "false,a",
		},
		"the first of a second group, the one before it off": {
			options: `<optgroup disabled><option>a</optgroup><optgroup id=g><option id=b>b</optgroup>`,
			script: `b.remove();
				said.push(b.selected)`,
			want: "true",
		},
		"a group out and back": {
			options: "<option>a<optgroup id=g><option>b<option>c",
			script: `s.selectedIndex = 2;
				g.remove();
				s.append(g)`,
			want: "c",
		},
		"made chosen by the constructor": {
			options: three,
			script: `const n = new Option("n", "n", true, false);
				s.add(n);
				n.selected = true;
				n.defaultSelected = false`,
			want: "n",
		},
		"no list any longer, with none chosen": {
			attrs:   "size=3",
			options: three,
			script:  `s.size = 1`,
			want:    "a",
		},
		"one within a separator, not its own": {
			options: three,
			script: `const h = document.createElement("hr");
				const n = new Option("n", "n", false, true);
				h.append(n);
				s.append(h);
				said.push(s.length, n.index)`,
			want: "3,0,a",
		},
		"one in a group inside a group": {
			options: "<optgroup id=g><option>a",
			script: `const h = document.createElement("optgroup");
				h.append(new Option("n"));
				g.append(h);
				said.push(s.length)`,
			want: "1,a",
		},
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
