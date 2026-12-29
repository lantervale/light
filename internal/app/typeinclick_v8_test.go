//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // drives the Screen through its unexported parts

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAPersonsClickActsByTheTypeItsListenersLeave clicks a field that becomes a submit button as it
// is clicked, and a submit button that becomes a checkbox.
func TestAPersonsClickActsByTheTypeItsListenersLeave(t *testing.T) {
	for _, c := range []struct {
		from, to string
		sends    bool
	}{
		{"checkbox", "submit", true},
		{"radio", "submit", true},
		{"button", "submit", true},
		{"checkbox", "button", false},
		{"submit", "checkbox", false},
	} {
		t.Run(c.from+" to "+c.to, func(t *testing.T) {
			d := drive(t)
			d.begin("{}")
			d.open(siteOfOne(t, `<form action="/go"><input id="field" name="n" value="v" type="`+c.from+`"></form><script>
				document.getElementById("field").addEventListener("click", (e) => { e.target.type = "`+c.to+`"; });
				</script>`))
			field := d.find("#field")

			d.ok("POST", "/{s}/element/"+field+"/click", "{}")
			d.frame()
			d.frame()

			assert.Equal(t, c.sends, strings.HasSuffix(d.browser.Tab().Current(), "/go?n=v"), d.browser.Tab().Current())
		})
	}
}
