package web //nolint:testpackage // the builder is unexported

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

// TestALineBreaksBetweenWordsWrittenWithoutSpaces has the lines of Chrome 159, in a box as narrow as
// the longest word.
func TestALineBreaksBetweenWordsWrittenWithoutSpaces(t *testing.T) {
	const lineHeight = 20
	for script, c := range map[string]struct {
		text  string
		lines float32
	}{
		"Thai":    {"ภาษาไทยไม่เว้นวรรคระหว่างคำ", 6},
		"Khmer":   {"ភាសាខ្មែរមិនមានចន្លោះ", 3},
		"Burmese": {"မြန်မာစာသည်စကားလုံး", 3},
		"Latin":   {"unspaced", 1},
	} {
		t.Run(script, func(t *testing.T) {
			doc, _ := built(t, `<div id="box" style="width: min-content; font: 20px/20px sans-serif">`+c.text+`</div>`, nil)

			doc.Layout(geom.V2(800, 600))

			height := box(t, doc, "box").H
			assert.InDelta(t, c.lines*lineHeight, height, 0.5)
		})
	}
}
