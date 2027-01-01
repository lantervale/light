package dom

import (
	"github.com/lantervale/light/internal/webdom"
)

// writtenLink is a link written in the page, and why its sheet was lost, nil for one that came.
type writtenLink struct {
	element *webdom.Node
	lost    error
}

// writtenLinks are the links the page came with, by the script after which each is told of its sheet:
// the first that follows it and waits for nothing, as in Chrome, and nil for those none follows.
func (r *Runtime) writtenLinks() map[*webdom.Node][]writtenLink {
	waits := map[*webdom.Node]bool{}
	for _, s := range r.page.Scripts {
		if s.Node != nil {
			waits[s.Node] = s.Deferred || s.Async
		}
	}

	sheets := r.tree.Sheets()
	after := map[*webdom.Node][]writtenLink{}
	var met []writtenLink
	walk(r.tree.Root(), func(n *webdom.Node) bool {
		if styled, has := sheets[n]; has && links(n) {
			met = append(met, writtenLink{element: n, lost: styled.Lost})
		}
		if later, runs := waits[n]; runs && !later {
			after[n], met = met, nil
		}
		return true
	})
	after[nil] = met

	return after
}

// tellLinks tells links that their sheets came, or were lost.
func (r *Runtime) tellLinks(links []writtenLink) {
	for _, link := range links {
		if r.closed {
			return
		}
		if link.lost == nil {
			r.fire(link.element, "load", nil)
			continue
		}

		href, _ := attribute(link.element, "href")
		r.say("warn", "A stylesheet was not loaded: "+link.lost.Error()+".", r.resolve(href))
		r.fire(link.element, "error", nil)
	}
}
