package devtools

import (
	"math"
	"strconv"
	"sync"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/devtools/inspector"
)

// InspectorTab is the ID of the Inspector's tab: the page as a tree of
// markup, with the rules, the computed style and the box of the element
// selected in it (package inspector).
const InspectorTab = "inspector"

// inspectors are the Inspectors made by Inspect, by their Document,
// until the panel of that Document takes its own.
//
//nolint:gochecknoglobals // what Inspect hands to the tab's Build
var inspectors sync.Map

//nolint:gochecknoinits // the registration of the Inspector's tab
func init() {
	Register(Tab{ID: InspectorTab, Label: "Inspector", Order: 50, Build: newInspector,
		Icon: `<path d="M12.5 7V3.5h-9v8H7M8.5 8.5l1.8 5 1-2.2 2.2-1z"/>`})
	Sheet += inspector.Sheet
}

// Inspect makes the Inspector of the panel made next for doc, which
// asks host for the page: the screen keeps it, to put its Overlay over
// the page and to select in it. A panel made for a Document without
// one has an Inspector that shows no page.
func Inspect(doc *ui.Document, host inspector.Host) *inspector.Inspector {
	in := inspector.New(doc, host)
	inspectors.Store(doc, in)
	return in
}

func newInspector(p *Panel) Tool {
	var in *inspector.Inspector
	if made, ok := inspectors.LoadAndDelete(p.Doc()); ok {
		in, _ = made.(*inspector.Inspector)
	}
	if in == nil {
		in = inspector.New(p.Doc(), inspector.Host{})
	}
	newPanes(p, in.Body())
	return Tool{
		Body: in.Body(),
		Show: func() {
			state := p.State()
			if state.Tool == nil {
				state.Tool = map[string]any{}
			}
			kept, _ := state.Tool[InspectorTab].(*inspector.State)
			if kept == nil {
				kept = &inspector.State{}
				state.Tool[InspectorTab] = kept
			}
			in.Show(kept)
			p.SetFoot("")
		},
		Update: in.Update,
	}
}

// panes are the Inspector's Styles and Computed panes, which the
// dividers on their left edges size, the HTML pane taking what they
// leave. A drag moves one boundary: the panes on either side of it
// change, the third does not. Both widths are kept together
// (inspector.styles, inspector.side), 0 each for its own.
type panes struct {
	p      *Panel
	nodes  [2]*ui.Node
	widths [2]int
}

const (
	stylesPane = iota
	sidePane
)

func newPanes(p *Panel, body *ui.Node) {
	children := body.Children()
	ps := &panes{
		p:     p,
		nodes: [2]*ui.Node{children[1], children[2]},
		widths: [2]int{
			p.keptWidth("inspector.styles"),
			p.keptWidth("inspector.side"),
		},
	}
	ps.apply()
	styles := html.Span(
		ui.ID("dt-grip-inspector-styles"),
		ui.Class("dt-grip", "dt-grip-left"),
	)
	side := html.Span(
		ui.ID("dt-grip-inspector-side"),
		ui.Class("dt-grip", "dt-grip-left"),
	)
	ps.nodes[stylesPane].Append(styles)
	ps.nodes[sidePane].Append(side)
	p.grips[styles] = &grip{
		left:  true,
		width: func() int { return ps.held(stylesPane) },
		set:   func(width int) { ps.move(stylesPane, width) },
		keep:  ps.keep,
		reset: ps.reset,
	}
	p.grips[side] = &grip{
		left:  true,
		width: func() int { return ps.held(sidePane) },
		set:   func(width int) { ps.move(sidePane, width) },
		keep:  ps.keep,
		reset: ps.reset,
	}
}

// held is pane's width as a drag starts: both panes take the widths
// they show, so that the drag moves one boundary only.
func (ps *panes) held(pane int) int {
	for i, node := range ps.nodes {
		boxes, _ := ps.p.doc.BoxesOf(node)
		ps.widths[i] = int(math.Round(float64(boxes.Border.W)))
	}
	return ps.widths[pane]
}

// move gives pane width: Styles takes it from the HTML pane, Computed
// from Styles.
func (ps *panes) move(pane, width int) {
	width = min(max(width, minColumn), maxColumn)
	if pane == sidePane {
		gained := width - ps.widths[sidePane]
		ps.widths[stylesPane] = min(max(ps.widths[stylesPane]-gained, minColumn), maxColumn)
	}
	ps.widths[pane] = width
	ps.apply()
}

func (ps *panes) keep() {
	ps.p.keepWidth("inspector.styles", ps.widths[stylesPane])
	ps.p.keepWidth("inspector.side", ps.widths[sidePane])
}

// reset gives both panes their own widths back.
func (ps *panes) reset() {
	ps.widths = [2]int{}
	ps.apply()
	ps.keep()
}

func (ps *panes) apply() {
	for i, node := range ps.nodes {
		if ps.widths[i] == 0 {
			css.SetStyle(node, "")
			continue
		}
		css.SetStyle(node, "flex: none; width: "+strconv.Itoa(ps.widths[i])+"px")
	}
}
