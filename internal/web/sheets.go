package web

import (
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// Styled is one stylesheet of a page as it was loaded: the sheet the
// Document has of a style element or of a link, and the text it was
// read from.
type Styled struct {
	Sheet *ui.Sheet
	Text  string
	// Lost is why a link's sheet could not be had, nil for one that came: the one it has is empty.
	Lost error
}

// Sheets are the stylesheets the page was loaded with, by the style
// element or the link each is of.
func (t *Tree) Sheets() map[*webdom.Node]Styled { return t.b.styled }

// style gives doc the page's sheets one by one, in their order, so
// each can be changed apart once scripts run; each was parsed where its
// text arrived, so the Document parses nothing here.
func (b *builder) style(doc *ui.Document) {
	b.styled = make(map[*webdom.Node]Styled, len(b.sheets))
	for _, sheet := range b.sheets {
		b.styled[sheet.node] = Styled{Sheet: css.AddPrepared(doc, sheet.prepared), Text: sheet.text, Lost: sheet.lost}
	}
}
