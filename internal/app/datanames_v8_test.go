//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
)

// dataNamed uses, for itself, the data- attributes by which ember's own screens
// have windows and emoji names.
const dataNamed = `<title>Names</title><style>
	dialog { position: absolute; left: 40px; top: 40px; margin: 0; width: 200px; height: 100px; }
	</style>
	<dialog open id="box" data-resizable><div id="bar" data-window-bar>Title
	<button id="shut" data-window-action="close">x</button></div></dialog>
	<input id="field" data-shortcodes style="position: absolute; top: 200px">
	<script>const placed = () => {
		const box = document.getElementById("box"), at = box.getBoundingClientRect();
		return [box.open, at.left, at.top, at.width, at.height, box.cloneNode().outerHTML].join(" ");
	};
	const before = placed();
	const unmoved = () => placed() === before ? "same" : placed();</script>`

func dataNamedPage(t *testing.T) *shown {
	t.Helper()
	_, transport := framingOf(t, map[string]answer{"site.test/": page(dataNamed)})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.visit("https://site.test/")
	s.running("")

	return s
}

func (s *shown) dragTo(from, to geom.Vec2) {
	s.in.SetMouse(from)
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, true)
	s.frame()
	s.in.SetMouse(to)
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, false)
	s.frame()
	s.frame()
}

func TestAPagesOwnDataNamesMakeNoWindowOfItsDialog(t *testing.T) {
	s := dataNamedPage(t)
	bar := s.inPage("bar")

	s.dragTo(bar, bar.Add(geom.V2(60, 50)))
	assert.Equal(t, "same", s.within("", `unmoved()`), "after a drag of its bar")

	s.clickAt(s.inPage("shut"))
	assert.Equal(t, "same", s.within("", `unmoved()`), "after a click on its button")
}

func TestAPagesFieldKeepsAnEmojiNameAsTyped(t *testing.T) {
	s := dataNamedPage(t)
	s.clickAt(s.inPage("field"))

	for _, r := range ":fire:" {
		s.in.AddText(r)
		s.frame()
	}
	s.frame()

	assert.Equal(t, ":fire:", s.within("", `document.getElementById("field").value`))
}
