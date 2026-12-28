package devtools

import (
	"strconv"
	"strings"
	"time"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/profiler"
)

// The Go call tree's measures: the least share of the profile's time a
// call has to be listed, and how deep the costliest path opens by
// itself.
const (
	leastShare = 0.005
	openDepth  = 4
)

// callRow is a call of the tree as a row: its path from the root, which
// names it among its siblings' too, and its depth.
type callRow struct {
	path  string
	depth int
	call  profiler.Call
}

// treeRows are the rows of root's calls that show: each call listed when
// it took leastShare of root's time, its calls when it is unfolded; the
// costliest path is unfolded until openDepth unless the player folded it.
func treeRows(root profiler.Call, unfolded map[string]bool) []callRow {
	var rows []callRow
	least := time.Duration(float64(root.Total) * leastShare)
	var walk func(calls []profiler.Call, parent string, depth int, hottest bool)
	walk = func(calls []profiler.Call, parent string, depth int, hottest bool) {
		for i, c := range calls {
			if c.Total < least {
				break
			}
			path := parent + "\x00" + c.Name
			rows = append(rows, callRow{path: path, depth: depth, call: c})
			open, set := unfolded[path]
			if !set {
				open = hottest && i == 0 && depth < openDepth
			}
			if open {
				walk(c.Calls, path, depth+1, hottest && i == 0)
			}
		}
	}
	walk(root.Calls, "", 0, true)
	return rows
}

// opened reports whether the row at path shows its calls, as treeRows
// decides.
func opened(rows []callRow, path string) bool {
	for i, r := range rows {
		if r.path == path {
			return i+1 < len(rows) && rows[i+1].depth > r.depth
		}
	}
	return false
}

// functionRows are the Go call tree of the recording's CPU profile under
// a head, or why there is none: a click on a row that calls others opens
// or folds it.
func (f *performance) functionRows(r *profiler.Recorder) []*ui.Node {
	if r.Recording() {
		return []*ui.Node{html.Div(ui.Class("dt-none"), ui.Text("The call tree comes when the recording stops."))}
	}
	if err := r.Err(); err != nil {
		return []*ui.Node{html.Div(ui.Class("dt-none"), ui.Text("No CPU profile: "+err.Error()))}
	}
	root := r.Tree()
	if root.Total == 0 {
		return []*ui.Node{html.Div(ui.Class("dt-none"), ui.Text("The CPU profile caught no Go running."))}
	}
	tree := html.Div(ui.ID("dt-perf-tree"), ui.Class("dt-perf-tree"),
		html.Div(ui.Class("dt-perf-fn-head"),
			html.Span(ui.Class("dt-perf-num"), ui.Text("Self")),
			html.Span(ui.Class("dt-perf-num"), ui.Text("Total")),
			html.Span(ui.Class("dt-perf-num"), ui.Text("%")),
			html.Span(ui.Text("Function"))))
	rows := treeRows(root, f.unfolded)
	for _, row := range rows {
		tree.Append(f.callNode(row, root.Total, opened(rows, row.path)))
	}
	return []*ui.Node{tree}
}

// callNode is one row of the call tree: its times, its share of the
// profile, and its name indented by its depth after an arrow when it
// calls others.
func (f *performance) callNode(row callRow, whole time.Duration, open bool) *ui.Node {
	arrow := ""
	if len(row.call.Calls) > 0 {
		arrow = "▸"
		if open {
			arrow = "▾"
		}
	}
	share := strconv.FormatFloat(100*float64(row.call.Total)/float64(whole), 'f', 1, 64)
	name := html.Span(ui.Class("dt-perf-fn-name"), css.Style("padding-left: "+strconv.Itoa(12*row.depth)+"px"),
		html.Span(ui.Class("dt-perf-arrow"), ui.Text(arrow)), html.Span(ui.Text(row.call.Short())))
	node := html.Div(ui.Class("dt-perf-fn"), ui.TabIndex(0),
		html.Span(ui.Class("dt-perf-num"), ui.Text(ms(row.call.Self))),
		html.Span(ui.Class("dt-perf-num"), ui.Text(ms(row.call.Total))),
		html.Span(ui.Class("dt-perf-num", "dt-perf-faint"), ui.Text(share)),
		name,
		ui.OnClick(func() {
			if len(row.call.Calls) == 0 {
				return
			}
			f.unfolded[row.path] = !open
			f.p.Refresh()
		}))
	node.SetAttr("title", strings.TrimSpace(row.call.Name))
	return node
}
