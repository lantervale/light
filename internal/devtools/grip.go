package devtools

import (
	"math"
	"strconv"
	"strings"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// grip is a divider the player drags to size what is beside it: a
// table's column, a pane.
type grip struct {
	// width is the width it sizes, set what a drag makes of it, keep
	// tells the screen once the drag ends, and reset gives it its own
	// width back at a double click.
	width func() int
	set   func(width int)
	keep  func()
	reset func()
	// left is whether it is on the left edge of what it sizes, which a
	// drag to the left widens.
	left bool
}

// followGrip has a divider follow the pointer from a press on it to the
// release, the width given back at a double click, and reports whether
// the pointer is busy with one. ui tells an element of no press and of
// no pointer that left it, so the pointer is read as for the handle.
func (p *Panel) followGrip(at geom.Vec2, down bool) bool {
	switch {
	case p.sizing != nil && !down:
		sized := p.sizing
		p.sizing = nil
		p.root.RemoveClass("sizing-columns")
		switch {
		case p.sizingMoved:
			p.gripTapped = nil
			sized.keep()
		case p.sizingTwice:
			p.gripTapped = nil
			sized.reset()
		default:
			p.gripTapped, p.gripTappedAt = sized, p.now()
		}
		return true
	case p.sizing != nil:
		if at.X != p.sizingFrom || p.sizingMoved {
			p.sizingMoved = true
			moved := int(math.Round(float64(at.X - p.sizingFrom)))
			if p.sizing.left {
				moved = -moved
			}
			p.sizing.set(p.sizingWidth + moved)
		}
		return true
	case down && !p.held:
		pressed := p.grips[p.doc.ElementAt(at)]
		p.pressedGrip = pressed != nil
		if pressed == nil {
			return false
		}
		p.sizingTwice = p.gripTapped == pressed && p.now()-p.gripTappedAt < twice
		p.sizing = pressed
		p.sizingFrom = at.X
		p.sizingWidth = pressed.width()
		p.sizingMoved = false
		p.root.AddClass("sizing-columns")
		return true
	}
	return false
}

// keptWidth is the width the screen keeps by key, 0 for none.
func (p *Panel) keptWidth(key string) int {
	if p.host.Width == nil {
		return 0
	}
	return p.host.Width(key)
}

// keepWidth has the screen keep width by key, 0 forgetting it.
func (p *Panel) keepWidth(key string, width int) {
	if p.host.SetWidth != nil {
		p.host.SetWidth(key, width)
	}
}

// edge is how a pane is sized by the divider on one of its edges: its
// own width, the least and the most it is dragged to, and whether the
// divider is on its left edge.
type edge struct {
	own, least, most int
	left             bool
}

// edgeGrip is the divider, named id, that sizes pane: the screen keeps
// the width by key, a double click gives the pane its own back.
func (p *Panel) edgeGrip(id, key string, pane *ui.Node, e edge) *ui.Node {
	node := html.Span(
		ui.ID(id),
		ui.Class("dt-grip"),
	)
	if e.left {
		node.AddClass("dt-grip-left")
	}
	width := e.own
	if kept := p.keptWidth(key); kept > 0 {
		width = min(max(kept, e.least), e.most)
	}
	apply := func() {
		css.SetStyle(pane, "width: "+strconv.Itoa(width)+"px")
	}
	p.grips[node] = &grip{
		left:  e.left,
		width: func() int { return width },
		set: func(dragged int) {
			width = min(max(dragged, e.least), e.most)
			apply()
		},
		keep: func() { p.keepWidth(key, width) },
		reset: func() {
			width = e.own
			apply()
			p.keepWidth(key, 0)
		},
	}
	apply()
	return node
}

// sizer is one width the player drags, kept by key, given to every
// element it sizes: a pane, or a column of labels. Its elements and
// dividers are given again each time the view is built (begin).
type sizer struct {
	p    *Panel
	key  string
	edge edge
	// width is the one dragged or kept, 0 for the elements' own.
	width int
	// style is the declarations an element takes for a width.
	style   func(width int) string
	targets []*ui.Node
	grips   []*ui.Node
}

// sizer is a width of the panel kept by key: style gives each element
// sized its declarations. A width of 0 in e.own leaves the elements as
// the stylesheet has them until one is dragged.
func (p *Panel) sizer(key string, e edge, style func(width int) string) *sizer {
	z := &sizer{p: p, key: key, edge: e, style: style}
	if kept := p.keptWidth(key); kept > 0 {
		z.width = min(max(kept, e.least), e.most)
	}
	return z
}

// paneSizer sizes a pane's width.
func (p *Panel) paneSizer(key string, e edge) *sizer {
	return p.sizer(key, e, func(width int) string {
		return "flex: none; width: " + strconv.Itoa(width) + "px"
	})
}

// begin forgets the elements and dividers of the view built before.
func (z *sizer) begin() {
	for _, node := range z.grips {
		delete(z.p.grips, node)
	}
	z.grips = nil
	z.targets = nil
}

// size has n take the width, and keeps it among those sized.
func (z *sizer) size(n *ui.Node) {
	z.targets = append(z.targets, n)
	z.apply(n)
}

func (z *sizer) apply(n *ui.Node) {
	if z.width == 0 && z.edge.own == 0 {
		css.SetStyle(n, "")
		return
	}
	width := z.width
	if width == 0 {
		width = z.edge.own
	}
	css.SetStyle(n, z.style(width))
}

// grip is a divider of the width, on the right edge of what it sizes,
// or on its left with e.left; id names it, "" for none.
func (z *sizer) grip(id string) *ui.Node {
	node := html.Span(ui.Class("dt-grip"))
	if id != "" {
		node.SetAttr("id", id)
	}
	if z.edge.left {
		node.AddClass("dt-grip-left")
	}
	z.grips = append(z.grips, node)
	z.p.grips[node] = &grip{
		left:  z.edge.left,
		width: z.current,
		set: func(dragged int) {
			z.width = min(max(dragged, z.edge.least), z.edge.most)
			z.restyle()
		},
		keep: func() { z.p.keepWidth(z.key, z.width) },
		reset: func() {
			z.width = 0
			z.restyle()
			z.p.keepWidth(z.key, 0)
		},
	}
	return node
}

// current is the width shown: dragged or kept, its own, or, for one the
// stylesheet gives, what the first element sized measures.
func (z *sizer) current() int {
	switch {
	case z.width > 0:
		return z.width
	case z.edge.own > 0:
		return z.edge.own
	case len(z.targets) > 0:
		boxes, _ := z.p.doc.BoxesOf(z.targets[0])
		return int(math.Round(float64(boxes.Border.W)))
	}
	return 0
}

func (z *sizer) restyle() {
	for _, n := range z.targets {
		z.apply(n)
	}
}

// gridSizer sizes the columns of a grid that is not a Table: every row
// given takes their widths, and a header cell takes the divider of its
// column. Its rows and dividers are given again each time the view is
// built (begin).
type gridSizer struct {
	p   *Panel
	key string
	// ids name the columns, own are their own widths, 0 for the one that
	// fills the rest, widths those dragged or kept.
	ids    []string
	own    []int
	widths []int
	rows   []*ui.Node
	grips  []*ui.Node
}

// labelsColumn names the column of labels of a list of facts.
const labelsColumn = "labels"

// gridColumn is a column of a gridSizer: its name among the others and
// its own width, 0 for the one that fills the rest.
type gridColumn struct {
	id  string
	own int
}

// gridSizer is the columns of a grid, kept by <key>.<column>.
func (p *Panel) gridSizer(key string, columns ...gridColumn) *gridSizer {
	g := &gridSizer{p: p, key: key}
	for _, c := range columns {
		width := 0
		if kept := p.keptWidth(key + "." + c.id); kept > 0 && c.own > 0 {
			width = min(max(kept, minColumn), maxColumn)
		}
		g.ids = append(g.ids, c.id)
		g.own = append(g.own, c.own)
		g.widths = append(g.widths, width)
	}
	return g
}

// begin forgets the rows and dividers of the view built before.
func (g *gridSizer) begin() {
	for _, node := range g.grips {
		delete(g.p.grips, node)
	}
	g.grips = nil
	g.rows = nil
}

// row has n take the columns' widths, and keeps it among the rows.
func (g *gridSizer) row(n *ui.Node) {
	g.rows = append(g.rows, n)
	css.SetStyle(n, g.template())
}

// grip appends to cell, the head of column, the divider on its right
// edge.
func (g *gridSizer) grip(cell *ui.Node, column int) {
	if !hasBoundary(g, column) {
		return
	}
	node := html.Span(
		ui.ID("dt-grip-"+strings.ReplaceAll(g.key, ".", "-")+"-"+g.ids[column]),
		ui.Class("dt-grip"),
	)
	cell.AddClass("dt-gripped")
	cell.Append(node)
	g.grips = append(g.grips, node)
	g.p.grips[node] = boundaryGrip(g, column)
}

func (g *gridSizer) count() int { return len(g.ids) }

func (g *gridSizer) fills(column int) bool { return g.own[column] == 0 }

func (g *gridSizer) resize(column, width int) {
	g.widths[column] = min(max(width, minColumn), maxColumn)
	g.restyle()
}

func (g *gridSizer) keepColumn(column int) {
	g.p.keepWidth(g.key+"."+g.ids[column], g.widths[column])
}

func (g *gridSizer) resetColumn(column int) {
	g.widths[column] = 0
	g.p.keepWidth(g.key+"."+g.ids[column], 0)
	g.restyle()
}

func (g *gridSizer) width(column int) int {
	if g.widths[column] > 0 {
		return g.widths[column]
	}
	return g.own[column]
}

func (g *gridSizer) template() string {
	tracks := make([]string, len(g.ids))
	for i := range g.ids {
		tracks[i] = "minmax(" + strconv.Itoa(fillLeast) + "px, 1fr)"
		if width := g.width(i); width > 0 {
			tracks[i] = strconv.Itoa(width) + "px"
		}
	}
	return "grid-template-columns: " + strings.Join(tracks, " ")
}

func (g *gridSizer) restyle() {
	template := g.template()
	for _, n := range g.rows {
		css.SetStyle(n, template)
	}
}

// columnSet is what a divider between two columns asks of their grid.
type columnSet interface {
	// count is how many columns show; fills whether one fills the rest;
	// width its width shown, 0 for the one that fills.
	count() int
	fills(column int) bool
	width(column int) int
	// resize gives a column a width, within its bounds, and shows it;
	// keepColumn has the screen keep it, resetColumn gives its own back.
	resize(column, width int)
	keepColumn(column int)
	resetColumn(column int)
}

// boundaryGrip is the divider on the right edge of column k: dragged,
// it moves the boundary between k and the column after it, the two
// taking and giving what it moved, or the one that fills the rest
// taking it alone; on the last column it sizes that column.
func boundaryGrip(c columnSet, k int) *grip {
	var from, next int
	last := func() bool { return k+1 >= c.count() }
	return &grip{
		width: func() int {
			from = c.width(k)
			if !last() {
				next = c.width(k + 1)
			}
			return 0
		},
		set: func(moved int) {
			switch {
			case last():
				c.resize(k, from+moved)
			case c.fills(k):
				c.resize(k+1, next-moved)
			case c.fills(k + 1):
				c.resize(k, from+moved)
			default:
				moved = min(max(moved, minColumn-from), next-minColumn)
				c.resize(k, from+moved)
				c.resize(k+1, next-moved)
			}
		},
		keep: func() {
			for _, column := range pairOf(c, k) {
				c.keepColumn(column)
			}
		},
		reset: func() {
			for _, column := range pairOf(c, k) {
				c.resetColumn(column)
			}
		},
	}
}

// pairOf are the columns a divider on the right edge of k sizes.
func pairOf(c columnSet, k int) []int {
	var sized []int
	for _, column := range []int{k, k + 1} {
		if column < c.count() && !c.fills(column) {
			sized = append(sized, column)
		}
	}
	return sized
}

// hasBoundary reports whether column k has a divider on its right
// edge: every column but the last that fills the rest.
func hasBoundary(c columnSet, k int) bool {
	return k+1 < c.count() || !c.fills(k)
}
