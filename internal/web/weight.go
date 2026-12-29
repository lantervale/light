package web

import (
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// ElementWeight is about what an element of a page costs in memory, with its texts, its look
// and its place: as measured on pages of 100,000 to 400,000.
const ElementWeight = 6500

// Weight is about how much memory the page holds, in bytes, without its frames' documents.
// It walks the page.
func (p *Page) Weight() int64 {
	weight := int64(len(p.Source) + len(p.Body))
	if p.Doc == nil {
		return weight
	}

	eachElement(p.Doc.HTML(), func(*webdom.Node) { weight += ElementWeight })

	return weight
}

// OneOfItsKind reports whether fetching the page again would not give it back: it answered
// a form, which is never sent again without the reader, or the reader filled in a field of it.
func (p *Page) OneOfItsKind() bool { return p.posted || p.filled }

// followFields notes that the reader changes a field of the page, from now on. Those a
// script makes later are not followed: a page whose scripts ran is not kept.
func (p *Page) followFields() {
	filled := func() { p.filled = true }
	eachElement(p.Doc.HTML(), func(n *webdom.Node) {
		switch htmlName(n) {
		case webdom.Input, webdom.Select, webdom.Textarea:
			ui.On(n, ui.EventInput, filled)
			ui.On(n, ui.EventChange, filled)
		}
	})
}
