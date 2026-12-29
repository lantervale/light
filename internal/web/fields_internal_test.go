package web

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAnOptionLeftIsFoundByItsValueWhereThePageChanged(t *testing.T) {
	loader := &Loader{Frame: &Frame{}}
	page := func(options string) *Page {
		return loader.Local("https://site.test/", `<select name="s">`+options+`</select>`, Links{})
	}
	was := page(`<option>tea<optgroup><option value="c">coffee</optgroup><option>water`)
	chooser := was.Doc.Body().Children()[0]
	was.Doc.SetSelected(chooser, 1)
	left := was.Fields()

	for options, want := range map[string]int{
		`<option>tea<option value="c">another name`: 1,
		`<option value="c">coffee<option>tea`:       0,
		`<option>tea<option selected>water`:         1,
	} {
		now := page(options)
		now.Fill(left)

		assert.Equal(t, want, now.Doc.Selected(now.Doc.Body().Children()[0]), options)
	}
}

func TestAPageAsItCameLeavesNoField(t *testing.T) {
	loader := &Loader{Frame: &Frame{}}
	page := loader.Local("https://site.test/", `<input value="a"><input type="checkbox" checked><textarea>
one
two</textarea><select><option disabled>pick<option>1<option>2</select><select><option>1<option selected>2</select>
<select multiple><option>1<option selected>2</select><select size="3"><option>1</select>`, Links{})

	assert.Empty(t, page.Fields())
}

func TestAllThatIsChosenInAListIsGivenBack(t *testing.T) {
	loader := &Loader{Frame: &Frame{}}
	page := func() *Page {
		return loader.Local("https://site.test/", `<select multiple><option>1<option selected>2<option>3</select>`, Links{})
	}
	was, now := page(), page()
	was.Doc.SetSelectedOptions(was.Doc.Body().Children()[0], 0, 2)

	now.Fill(was.Fields())

	assert.Equal(t, []int{0, 2}, now.Doc.SelectedOptions(now.Doc.Body().Children()[0]))
}

func TestAListTheReaderEmptiedStaysEmpty(t *testing.T) {
	loader := &Loader{Frame: &Frame{}}
	page := func() *Page {
		return loader.Local("https://site.test/", `<select multiple><option selected>1<option>2</select>`, Links{})
	}
	was, now := page(), page()
	was.Doc.SetSelectedOptions(was.Doc.Body().Children()[0])

	now.Fill(was.Fields())

	assert.Empty(t, now.Doc.SelectedOptions(now.Doc.Body().Children()[0]))
}
