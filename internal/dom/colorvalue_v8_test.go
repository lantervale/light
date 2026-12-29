//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// A colour field with no value answers #000000, as a browser does, and a
// value that is not a simple colour is read as #000000 too.
func TestAColourFieldWithoutAValueIsBlack(t *testing.T) {
	s := run(t, `<form id="form"><input id="f" name="f" type="color"></form>`)

	assert.Equal(t, "#000000", s.eval(`document.getElementById("f").value`))
	assert.Equal(t, "#000000", s.eval(`new FormData(document.getElementById("form")).get("f")`))

	s.eval(`document.getElementById("f").value = "#FF8800"; 0`)
	assert.Equal(t, "#ff8800", s.eval(`document.getElementById("f").value`))

	s.eval(`document.getElementById("f").value = "red"; 0`)
	assert.Equal(t, "#000000", s.eval(`document.getElementById("f").value`))

	s = run(t, `<input id="f" type="color" value="#00FF00">`)
	assert.Equal(t, "#00ff00", s.eval(`document.getElementById("f").value`))
}
