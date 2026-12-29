package devtools

import (
	"strconv"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// cacheStrip is the row above the table: what the caches listed hold together and how many they
// are, then one bar with a block for each, as wide as what it holds.
type cacheStrip struct {
	node, held, count, bar *ui.Node
	blocks                 map[string]*cacheBlock
}

// cacheBlock is a cache in the bar, whose elements stay from one look to the next.
type cacheBlock struct {
	node, label *ui.Node
}

func newCacheStrip() *cacheStrip {
	s := &cacheStrip{
		held:   html.Span(ui.ID("dt-caches-held")),
		count:  html.Span(ui.ID("dt-caches-count")),
		bar:    html.Div(ui.ID("dt-caches-blocks")),
		blocks: map[string]*cacheBlock{},
	}
	s.node = html.Div(
		ui.ID("dt-caches-strip"),
		html.Div(ui.Class("dt-caches-total"), s.held, s.count),
		s.bar,
	)

	return s
}

// say shows the caches listed, in the order of the table.
func (s *cacheStrip) say(listed []Cache) {
	held := 0
	var blocks []*ui.Node
	for _, cache := range listed {
		bytes := cache.sum().Bytes
		if bytes == 0 {
			continue
		}
		held += bytes
		blocks = append(blocks, s.block(cache, bytes))
	}

	setText(s.held, keptBytes(held))
	setText(s.count, counted(len(listed), "cache"))
	refill(s.bar, blocks)
}

func (s *cacheStrip) block(cache Cache, bytes int) *ui.Node {
	is := knownAs(cache)
	b := s.blocks[is.id]
	if b == nil {
		b = &cacheBlock{label: html.Span(ui.Class("dt-block-label"))}
		b.node = html.Div(
			ui.ID("dt-cache-"+is.id+"-block"),
			ui.Class("dt-block", "dt-tight"),
			b.label,
		)
		s.blocks[is.id] = b
	}

	says := is.name + " " + keptBytes(bytes)
	setText(b.label, says)
	b.node.SetAttr("title", says)
	css.SetStyle(b.node, "flex-grow: "+strconv.Itoa(bytes)+"; background: "+is.colour)

	return b.node
}

// fit shows the label of each block that is wide enough for it, as doc last laid them out.
func (s *cacheStrip) fit(doc *ui.Document) {
	for _, b := range s.blocks {
		around := doc.BorderBox(b.node).W
		label := doc.BorderBox(b.label).W
		toggle(b.node, "dt-tight", label == 0 || label > around)
	}
}

// choose outlines the block of the cache of id.
func (s *cacheStrip) choose(id string) {
	for of, b := range s.blocks {
		toggle(b.node, "chosen", of == id)
	}
}

// refill has n hold children, and touches nothing where it does.
func refill(n *ui.Node, children []*ui.Node) {
	shown := n.Children()
	same := len(shown) == len(children)
	for i := 0; same && i < len(children); i++ {
		same = shown[i] == children[i]
	}
	if !same {
		fill(n, children...)
	}
}
