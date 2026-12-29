package devtools_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/input"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/devtools"
)

// tabled registers a tab whose tool is a table of three pieces, by name
// and by weight, the weights sorting otherwise as text than as numbers.
func tabled() {
	devtools.Register(devtools.Tab{ID: "tabled", Label: "Tabled", Order: 950, Icon: `<path d="M3 8h10"/>`,
		Build: func(p *devtools.Panel) devtools.Tool {
			table := p.Table("tabled", []devtools.Column{
				{ID: "name", Name: "Name", Width: 120},
				{ID: "about", Name: "About"},
				{ID: "weight", Name: "Weight", Width: 90, Number: true},
			})
			pieces := []struct {
				name   string
				weight int
			}{{"lantern", 9}, {"anvil", 700}, {"rope", 80}}
			return devtools.Tool{Body: table.Node(), Show: func() {
				var rows []devtools.Row
				for _, piece := range pieces {
					weight := strconv.Itoa(piece.weight)
					row := devtools.Row{
						Args: []ui.Arg{ui.ID("tabled-" + piece.name)},
						Cells: []*ui.Node{
							html.Span(ui.Text(piece.name)),
							html.Span(ui.Text("a " + piece.name)),
							html.Span(ui.Text(weight)),
						},
						Keys: []devtools.Key{
							devtools.Text(piece.name),
							devtools.Text("a " + piece.name),
							devtools.Number(float64(piece.weight)),
						},
					}
					rows = append(rows, row)
				}
				table.Fill(rows)
				p.SetFoot("")
			}}
		}})
}

// order is the names of the table's rows, top to bottom.
func (s *shown) order() string {
	var names []string
	for _, row := range s.node("dt-table-tabled").Children()[1:] {
		names = append(names, strings.TrimPrefix(row.ID(), "tabled-"))
	}
	return strings.Join(names, " ")
}

// pressAt presses the pointer at a place and lets it go, times times.
func (s *shown) pressAt(at geom.Vec2, times int) {
	s.in.SetMouse(at)
	s.frame()
	for range times {
		s.in.SetMouseButton(input.MouseLeft, true)
		s.frame()
		s.in.SetMouseButton(input.MouseLeft, false)
		s.frame()
	}
	s.frame()
}

// dragFrom presses the pointer at a place, moves it by dx and lets go.
func (s *shown) dragFrom(at geom.Vec2, dx float32) {
	s.in.SetMouse(at)
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, true)
	s.frame()
	s.in.SetMouse(at.Add(geom.V2(dx/2, 3)))
	s.frame()
	s.in.SetMouse(at.Add(geom.V2(dx, 5)))
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, false)
	s.frame()
	s.frame()
}

func (s *shown) width(id string) float32 {
	boxes, ok := s.doc.BoxesOf(s.node(id))
	if !ok {
		s.t.Fatalf("%s is not shown", id)
	}
	return boxes.Border.W
}

func TestAHeaderClickSortsATableAndASecondReversesIt(t *testing.T) {
	tabled()
	s := show(t)
	s.click("dt-tab-tabled")
	if got := s.order(); got != "lantern anvil rope" {
		t.Fatalf("the table starts as %q, not in the order given", got)
	}
	s.click("dt-column-tabled-weight")
	if got := s.order(); got != "lantern rope anvil" {
		t.Fatalf("sorted by weight the table reads %q, not as numbers", got)
	}
	head := s.node("dt-column-tabled-weight")
	if !head.HasClass("sorted") || head.HasClass("descending") {
		class, _ := head.Attr("class")
		t.Errorf("the sorted column is not marked ascending: %v", class)
	}
	s.click("dt-column-tabled-weight")
	head = s.node("dt-column-tabled-weight")
	if got := s.order(); got != "anvil rope lantern" || !head.HasClass("descending") {
		class, _ := head.Attr("class")
		t.Fatalf("a second click leaves %q, marked %v", got, class)
	}
	s.click("dt-column-tabled-name")
	head = s.node("dt-column-tabled-weight")
	if got := s.order(); got != "anvil lantern rope" || head.HasClass("sorted") {
		t.Fatalf("sorted by name the table reads %q", got)
	}
	s.clean()
}

func TestAColumnsDividerIsDraggedKeptAndResetByADoubleClick(t *testing.T) {
	tabled()
	s := show(t)
	s.click("dt-tab-tabled")
	if got := s.width("dt-column-tabled-name"); got != 120 {
		t.Fatalf("the name column starts %v wide, not 120", got)
	}
	grip, ok := s.doc.BoxOf(s.node("dt-grip-tabled-name"))
	if !ok {
		t.Fatal("the name column has no divider shown")
	}
	s.dragFrom(grip.Center(), 60)
	if got := s.width("dt-column-tabled-name"); got != 180 {
		t.Fatalf("dragged 60 to the right the name column is %v wide", got)
	}
	if cell, _ := s.doc.BoxesOf(s.node("tabled-anvil").Children()[0]); cell.Border.W != 180 {
		t.Fatalf("the rows' name cells are %v wide, not the header's 180", cell.Border.W)
	}
	if s.widths["tabled.name"] != 180 || s.order() != "lantern anvil rope" {
		t.Fatalf("the screen keeps %v and the rows read %q: a drag must not sort", s.widths, s.order())
	}

	reopened := show(t)
	reopened.widths = s.widths
	reopened.click("dt-tab-tabled")
	if got := reopened.width("dt-column-tabled-name"); got != 180 {
		t.Fatalf("a panel made again shows the name column %v wide, not the 180 kept", got)
	}

	grip, _ = s.doc.BoxOf(s.node("dt-grip-tabled-name"))
	s.pressAt(grip.Center(), 2)
	if got := s.width("dt-column-tabled-name"); got != 120 {
		t.Fatalf("a double click on the divider leaves the column %v wide", got)
	}
	if _, kept := s.widths["tabled.name"]; kept || s.order() != "lantern anvil rope" {
		t.Fatalf("after the reset the screen keeps %v, the rows read %q", s.widths, s.order())
	}
	s.clean()

	grip, _ = s.doc.BoxOf(s.node("dt-grip-tabled-about"))
	weight := s.width("dt-column-tabled-weight")
	s.dragFrom(grip.Center(), -30)
	if got := s.width("dt-column-tabled-weight"); got != weight+30 || s.widths["tabled.weight"] != int(got) {
		t.Fatalf("the divider right of the column that fills the rest, dragged 30 to the left, leaves the next "+
			"column %v wide, was %v; the screen keeps %v", got, weight, s.widths)
	}
}

func TestAColumnIsKeptWithinItsBoundsWhenDragged(t *testing.T) {
	tabled()
	s := show(t)
	s.click("dt-tab-tabled")
	grip, _ := s.doc.BoxOf(s.node("dt-grip-tabled-weight"))
	s.dragFrom(grip.Center(), -400)
	if got := s.width("dt-column-tabled-weight"); got != 40 {
		t.Fatalf("dragged far to the left the weight column is %v wide, not its least, 40", got)
	}
	s.clean()
}
