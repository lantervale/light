package web

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPageWeighsItsElementsAndItsText(t *testing.T) {
	loader := &Loader{Frame: &Frame{}}
	page := func(markup string) *Page { return loader.Local("https://site.test/", markup, Links{}) }
	empty := page("")

	ten := page(strings.Repeat("<p>", 10)).Weight() - empty.Weight()

	assert.EqualValues(t, 10*(ElementWeight+len("<p>")), ten)
	assert.Zero(t, (&Page{Err: assert.AnError}).Weight())
	assert.EqualValues(t, 7, (&Page{Body: []byte("picture")}).Weight())
}
