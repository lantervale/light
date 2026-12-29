package look_test

import (
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/look"
)

func TestADocumentGivenTheLookSaysNothingWrong(t *testing.T) {
	doc := ui.NewDocument(look.Default(), ui.BrowserSheets())

	if len(doc.DefaultSheets()) == 0 {
		t.Error("the Document was given no set")
	}
	if warns := doc.Warnings(); len(warns) > 0 {
		t.Errorf("the sets warn: %v", warns)
	}
}

func TestAnElementLooksAsHTMLSaysBeforeAnySheet(t *testing.T) {
	heading := html.H1(ui.Text("Vaults"))
	hidden := html.P(ui.Attr("hidden", ""), ui.Text("unseen"))
	button := html.Button(ui.Text("Go"))
	doc := pageOf("", heading, hidden, button)

	expect(t, doc, heading, map[string]string{
		"display":     "block",
		"font-size":   "32px",
		"font-weight": "700",
	})
	expect(t, doc, hidden, map[string]string{"display": "none"})
	expect(t, doc, button, map[string]string{"border-top-style": "solid"})
}

func TestAFieldOfAPageDoesNotTakeItsParentsIndent(t *testing.T) {
	field := html.Input()
	doc := pageOf("body { text-indent: 20px }", field)

	expect(t, doc, field, map[string]string{"text-indent": "0px"})
}

func TestAFieldTheKeyboardIsOnShowsARing(t *testing.T) {
	field := html.Input()
	doc := pageOf("", field)

	window := platform.NewWindow(platform.Size(800, 600))
	window.Add(doc)
	world := ember.New().AddEntities(window)

	doc.Focus(field)
	world.RunFrames(2)

	expect(t, doc, field, map[string]string{
		"outline-style": "solid",
		"outline-width": "2px",
	})
}

func pageOf(sheet string, content ...*ui.Node) *ui.Document {
	doc := ui.NewDocument(
		look.Default(),
		ui.BrowserSheets(),
		css.CSS(sheet),
	)
	doc.Body().Append(content...)
	doc.Layout(geom.V2(800, 600))

	return doc
}

func expect(t *testing.T, doc *ui.Document, element *ui.Node, values map[string]string) {
	t.Helper()
	for property, want := range values {
		got, _ := css.ComputedValue(doc, element, property)
		if got != want {
			t.Errorf("the %s of <%s> is %q, want %q", property, element.TagName(), got, want)
		}
	}
}
