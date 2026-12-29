package web_test

import (
	"strings"
	"testing"

	"github.com/lantervale/light/internal/web"
)

const (
	dot    = `<symbol id="dot" viewBox="0 0 16 16"><path d="M0 0h16v16H0z"></path></symbol>`
	sprite = `<svg id="sprite" style="display: none">` + dot + `</svg>`
)

// iconOf is what ui draws of the svg element icon of a page, with scripts
// or without.
func iconOf(page string, scripts bool) string {
	loader := &web.Loader{Frame: &web.Frame{}, Scripts: scripts}

	return loader.Local("https://site.test/", page, web.Links{}).Doc.ByID("icon").Markup()
}

func TestAnSvgIsDrawnWithWhatItRefersToElsewhereInThePage(t *testing.T) {
	fades := `<linearGradient id="fades"><stop id="end" stop-color="red"></stop></linearGradient>`
	for _, c := range []struct{ name, page, want string }{
		{"a use of a symbol", sprite + `<svg id="icon"><use href="#dot"/></svg>`, dot},
		{"by the older attribute", sprite + `<svg id="icon"><use xlink:href="#dot"/></svg>`, dot},
		{"a symbol that comes after", `<svg id="icon"><use href="#dot"/></svg>` + sprite, dot},
		{"a fill", `<svg>` + fades + `</svg><svg id="icon"><rect fill="url(#fades)"/></svg>`, fades},
		{"a fill in quotes, in a style", `<svg>` + fades + `</svg><svg id="icon"><rect style="fill: url('#fades')"/></svg>`,
			fades},
		{"what the symbol refers to in turn", `<svg>` + fades + `</svg><svg><symbol id="lit"><rect fill="url(#fades)"/>` +
			`</symbol></svg><svg id="icon"><use href="#lit"/></svg>`, fades},
	} {
		for _, scripts := range []bool{false, true} {
			if got := iconOf(c.page, scripts); strings.Count(got, c.want) != 1 {
				t.Errorf("%s, scripts %v: %s is drawn, want %s in it once", c.name, scripts, got, c.want)
			}
		}
	}
}

func TestAnSvgIsDrawnWithNothingItDoesNotNeed(t *testing.T) {
	for _, c := range []struct{ name, page, want string }{
		{"its own symbol", `<svg id="icon">` + dot + `<use href="#dot"/></svg>`, dot + `<use href="#dot"></use>`},
		{"no such id", sprite + `<svg id="icon"><use href="#none"/></svg>`, `<use href="#none"></use>`},
		{"an element of the page", `<p id="words">words</p><svg id="icon"><use href="#words"/></svg>`,
			`<use href="#words"></use>`},
		{"a link", sprite + `<svg id="icon"><a href="#dot"></a></svg>`, `<a href="#dot"></a>`},
		{"the svg that holds it", `<svg id="icon"><g><use href="#icon"/></g></svg>`,
			`<g><use href="#icon"></use></g>`},
		{"another file", sprite + `<svg id="icon"><use href="icons.svg#dot"/></svg>`,
			`<use href="icons.svg#dot"></use>`},
	} {
		if got := iconOf(c.page, true); got != c.want {
			t.Errorf("%s: %s is drawn, want %s", c.name, got, c.want)
		}
	}
}

func TestSymbolsThatReferToEachOtherAreEachGivenOnce(t *testing.T) {
	round := `<svg><symbol id="a"><use href="#b"/></symbol><symbol id="b"><use href="#a"/></symbol></svg>`

	got := iconOf(round+`<svg id="icon"><use href="#a"/></svg>`, true)

	for _, symbol := range []string{`<symbol id="a">`, `<symbol id="b">`} {
		if strings.Count(got, symbol) != 1 {
			t.Errorf("%s holds %s %d times", got, symbol, strings.Count(got, symbol))
		}
	}
}

func TestAnIconFollowsItsSymbol(t *testing.T) {
	loader := &web.Loader{Frame: &web.Frame{}, Scripts: true}
	page := loader.Local("https://site.test/", sprite+`<svg id="icon"><use id="use" href="#dot"/></svg>
		<div id="late"></div>`, web.Links{})
	tree := page.Tree
	drawn := func() string {
		tree.Redraw()
		return page.Doc.ByID("icon").Markup()
	}
	symbol := tree.ByID("dot")
	path := symbol.FirstChild

	if got := drawn(); !strings.Contains(got, `d="M0 0h16v16H0z"`) {
		t.Fatalf("the icon is drawn as %s", got)
	}

	tree.SetAttr(path, "d", "M1 1h2v2z")
	if got := drawn(); !strings.Contains(got, `d="M1 1h2v2z"`) {
		t.Errorf("once its symbol changed the icon is drawn as %s", got)
	}

	tree.Remove(symbol.Parent)
	if got := drawn(); strings.Contains(got, "symbol") {
		t.Errorf("once its symbol is gone the icon is drawn as %s", got)
	}

	tree.Insert(tree.ByID("late"), symbol.Parent, nil)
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
	tree.Redraw()

	icon := page.Doc.ByID("icon")
	if icon == nil {
		t.Fatal("an svg that a script made is not shown")
	}
	if got := icon.Markup(); !strings.Contains(got, `d="M0 0h16v16H0z"`) {
		t.Errorf("an svg that a script made is drawn as %q", got)
	}
}
