package web

import "github.com/lantervale/light/internal/webdom"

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
