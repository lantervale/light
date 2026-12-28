//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
)

const tablePage = `<form id="other"></form><div id="around"><table><form id="login" action="/login">
	<tr><td><input id="user" name="user" value="ada"></td></tr>
	<tr><td><input id="elsewhere" name="elsewhere" form="other"><img id="logo" name="logo"></td></tr>
	<tr><td><button id="go">Go</button></td></tr></form></table></div><input id="alone" name="alone">
	<script>const at = (id) => document.getElementById(id);
	const owner = (id) => at(id).form && at(id).form.id;</script>`

//nolint:lll // a script is one line of its table
func TestAFieldIsOfTheFormItIsWrittenIn(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"in a table":                  {`[owner("user"), owner("elsewhere"), owner("go"), owner("alone")].join()`, "login,other,login,"},
		"the form's fields":           {`[...at("login").elements].map((field) => field.id).join()`, "user,go"},
		"the form's pictures":         {`at("login").logo === at("logo")`, "true"},
		"what it sends":               {`[...new FormData(at("login"))].join()`, "user,ada"},
		"no mark is left":             {`document.documentElement.outerHTML.includes("light-form")`, "false"},
		"all taken out together":      {`const field = at("user"); at("around").remove(); field.form.id`, "login"},
		"the field moved":             {`document.body.append(at("user")); [owner("user"), owner("go")].join()`, ",login"},
		"moved into another":          {`at("other").append(at("user")); owner("user")`, "other"},
		"moved with its form":         {`document.body.append(at("around")); [owner("user"), at("login").elements.length].join()`, "login,2"},
		"the form moved":              {`document.body.append(at("login")); [owner("user"), at("login").elements.length].join()`, ",0"},
		"taken out alone":             {`const field = at("user"); field.remove(); field.form`, "null"},
		"another form named, and not": {`at("user").setAttribute("form", "other"); const named = owner("user"); at("user").removeAttribute("form"); [named, owner("user")].join()`, "other,"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, run(t, tablePage).eval(c.script))
		})
	}
}

func TestAPageWithoutStrayFieldsHasNone(t *testing.T) {
	s := run(t, `<form id="f"><input id="in"></form><input id="out"><script></script>`)

	assert.Equal(t, "f,", s.eval(`["in", "out"].map((id) => {
		const { form } = document.getElementById(id);
		return form && form.id;
	}).join()`))
}

func TestAFormWrittenInATableIsSent(t *testing.T) {
	for name, do := range map[string]func(s *scripted){
		"by its button": func(s *scripted) { s.press("go") },
		"by Enter in its field": func(s *scripted) {
			s.page.Tree.Heard(s.byID("user"), "submit", dom.Keys{})
			s.rt.Frame()
		},
		"once a script gave it another id": func(s *scripted) {
			s.eval(`at("login").id = "renamed"`)
			s.press("go")
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, tablePage)

			do(s)

			assert.Equal(t, []string{"https://site.test/login?user=ada"}, s.opened)
		})
	}
}
