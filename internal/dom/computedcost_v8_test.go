//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

// A page of many custom properties makes each value ui works out cost.
func TestAComputedValueIsWorkedOutAlone(t *testing.T) {
	var customs strings.Builder
	for i := range 300 {
		fmt.Fprintf(&customs, "--p%d: %dpx;", i, i)
	}
	s := run(t, `<style>:root { `+customs.String()+` } p { font-size: 20px; min-width: 7px; order: 3 }</style>
		<p id="i">text</p><script>const style = getComputedStyle(document.getElementById("i"));</script>`)
	s.layout()
	doc := s.page.Doc
	n := doc.ByID("i")

	alone := testing.AllocsPerRun(50, func() { css.ComputedValue(doc, n, "min-width") })
	script := testing.AllocsPerRun(50, func() { s.eval(`style.minWidth`) })
	nothing := testing.AllocsPerRun(50, func() { s.eval(`style.length`) })

	assert.Less(t, script-nothing, 3*alone, "of %v allocations, with %v of a script's own", script, nothing)
}
