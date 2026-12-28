//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestASelectionEndsInTextThatIsShown(t *testing.T) {
	for name, c := range map[string]struct{ page, want string }{
		"before a script":        {`one <b>two</b><script>const some = "code";</script>`, "one two"},
		"after a style":          {`<style>i { color: red }</style>one <b>two</b>`, "one two"},
		"before what is hidden":  {`one <b>two</b><p style="display: none">three</p>`, "one two"},
		"after what is hidden":   {`<p hidden>zero</p>one <b>two</b>`, "one two"},
		"round what is hidden":   {`one <i style="display: none">and</i><b>two</b>`, "one two"},
		"with nothing to select": {`<script>const some = "code";</script>`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<div id="box">`+c.page+`</div><p>after</p>`)
			s.window()()

			got := s.eval(`getSelection().selectAllChildren(document.getElementById("box")); getSelection().toString().trim()`)

			assert.Equal(t, c.want, got)
			assert.Equal(t, "box", s.eval(`getSelection().anchorNode.id`))
		})
	}
}
