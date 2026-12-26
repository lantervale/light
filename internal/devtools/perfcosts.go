package devtools

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/profiler"
)

// The columns of the costs, in their order.
const (
	whereColumn = iota
	whatColumn
	perFrameColumn
	totalColumn
	framesColumn
)

// costHeads are the costs' column heads, in their order.
//
//nolint:gochecknoglobals // the heads of a table
var costHeads = []string{"Where", "What", "Per frame", "Total", "Frames"}

// costOrder is the column the costs are in the order of, and whether the
// greatest comes first.
type costOrder struct {
	column     int
	descending bool
}

// defaultOrder is the costs' order before a head is clicked: the
// costliest a frame first.
//
//nolint:gochecknoglobals // a value, not a state
var defaultOrder = costOrder{column: perFrameColumn, descending: true}

// sortCosts puts costs in the order o, ties in the order they came.
func sortCosts(costs []profiler.Cost, o costOrder) {
	slices.SortStableFunc(costs, func(a, b profiler.Cost) int {
		var by int
		switch o.column {
		case whereColumn:
			by = strings.Compare(a.Where, b.Where)
		case whatColumn:
			by = strings.Compare(a.What, b.What)
		case perFrameColumn:
			by = cmp.Compare(a.PerFrame(), b.PerFrame())
		case totalColumn:
			by = cmp.Compare(a.Total, b.Total)
		default:
			by = cmp.Compare(a.Frames, b.Frames)
		}
		if o.descending {
			return -by
		}
		return by
	})
}

// sortedBy is the order a click on column's head gives: the other way
// round when the costs are in its order already, else the greatest first
// for a number and A first for a name.
func (o costOrder) sortedBy(column int) costOrder {
	if o.column == column {
		return costOrder{column: column, descending: !o.descending}
	}
	return costOrder{column: column, descending: column >= perFrameColumn}
}

// costKey names a cost among the others, whatever their order.
func costKey(c profiler.Cost) string { return c.Where + "\x00" + c.What }

// chosenCost is the place of the cost chosen among costs: the first when
// none is, or the one chosen is not among them.
func (f *performance) chosenCost(costs []profiler.Cost) int {
	for i, c := range costs {
		if costKey(c) == f.cost {
			return i
		}
	}
	return 0
}

// costTable lists what the recording spent time on in the order chosen,
// the chosen row marked: a click on a row chooses it, on a head sorts by
// its column.
func (f *performance) costTable(costs []profiler.Cost, frames int) *ui.Node {
	sortCosts(costs, f.order)
	chosen := f.chosenCost(costs)
	if len(costs) > 0 {
		f.cost = costKey(costs[chosen])
	}
	table := html.Div(ui.ID("dt-perf-costs"), ui.Class("dt-perf-costs"), f.costHead())
	for i, c := range costs {
		key := costKey(c)
		choose := ui.OnClick(func() {
			f.cost, f.selected = key, overview
			f.p.Refresh()
		})
		row := costRow("dt-perf-cost", c.Where, c.What, ms(c.PerFrame()), seconds(c.Total), strconv.Itoa(c.Frames),
			ui.TabIndex(0), choose)
		toggle(row, "dt-chosen", i == chosen && f.selected < 0)
		table.Append(row)
	}
	if len(costs) == 0 {
		table.Append(html.Div(ui.Class("dt-none"), ui.Text(waitingText(frames))))
	}
	return table
}

// costHead is the costs' row of heads, each sorting by its column, the
// one they are in the order of with an arrow.
func (f *performance) costHead() *ui.Node {
	head := html.Div(ui.ID("dt-perf-head"), ui.Class("dt-perf-head"))
	for column, name := range costHeads {
		label := name
		if f.order.column == column {
			label += map[bool]string{true: " ▾", false: " ▴"}[f.order.descending]
		}
		class := []string{"dt-perf-sort"}
		if column >= perFrameColumn {
			class = append(class, "dt-perf-num")
		}
		cell := html.Span(ui.ID("dt-perf-sort-"+strconv.Itoa(column)), ui.Class(class...), ui.Text(label),
			ui.Attr("role", "button"), ui.TabIndex(0), ui.OnClick(func() {
				if f.p.pressedGrip {
					return
				}
				f.order = f.order.sortedBy(column)
				f.p.Refresh()
			}))
		toggle(cell, "dt-chosen", f.order.column == column)
		head.Append(cell)
	}
	return head
}
