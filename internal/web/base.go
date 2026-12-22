package web

import (
	"net/url"
	"strings"
	"sync/atomic"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// references is where a page's references are read from when that is not
// its own address. A script changes it on the frame, while the page's
// pictures, fonts and sheets are asked for on other goroutines.
type references struct {
	// holder is what those of the document that holds a srcdoc are read
	// from, nil for a page with an address of its own.
	holder *url.URL
	// written is what the page's base element says, nil for none.
	written atomic.Pointer[url.URL]
}

// address is where the references are read from, nil for the page's own
// address.
func (r *references) address() *url.URL {
	if r == nil {
		return nil
	}
	if written := r.written.Load(); written != nil {
		return written
	}
	return r.holder
}

// follow has the references read from what element, the page's base
// element or nil, says, its href read from own when there is no holder.
func (r *references) follow(element *html.Node, own *url.URL) {
	fallback := own
	if r.holder != nil {
		fallback = r.holder
	}
	r.written.Store(baseOf(element, fallback))
}

// baseOf is the address a base element gives, nil for one that gives
// none, as with an address that holds its own data or a script.
func baseOf(element *html.Node, fallback *url.URL) *url.URL {
	if element == nil || fallback == nil {
		return nil
	}

	href, _ := plainAttr(element, "href")
	address, err := fallback.Parse(strings.TrimSpace(href))
	if err != nil || address.Scheme == "data" || address.Scheme == "javascript" {
		return nil
	}

	return address
}

// isBaseWithHref reports whether n is a base element that says where
// references are read from.
func isBaseWithHref(n *html.Node) bool {
	_, has := plainAttr(n, "href")
	return has && isBase(n)
}

// firstBase is the first such element of a page not built yet, nil for
// none: one in a template is not of the page.
func firstBase(root *html.Node) *html.Node {
	return firstUnder(root, func(n *html.Node) bool { return isBaseWithHref(n) && !inTemplate(n) })
}

func inTemplate(n *html.Node) bool {
	for at := n.Parent; at != nil; at = at.Parent {
		if at.DataAtom == atom.Template {
			return true
		}
	}
	return false
}

// References is where the page's references are read from: what its base
// element says, else its own address.
func (p *Page) References() *url.URL {
	if at := p.Rebased(); at != nil {
		return at
	}
	return p.Base
}

// Rebased is References for a page whose references are not read from
// its own address, nil for another.
func (p *Page) Rebased() *url.URL { return p.references.address() }
