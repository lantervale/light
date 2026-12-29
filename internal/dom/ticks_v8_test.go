//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestABoxTickedByHandLeavesItsAttribute has a box do what each script does, then tells whether it is
// ticked, and whether its attribute says so. The answers are Chrome 159's.
func TestABoxTickedByHandLeavesItsAttribute(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"its attribute alone": {
			script: `box.toggleAttribute("checked")`,
			want:   "true,true",
		},
		"its attribute, twice": {
			script: `box.toggleAttribute("checked");
				box.toggleAttribute("checked")`,
			want: "false,false",
		},
		"clicked, then its attribute put and taken": {
			script: `box.click();
				box.setAttribute("checked", "");
				box.removeAttribute("checked")`,
			want: "true,false",
		},
		"let go of, then its attribute": {
			script: `box.checked = true;
				box.checked = false;
				box.setAttribute("checked", "")`,
			want: "false,true",
		},
		"ticked by a script, then its default": {
			script: `box.checked = true;
				box.defaultChecked = true;
				box.defaultChecked = false`,
			want: "true,false",
		},
		"set to what it is": {
			script: `box.checked = false;
				box.defaultChecked = true`,
			want: "false,true",
		},
		"a click prevented": {
			script: `box.onclick = () => false;
				box.click();
				box.defaultChecked = true`,
			want: "false,true",
		},
		"its form reset": {
			script: `box.click();
				box.defaultChecked = true;
				box.click();
				form.reset()`,
			want: "true,true",
		},
		"reset, and its attribute after": {
			script: `box.click();
				form.reset();
				box.defaultChecked = true`,
			want: "true,true",
		},
		"a text field, and a box again": {
			script: `box.click();
				box.type = "text";
				box.type = "checkbox"`,
			want: "true,false",
		},
		"ticked as a text field": {
			script: `box.type = "text";
				box.checked = true;
				box.type = "checkbox"`,
			want: "true,false",
		},
		"reset as a text field": {
			script: `box.click();
				box.type = "text";
				form.reset();
				box.type = "checkbox"`,
			want: "false,false",
		},
		"a copy": {
			script: `box.click();
				const copy = box.cloneNode();
				box.click();
				box = copy`,
			want: "true,false",
		},
		"a copy, and its attribute": {
			script: `box.click();
				box = box.cloneNode();
				box.toggleAttribute("checked");
				box.toggleAttribute("checked")`,
			want: "true,false",
		},
		"moved": {
			script: `box.click();
				document.body.append(box);
				box.toggleAttribute("checked")`,
			want: "true,true",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<form id="form"><input type="checkbox" id="box"></form>`)

			got := s.eval(`(() => {
				const form = document.getElementById("form");
				let box = document.getElementById("box");
				` + c.script + `;
				return [box.checked, box.defaultChecked].join();
			})()`)

			assert.Equal(t, c.want, got)
		})
	}
}

func TestARadioChosenByHandLeavesItsAttribute(t *testing.T) {
	s := run(t, `<input type="radio" name="r" id="one" checked><input type="radio" name="r" id="two">`)

	got := s.eval(`(() => {
		const [one, two] = document.querySelectorAll("input");
		two.click();
		one.removeAttribute("checked");
		one.setAttribute("checked", "");
		return [one.checked, two.checked].join();
	})()`)

	assert.Equal(t, "false,true", got, "one was let go of as the other was chosen")
}
