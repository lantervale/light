package app //nolint:testpackage // where a page's words are is not shown outside

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// capitals is a page that shows its text in capitals, an "ß" as "SS".
func capitals(t *testing.T, text string) *ui.Document {
	t.Helper()
	doc := ui.NewDocument(css.CSS(`p { text-transform: uppercase }`))
	doc.Body().Append(html.P(ui.Text(text)))
	doc.Layout(geom.V2(600, 400))

	return doc
}

func TestTheFindMarksTheWordsWhereTheyShow(t *testing.T) {
	doc := capitals(t, "die straße hier")

	found := occurrences(doc, "hier")
	require.Len(t, found, 1)
	doc.Select(found[0].from, found[0].to)

	assert.Equal(t, "HIER", doc.Selection().Text)
}

func TestTheModelIsGivenTheWordsAsWritten(t *testing.T) {
	doc := capitals(t, "die straße hier")
	text := doc.Body().Children()[0].Children()[0]
	doc.Select(ui.Position{Node: text, Offset: 4}, ui.Position{Node: text, Offset: 11})
	require.Equal(t, "STRASSE", doc.Selection().Text)

	assert.Equal(t, "straße", markdownOf(doc, doc.Selection()))
}

func TestTheModelIsGivenNoCodeOfAScriptBetweenTheWords(t *testing.T) {
	doc := ui.NewDocument()
	first, last := html.P(ui.Text("one")), html.P(ui.Text("two"))
	doc.Body().Append(first, ui.Element("script", ui.Text("let a = 1")), last)
	doc.Layout(geom.V2(600, 400))

	doc.Select(ui.Position{Node: first.Children()[0]}, ui.Position{Node: last.Children()[0], Offset: 3})

	assert.Equal(t, "one\n\ntwo", markdownOf(doc, doc.Selection()))
}
