//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestABoxShowsNeitherStateWhereAScriptSaysSo has a box that comes ticked, each time told as checked,
// indeterminate, :checked and :indeterminate. The answers are Chrome 159's.
func TestABoxShowsNeitherStateWhereAScriptSaysSo(t *testing.T) {
	const page = `<form id="form"><input type="checkbox" id="box" checked></form><label id="label"></label><p id="to"></p>`
	for name, c := range map[string]struct{ script, want string }{
		"set":                  {`box.indeterminate = true`, "true,true,false,true"},
		"set, and taken back":  {`box.indeterminate = true; box.indeterminate = false`, "true,false,true,false"},
		"clicked":              {`box.indeterminate = true; box.click()`, "false,false,false,false"},
		"clicked by its label": {`box.indeterminate = true; label.append(box); label.click()`, "false,false,false,false"},
		"ticked by a script":   {`box.indeterminate = true; box.checked = true`, "true,true,false,true"},
		"unticked by a script": {`box.indeterminate = true; box.checked = false`, "false,true,false,true"},
		"its attribute taken":  {`box.indeterminate = true; box.removeAttribute("checked")`, "false,true,false,true"},
		"its form reset":       {`box.indeterminate = true; form.reset()`, "true,true,false,true"},
		"moved":                {`box.indeterminate = true; to.append(box)`, "true,true,false,true"},
		"an attribute says it": {`box.setAttribute("indeterminate", "")`, "true,false,true,false"},
		"a click is prevented": {
			`box.indeterminate = true; box.onclick = (event) => event.preventDefault(); box.click()`,
			"true,true,false,true",
		},
		"a text field, and a box again": {
			`box.type = "text"; box.indeterminate = true; box.type = "checkbox"`,
			"true,true,false,true",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<style>#box { width: 10px } #box:indeterminate { width: 20px }</style>`+page)

			got := s.eval(`(() => {
				const box = document.getElementById("box"), form = document.getElementById("form");
				const label = document.getElementById("label"), to = document.getElementById("to");
				` + c.script + `;
				const told = [box.checked, box.indeterminate, box.matches(":checked"), box.matches(":indeterminate")];
				const looks = getComputedStyle(box).width === "20px";
				return told.join() + (looks === box.indeterminate ? "" : ", and does not look so");
			})()`)

			assert.Equal(t, c.want, got)
		})
	}
}

// TestAnInputOfAnyTypeKeepsThatItIsIndeterminate has the answers of Chrome 159.
func TestAnInputOfAnyTypeKeepsThatItIsIndeterminate(t *testing.T) {
	s := run(t, "")
	s.eval(`window.made = (type) => {
		const input = document.createElement("input");
		input.type = type;
		input.indeterminate = true;
		return input;
	};
	window.told = (input) => [input.indeterminate, input.matches(":indeterminate")].join()`)
	for script, want := range map[string]string{
		`told(made("checkbox"))`:             "true,true",
		`told(made("text"))`:                 "true,false",
		`told(made("radio"))`:                "true,true",
		`told(made("checkbox").cloneNode())`: "true,true",
		`(() => { const input = made("checkbox"); document.body.append(input); return told(input) })()`: "true,true",
	} {
		assert.Equal(t, want, s.eval(script), script)
	}
}
