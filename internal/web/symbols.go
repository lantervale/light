package web

import (
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// lent is what an svg element refers to outside itself, by its id: node is
// nil when the page has nothing of SVG by that id.
type lent struct {
	id   string
	node *html.Node
}

// addressed finds the ids a value refers to as url(#id), in quotes or
// without.
var addressed = regexp.MustCompile(`url\(\s*["']?#([^"')\s]+)["']?\s*\)`)

// referred are the ids an element of SVG refers to in the page: by the
// href of any but a link, and by url(#id) in an attribute, its style too.
func referred(n *html.Node) []string {
	var ids []string
	for _, a := range n.Attr {
		_, _, name := AttrName(a)
		if id, here := strings.CutPrefix(a.Val, "#"); here && name == "href" && n.Data != "a" {
			ids = append(ids, id)
			continue
		}
		if !strings.Contains(a.Val, "url(") {
			continue
		}
		for _, found := range addressed.FindAllStringSubmatch(a.Val, -1) {
			ids = append(ids, found[1])
		}
	}

	return ids
}

// borrowed is what the svg element n refers to outside itself, then what
// that refers to in turn, each once: byID finds an element of the page.
func borrowed(n *html.Node, byID func(string) *html.Node) []lent {
	var all []lent
	met := map[string]bool{}

	var look func(*html.Node)
	look = func(from *html.Node) {
		eachElement(from, func(c *html.Node) {
			for _, id := range referred(c) {
				if met[id] {
					continue
				}
				met[id] = true
				to := byID(id)
				if to == nil || to.Namespace != svgNamespace {
					all = append(all, lent{id: id})
					continue
				}
				if isIn(to, n) || isIn(n, to) || slices.ContainsFunc(all, func(l lent) bool { return isIn(to, l.node) }) {
					continue
				}
				all = append(all, lent{id: id, node: to})
				look(to)
			}
		})
	}
	look(n)

	return all
}

// isIn reports whether n is above or in it.
func isIn(n, above *html.Node) bool {
	for ; n != nil; n = n.Parent {
		if n == above {
			return true
		}
	}

	return false
}

// svgMarkup is what the svg element n is drawn from: what it holds, and what
// it borrows as definitions, which draw nothing by themselves.
func svgMarkup(n *html.Node, borrows []lent) string {
	var b strings.Builder
	b.WriteString(drawing(n))
	for _, l := range borrows {
		if l.node == nil {
			continue
		}
		b.WriteString("<defs>")
		_ = html.Render(&b, l.node)
		b.WriteString("</defs>")
	}

	return b.String()
}

// svgPicture is the markup of the svg element n as the page is built, and
// the page's tree notes what it borrows.
func (b *builder) svgPicture(n *html.Node) string {
	byID := func(id string) *html.Node { return b.svgByID(n, id) }
	if b.tree != nil && b.tree.root != nil {
		byID = b.tree.ByID
	}
	borrows := borrowed(n, byID)
	if b.tree != nil {
		b.tree.borrow(n, borrows)
	}

	return svgMarkup(n, borrows)
}

// svgByID is the first element by that id of the page n is in, whose ids
// are read once, for the first svg element that asks.
func (b *builder) svgByID(n *html.Node, id string) *html.Node {
	if b.svgIDs == nil {
		b.svgIDs = map[string]*html.Node{}
		top := n
		for top.Parent != nil {
			top = top.Parent
		}
		eachElement(top, func(c *html.Node) {
			if name := IDOf(c); name != "" && b.svgIDs[name] == nil {
				b.svgIDs[name] = c
			}
		})
	}

	return b.svgIDs[id]
}

// borrow notes what the svg element n borrows, to draw it again when that
// changes.
func (t *Tree) borrow(n *html.Node, borrows []lent) {
	if len(borrows) == 0 {
		delete(t.borrowers, n)
		return
	}
	if t.borrowers == nil {
		t.borrowers = map[*html.Node][]lent{}
	}
	t.borrowers[n] = borrows
}

// outdated are the svg elements that borrow something of the page which
// changed since the last Redraw, came or went.
func (t *Tree) outdated() []*html.Node {
	if len(t.borrowers) == 0 || t.changes == t.redrawn {
		return nil
	}

	var all []*html.Node
	for n, borrows := range t.borrowers {
		if t.shown[n] == nil {
			delete(t.borrowers, n)
			continue
		}
		if slices.ContainsFunc(borrows, t.moved) {
			all = append(all, n)
		}
	}

	return all
}

// moved reports whether what l names is another element of the page than it
// was, or was changed since the last Redraw.
func (t *Tree) moved(l lent) bool {
	now := t.ByID(l.id)
	if now != nil && now.Namespace != svgNamespace {
		now = nil
	}

	return now != l.node || slices.ContainsFunc(t.edited, func(svg *html.Node) bool { return isIn(now, svg) })
}
