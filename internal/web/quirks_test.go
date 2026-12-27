package web //nolint:testpackage // uses the package's unexported test helpers (built, box)

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheOldDoctypesArePagesInQuirksMode(t *testing.T) {
	quirks := []string{
		"",
		"<!-- a comment -->",
		"<!DOCTYPE svg>",
		`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.0 Transitional//EN">`,
		`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.0 Transitional//EN" "http://www.w3.org/TR/REC-html40/loose.dtd">`,
		`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN">`,
		`<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML//EN">`,
		`<!DOCTYPE HTML PUBLIC "-/W3C/DTD HTML 4.0 Transitional/EN">`,
		`<!DOCTYPE html SYSTEM "http://www.ibm.com/data/dtd/v11/ibmxhtml1-transitional.dtd">`,
	}
	today := []string{
		"<!DOCTYPE html>",
		"<!-- before --><!doctype HTML>",
		`<!DOCTYPE html SYSTEM "about:legacy-compat">`,
		`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01 Transitional//EN" "http://www.w3.org/TR/html4/loose.dtd">`,
		`<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN">`,
		`<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd">`,
	}

	inQuirks := func(doctype string) bool {
		tree := &Tree{b: &builder{}}

		return Quirks(tree.Parsed(doctype + "<p>text"))
	}

	for _, doctype := range quirks {
		assert.True(t, inQuirks(doctype), doctype)
	}
	for _, doctype := range today {
		assert.False(t, inQuirks(doctype), doctype)
	}
}

const (
	oneBox    = `<img style="width:50px;height:20px">`
	fiveBoxes = oneBox + oneBox + oneBox + oneBox + oneBox
	old       = `<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.0 Transitional//EN">`
)

// cellPage is a table 200 wide whose one cell, written with attributes,
// holds content.
func cellPage(doctype, attributes, content string) string {
	const sheet = `<style>
		body { margin: 0 }
		table { border-spacing: 8px }
		td { padding: 20px }
		.kept { white-space: pre-wrap }
	</style>`

	return doctype + sheet +
		`<table style="width:200px"><tr><td id="cell" ` + attributes + `>` + content + `</td></tr></table>`
}

func TestThePicturesOfACellStayOnOneLineInQuirksMode(t *testing.T) {
	const whole = 5 * 50
	for name, c := range map[string]struct {
		page string
		held bool
	}{
		"pictures side by side":        {cellPage(old, "", fiveBoxes), true},
		"no doctype":                   {cellPage("", "", fiveBoxes), true},
		"spaces between":               {cellPage(old, "", oneBox+"\n"+oneBox+" "+oneBox+oneBox+oneBox), true},
		"pictures in links":            {cellPage(old, "", `<a href="/a">`+oneBox+oneBox+`</a>`+oneBox+oneBox+oneBox), true},
		"a cell that keeps its spaces": {cellPage(old, `class="kept"`, oneBox+"\n"+oneBox+oneBox+oneBox+oneBox+oneBox), true},
		"a doctype of today":           {cellPage("<!DOCTYPE html>", "", fiveBoxes), false},
		"text beside them":             {cellPage(old, "", "text "+fiveBoxes), false},
		"a width on the cell":          {cellPage(old, `width="100"`, fiveBoxes), false},
		"a width in the cell's CSS":    {cellPage(old, `style="width: 100px"`, fiveBoxes), false},
	} {
		t.Run(name, func(t *testing.T) {
			doc, _ := built(t, c.page, nil)
			doc.Layout(geom.V2(1024, 600))

			width := box(t, doc, "cell").W
			if c.held {
				assert.GreaterOrEqual(t, width, float32(whole))
				return
			}
			assert.Less(t, width, float32(whole))
		})
	}
}

func TestAHeldCellKeepsItsSpacesAndLinesAsWritten(t *testing.T) {
	for _, kept := range []string{"pre", "pre-wrap"} {
		page := cellPage(old, `style="white-space: `+kept+`"`, oneBox+oneBox+"\n"+oneBox+oneBox+oneBox)
		doc, _ := built(t, page, nil)
		doc.Layout(geom.V2(1024, 600))
		boxes := doc.ByID("cell").Children()

		first := boxAt(t, doc, boxes[0])
		second := boxAt(t, doc, boxes[1])
		third := boxAt(t, doc, boxes[3])
		last := boxAt(t, doc, boxes[5])

		assert.InDelta(t, first.Y, second.Y, 0.1, kept)
		assert.Greater(t, third.Y, first.Y, "%s: the line break stays", kept)
		assert.InDelta(t, third.Y, last.Y, 0.1, "%s: the three after it are on one line", kept)
	}
}

func boxAt(t *testing.T, doc *ui.Document, n *ui.Node) geom.Rect {
	t.Helper()
	at, shown := doc.BoxOf(n)
	require.True(t, shown)

	return at
}

func TestACellInQuirksModeGetsNothingAPageCanFind(t *testing.T) {
	doc, _ := built(t, cellPage(old, `class="menu"`, fiveBoxes), nil)
	doc.Layout(geom.V2(1024, 600))
	cell := doc.ByID("cell")
	require.NotNil(t, cell)

	assert.Empty(t, cell.Style())
	_, styled := cell.Attr("style")
	assert.False(t, styled)
	assert.True(t, cell.HasClass("menu"))
}
