//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

// :dir() follows HTML's directionality for a script's elements too: a
// control's value with dir=auto, where its kind holds text; a tel field
// ltr without a dir; a date's value no direction.
//
//nolint:lll // a script is one line of its table
func TestDirFollowsAControlsValueAndKind(t *testing.T) {
	s := run(t, `<body><div id="box"></div>`)
	for _, c := range []struct{ name, script, want string }{
		{"a submit's value, set by a script, directs it", `(i => { i.type = "submit"; i.setAttribute("dir", "auto"); i.value = "ת"; return String(i.matches(":dir(rtl)")) })(document.createElement("input"))`, "true"},
		{"a date's value does not", `(i => { i.type = "date"; i.setAttribute("dir", "auto"); i.value = "ת"; return String(i.matches(":dir(ltr)")) })(document.createElement("input"))`, "true"},
		{"a tel field is ltr in a rtl block, a text one not", `(i => { i.type = "tel"; const d = document.createElement("div"); d.setAttribute("dir", "rtl"); d.appendChild(i); document.body.appendChild(d); const tel = i.matches(":dir(ltr)"); i.type = "text"; return tel + " " + i.matches(":dir(rtl)") })(document.createElement("input"))`, "true true"},
		{"a date with dir=auto in a rtl block is ltr", `(i => { i.type = "date"; i.setAttribute("dir", "auto"); const d = document.createElement("div"); d.setAttribute("dir", "rtl"); d.appendChild(i); return String(i.matches(":dir(ltr)")) })(document.createElement("input"))`, "true"},
		{"a bdi with a dir that is none reads its text", `(b => { b.setAttribute("dir", "foo"); b.textContent = "ת"; return String(b.matches(":dir(rtl)")) })(document.createElement("bdi"))`, "true"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}
