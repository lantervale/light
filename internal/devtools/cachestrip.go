package devtools

import (
	"math"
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
	for _, cache := range listed {
		held += cache.sum().Bytes
	}

	var blocks []*ui.Node
	for _, cache := range listed {
		bytes := cache.sum().Bytes
		if bytes == 0 {
			continue
		}
		blocks = append(blocks, s.block(cache, bytes, held))
	}

	setText(s.held, keptBytes(held))
	setText(s.count, counted(len(listed), "cache"))
	refill(s.bar, blocks)
}

// block is the block of cache, which holds bytes of the held of all.
func (s *cacheStrip) block(cache Cache, bytes, held int) *ui.Node {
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
	css.SetStyle(b.node, "flex-grow: "+strconv.Itoa(blockShare(bytes, held))+"; background: "+is.colour)

	return b.node
}

// blockShare is how wide the block of bytes is, in thousandths of the bar. A count of bytes would be
// another style at each look, and ember keeps each style it read, up to thousands of them.
func blockShare(bytes, held int) int {
	const whole = 1000
	share := float64(bytes) / float64(held)

	return max(1, int(math.Round(share*whole)))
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
