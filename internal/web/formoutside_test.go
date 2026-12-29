package web_test

import (
	"testing"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/web"
)

func TestAFieldNamesTheFormItIsInThoughNoPageHoldsIt(t *testing.T) {
	field := html.Input(ui.Attr("form", "outer"))
	form := html.Form(ui.ID("outer"), html.Div(field))

	assert.Same(t, form, web.FormOf(field))

	field.SetAttr("form", "other")
	assert.Nil(t, web.FormOf(field))
}
