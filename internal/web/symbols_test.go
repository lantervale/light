package web_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

const (
	dot    = `<symbol id="dot" viewBox="0 0 16 16"><path d="M0 0h16v16H0z"></path></symbol>`
	sprite = `<svg id="sprite" style="display: none">` + dot + `</svg>`
)

// pictureOf is the picture that ui draws for the svg element icon of doc.
func pictureOf(t *testing.T, doc *ui.Document) string {
	t.Helper()
	doc.Layout(geom.V2(400, 300))
	icon := doc.ByID("icon")
	if icon == nil {
		t.Fatal("the page has no svg called icon")
	}

	address, _ := ui.PictureOf(icon)
	picture, err := url.PathUnescape(address)
	if err != nil {
		t.Fatal(err)
	}

	return picture
}

func TestAnSvgIsDrawnWithWhatItRefersToElsewhereInThePage(t *testing.T) {
	const fades = `<linearGradient id="fades"><stop id="end" stop-color="red"></stop></linearGradient>`

	for _, c := range []struct{ name, page, want string }{
		{"a use of a symbol", sprite + `<svg id="icon"><use href="#dot"/></svg>`, dot},
		{"by the older attribute", sprite + `<svg id="icon"><use xlink:href="#dot"/></svg>`, dot},
		{"a symbol that comes after", `<svg id="icon"><use href="#dot"/></svg>` + sprite, dot},
		{"a fill", `<svg>` + fades + `</svg><svg id="icon"><rect fill="url(#fades)"/></svg>`, fades},
	} {
		for _, scripts := range []bool{false, true} {
			loader := &web.Loader{Frame: &web.Frame{}, Scripts: scripts}
			doc := loader.Local("https://site.test/", c.page, web.Links{}).Doc

			if got := pictureOf(t, doc); strings.Count(got, c.want) != 1 {
				t.Errorf("%s, scripts %v: %s is drawn, want %s in it once", c.name, scripts, got, c.want)
			}
		}
	}
}

func TestAnIconFollowsItsSymbol(t *testing.T) {
	loader := &web.Loader{Frame: &web.Frame{}, Scripts: true}
	page := loader.Local("https://site.test/", sprite+`<svg id="icon"><use id="use" href="#dot"/></svg>
		<div id="late"></div>`, web.Links{})
	tree := page.Tree
	drawn := func() string { return pictureOf(t, page.Doc) }
	symbol := tree.ByID("dot")
	path := webdom.FirstChild(symbol)

	if got := drawn(); !strings.Contains(got, `d="M0 0h16v16H0z"`) {
		t.Fatalf("the icon is drawn as %s", got)
	}

	tree.SetAttr(path, "d", "M1 1h2v2z")
	if got := drawn(); !strings.Contains(got, `d="M1 1h2v2z"`) {
		t.Errorf("once its symbol changed the icon is drawn as %s", got)
	}

	tree.Remove(webdom.Parent(symbol))
	if got := drawn(); strings.Contains(got, "symbol") {
		t.Errorf("once its symbol is gone the icon is drawn as %s", got)
	}

	tree.Insert(tree.ByID("late"), webdom.Parent(symbol), nil)
	if got := drawn(); !strings.Contains(got, `d="M1 1h2v2z"`) {
		t.Errorf("once its symbol came the icon is drawn as %s", got)
	}

	tree.SetAttr(tree.ByID("use"), "href", "#other")
	if got := drawn(); strings.Contains(got, "symbol") {
		t.Errorf("once it names another the icon is drawn as %s", got)
	}

	tree.SetAttr(symbol, "id", "other")
	if got := drawn(); !strings.Contains(got, `<symbol id="other"`) {
		t.Errorf("once its symbol has that name the icon is drawn as %s", got)
	}
}

func TestAnSvgAScriptMakesIsDrawn(t *testing.T) {
	loader := &web.Loader{Frame: &web.Frame{}, Scripts: true}
	page := loader.Local("https://site.test/", `<div id="box"></div>`, web.Links{})
	tree := page.Tree
	made := tree.Element("svg", "svg")
	path := tree.Element("path", "svg")

	tree.SetAttr(made, "id", "icon")
	tree.SetAttr(path, "d", "M0 0h16v16H0z")
	tree.Insert(made, path, nil)
	tree.Insert(tree.ByID("box"), made, nil)

	if got := pictureOf(t, page.Doc); !strings.Contains(got, `d="M0 0h16v16H0z"`) {
		t.Errorf("an svg that a script made is drawn as %q", got)
	}
}
