package web //nolint:testpackage // uses the package's unexported test helpers (built)

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAPageInQuirksModeLooksAsInChrome holds what Chrome 159 computes for the same pages.
func TestAPageInQuirksModeLooksAsInChrome(t *testing.T) {
	const dressed = `<style>
		body {
			font: italic small-caps bold 20px/40px serif;
			text-align: center;
			white-space: pre;
		}
	</style>`
	const right = `<style>* { text-align: right }</style>`
	const rightByLayer = `<style>@layer own { table { text-align: right } }</style>`
	for name, c := range map[string]struct{ page, property, quirks, today string }{
		"a table's letters":           {dressed + `<table id="it"></table>`, "font-size", "16px", "20px"},
		"their weight":                {dressed + `<table id="it"></table>`, "font-weight", "400", "700"},
		"their style":                 {dressed + `<table id="it"></table>`, "font-style", "normal", "italic"},
		"its lines":                   {dressed + `<table id="it"></table>`, "line-height", "normal", "40px"},
		"its spaces":                  {dressed + `<table id="it"></table>`, "white-space-collapse", "collapse", "preserve"},
		"where its text stands":       {dressed + `<table id="it"></table>`, "text-align", "start", "center"},
		"a table the page aligns":     {right + `<table id="it"></table>`, "text-align", "right", "right"},
		"by a layer of the page's":    {rightByLayer + `<table id="it"></table>`, "text-align", "right", "right"},
		"a field's box":               {`<input id="it">`, "box-sizing", "border-box", "content-box"},
		"a text area's box":           {`<textarea id="it"></textarea>`, "box-sizing", "border-box", "content-box"},
		"an image button's box":       {`<input id="it" type="image">`, "box-sizing", "content-box", "content-box"},
		"under a form":                {`<form id="it"></form>`, "margin-bottom", "16px", "0px"},
		"beside a picture":            {`<img id="it" align="LEFT">`, "margin-right", "3px", "0px"},
		"before a picture":            {`<img id="it" align="right">`, "margin-left", "3px", "0px"},
		"a picture with an hspace":    {`<img id="it" align="left" hspace="10">`, "margin-right", "10px", "10px"},
		"a picture on no side at all": {`<img id="it">`, "margin-right", "0px", "0px"},
	} {
		t.Run(name, func(t *testing.T) {
			for doctype, want := range map[string]string{old: c.quirks, "<!DOCTYPE html>": c.today} {
				doc, _ := built(t, doctype+c.page, nil)
				doc.Layout(geom.V2(1024, 600))
				it := doc.ByID("it")
				require.NotNil(t, it)

				got, _ := css.ComputedValue(doc, it, c.property)

				assert.Equal(t, want, got, doctype)
			}
		})
	}
}

// TestATableInACenterStandsAtItsLeftInQuirksMode is the list of Hacker News.
func TestATableInACenterStandsAtItsLeftInQuirksMode(t *testing.T) {
	doc, _ := built(t, `<style>body { margin: 0 } table { border-spacing: 0 } td { padding: 0 }</style>
		<center><table id="outer" width="600"><tr><td>
			<table id="inner"><tr><td>text</td></tr></table>
		</td></tr></table></center>`, nil)
	doc.Layout(geom.V2(1024, 600))

	outer := boxAt(t, doc, doc.ByID("outer"))
	inner := boxAt(t, doc, doc.ByID("inner"))

	assert.InDelta(t, outer.X, inner.X, 0.1)
}
