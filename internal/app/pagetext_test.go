package app //nolint:testpackage // the text read of a page is not shown outside

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/web"
)

// TestNoReaderIsGivenWhatAPageNeverShows reads a page as the find, the translation, the
// copy as Markdown and the model do, with a word in each place a page never shows.
func TestNoReaderIsGivenWhatAPageNeverShows(t *testing.T) {
	const markup = `<head><title>unseen</title><style>.unseen { color: red }</style></head><body>` +
		`<p>first words</p><script>let unseen = 1</script><style>p { --unseen: 1 }</style>` +
		`<template><p>unseen</p></template><noscript><p>unseen</p></noscript>` +
		`<iframe>unseen</iframe><canvas>unseen</canvas>` +
		`<video>unseen</video><audio>unseen</audio><object>unseen</object>` +
		`<svg><title>unseen</title><text>unseen</text></svg><p>last words</p>`

	loader := &web.Loader{Frame: &web.Frame{}, Scripts: true}
	doc := loader.Local("https://site.test/", markup, web.Links{}).Doc
	doc.Layout(geom.V2(600, 400))

	texts, _ := blocks(doc)
	assert.Equal(t, "first words last words", strings.Join(texts, " "), "the text read")

	var translated []string
	for _, p := range wordingsOf(doc) {
		translated = append(translated, strings.Join(p.original, ""))
	}
	assert.Equal(t, "first words last words", strings.Join(translated, " "), "the passages translated")

	paragraphs := doc.Body().Children()
	first, last := paragraphs[0].Children()[0], paragraphs[len(paragraphs)-1].Children()[0]
	doc.Select(ui.Position{Node: first}, ui.Position{Node: last, Offset: len("last words")})
	assert.Equal(t, "first words\n\nlast words", markdownOf(doc, doc.Selection()), "the copy as Markdown")
}
