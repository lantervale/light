package devtools

import "github.com/lantervale/ember/ui"

// perfSizes are the widths of the Performance tab the player drags: the
// overview's label column, the costs' and the call tree's columns, the
// lanes' names, the pane beside them and the labels of its facts.
type perfSizes struct {
	tracks, costs, calls, lanes, facts *gridSizer
	pane                               *sizer
}

func newPerfSizes(p *Panel) perfSizes {
	return perfSizes{
		tracks: p.gridSizer("performance.tracks", gridColumn{labelsColumn, 64}, gridColumn{"chart", 0}),
		costs: p.gridSizer("performance.costs",
			gridColumn{"where", 80},
			gridColumn{"what", 0},
			gridColumn{"per-frame", 90},
			gridColumn{"total", 90},
			gridColumn{"frames", 70},
		),
		calls: p.gridSizer("performance.calls",
			gridColumn{"self", 64},
			gridColumn{"total", 64},
			gridColumn{"share", 44},
			gridColumn{"function", 0},
		),
		lanes: p.gridSizer("performance.lanes", gridColumn{"names", 200}, gridColumn{"tracks", 0}),
		facts: p.gridSizer("performance.facts", gridColumn{labelsColumn, 140}, gridColumn{"values", 0}),
		pane:  p.paneSizer("performance.pane", edge{own: 380, least: 200, most: 1200, left: true}),
	}
}

// size gives the view built under body the widths dragged, and the
// dividers that drag them.
func (z perfSizes) size(body *ui.Node) {
	for _, g := range []*gridSizer{z.tracks, z.costs, z.calls, z.lanes, z.facts} {
		g.begin()
	}
	z.pane.begin()
	body.Walk(func(n *ui.Node) bool {
		switch {
		case n.HasClass("dt-perf-chartrow"), n.HasClass("dt-perf-track"):
			z.sizeRow(z.tracks, n)
		case n.HasClass("dt-perf-head"), n.HasClass("dt-perf-fn-head"), n.HasClass("dt-perf-ruler"):
			z.sizeHead(n)
		case n.HasClass("dt-perf-cost"):
			z.costs.row(n)
		case n.HasClass("dt-perf-fn"):
			z.calls.row(n)
		case n.HasClass("dt-perf-lane"):
			z.lanes.row(n)
		case n.HasClass("dt-perf-facts"):
			z.sizeRow(z.facts, n)
		case n.HasClass("dt-perf-pane"):
			z.pane.size(n)
			n.Append(z.pane.grip("dt-grip-performance-pane"))
		}
		return true
	})
}

// sizeRow sizes a row of g, the first of its kind taking the divider of
// its first column.
func (z perfSizes) sizeRow(g *gridSizer, n *ui.Node) {
	g.row(n)
	if len(g.grips) == 0 && len(n.Children()) > 0 {
		g.grip(n.Children()[0], 0)
	}
}

// sizeHead sizes a header row, each of its cells taking its column's
// divider.
func (z perfSizes) sizeHead(n *ui.Node) {
	g := z.costs
	switch {
	case n.HasClass("dt-perf-fn-head"):
		g = z.calls
	case n.HasClass("dt-perf-ruler"):
		g = z.lanes
	}
	g.row(n)
	for column, cell := range n.Children() {
		if column < len(g.ids) {
			g.grip(cell, column)
		}
	}
}
