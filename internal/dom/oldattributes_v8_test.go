//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestAScriptReadsTheStyleAnOldAttributeGives(t *testing.T) {
	s := run(t, `<body text="#112233"><table id="table" cellspacing="7"><tr>
		<td id="cell" width="120" height="40" bgcolor="#ff0000" align="right">cell</td></tr></table>
		<font id="font" color="#00ff00">font</font>`)

	for _, c := range []struct{ id, property, want string }{
		{"cell", "width", "120px"},
		{"cell", "height", "40px"},
		{"cell", "backgroundColor", "rgb(255, 0, 0)"},
		{"table", "borderSpacing", "7px"},
		{"font", "color", "rgb(0, 255, 0)"},
	} {
		got := s.eval(`getComputedStyle(document.getElementById("` + c.id + `")).` + c.property)
		if got != c.want {
			t.Errorf("#%s has the %s %q, not %q", c.id, c.property, got, c.want)
		}
	}
	s.quiet()
}
