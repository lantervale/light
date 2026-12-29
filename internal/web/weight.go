package web

import (
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
	"github.com/lantervale/light/pkg/httpcache"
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

// OneOfItsKind reports whether the page could not be made again as it is: the reader filled in
// a field of it, or it answered a form, which is never sent again without the reader, and the
// answer is not kept.
func (p *Page) OneOfItsKind() bool { return p.filled || p.posted && p.answer == nil }

// Posted reports whether the page answered a form sent with a POST.
func (p *Page) Posted() bool { return p.posted }

// SentAnswer is what the page is made of where it answers a form sent with a POST, nil for
// another, and for one that its site would have stored nowhere (Cache-Control: no-store).
func (p *Page) SentAnswer() *fetch.Answer { return p.answer }

func sentAnswer(answer *fetch.Answer) *fetch.Answer {
	if !answer.Posted || httpcache.NoStore(answer.Header) {
		return nil
	}

	return answer
}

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
