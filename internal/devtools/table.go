package devtools

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lantervale/ember/ui"
)

// The bounds a column is dragged within, in points.
const (
	minColumn = 40
	maxColumn = 2000
	// fillLeast is the least the column that fills the rest keeps: the
	// table scrolls sideways before its other columns leave its view.
	fillLeast = 80
)

// Column is a column of a Table.
type Column struct {
	// ID names the column among its table's: its header is
	// dt-column-<table>-<ID>, its divider dt-grip-<table>-<ID>.
	ID, Name string
	// Width is the column's own width in points, the one a double click
	// on its divider gives back; 0 fills what the others leave, and has
	// no divider.
	Width int
	// Number sets its cells to the right, as figures are.
	Number bool
}

// Key is what a row is sorted by in one column: a text, or a number,
// which sorts as one and not as its figures do.
type Key struct {
	text    string
	number  float64
	numeric bool
}

// Text is a key that sorts as text, whatever its case.
func Text(text string) Key {
	return Key{text: strings.ToLower(text)}
}

// Number is a key that sorts as a number: a size, a count, a duration.
func Number(n float64) Key {
	return Key{number: n, numeric: true}
}

// Time is a key that sorts as a moment, the earliest first.
func Time(at time.Time) Key {
	return Number(float64(at.UnixNano()))
}

func (k Key) compare(other Key) int {
	if k.numeric || other.numeric {
		return cmp.Compare(k.number, other.number)
	}
	return strings.Compare(k.text, other.text)
}

// Row is a row of a Table: its cells and their keys, one each a column,
// and what the row's own element takes (its ID, its classes, its
// handlers).
type Row struct {
	Args  []ui.Arg
	Cells []*ui.Node
	Keys  []Key
}

// Table is a table of a tab: a header whose click sorts the rows by its
// column, a second click the other way, and whose dividers are dragged
// to size the columns, a double click giving a column its own width
// back. The widths are kept by the screen (Host.Width), by
// <table>.<column>.
type Table struct {
	p       *Panel
	id      string
	columns []Column
	node    *ui.Node
	rows    []Row
	// sorted is the column the rows are in the order of, -1 for the
	// order they were given in.
	sorted     int
	descending bool
	// widths are the widths dragged since the table was made, by column.
	widths map[int]int
	grips  []*ui.Node
	// shown is how many columns show, from the first; 0 for all.
	shown int
	// Sorted is told the column and the way the rows were sorted by a
	// click, -1 for the order given; it may be nil.
	Sorted func(column int, descending bool)
	// Unsorts has a third click on the sorted column give the rows their
	// own order back.
	Unsorts bool
}

// Table is a table of the panel, by its ID, empty until filled.
func (p *Panel) Table(id string, columns []Column) *Table {
	node := ui.Div(
		ui.ID("dt-table-"+id),
		ui.Class("dt-table"),
	)
	t := &Table{
		p:       p,
		id:      id,
		columns: columns,
		node:    node,
		sorted:  -1,
		widths:  map[int]int{},
	}
	return t
}

// Node is the table's element.
func (t *Table) Node() *ui.Node {
	return t.node
}

// SortBy puts the rows in the order of column, the other way when
// descending; -1 leaves them in the order given. It shows at the next
// Fill.
func (t *Table) SortBy(column int, descending bool) {
	t.sorted = column
	t.descending = descending
}

// Narrow shows the first n columns only, 0 all of them, as when details
// show beside the table.
func (t *Table) Narrow(n int) {
	if n >= len(t.columns) {
		n = 0
	}
	if n == t.shown {
		return
	}
	t.shown = n
	t.draw()
}

// Fill shows rows, in the order the table is sorted by.
func (t *Table) Fill(rows []Row) {
	t.rows = rows
	t.draw()
}

func (t *Table) draw() {
	for _, grip := range t.grips {
		delete(t.p.grips, grip)
	}
	t.grips = nil
	template := t.template()
	head := t.head()
	head.SetStyle(template)
	fill(t.node, head)
	for _, r := range t.ordered() {
		row := ui.Div(r.Args...)
		row.AddClass("dt-trow")
		for i, cell := range r.Cells {
			cell.AddClass("dt-cell")
			toggle(cell, "dt-number", t.columns[i].Number)
			toggle(cell, "dt-off", !t.showing(i))
			row.Append(cell)
		}
		row.SetStyle(template)
		t.node.Append(row)
	}
}

// ordered is the rows in the order the table is sorted by, those of
// equal keys as they were given.
func (t *Table) ordered() []Row {
	rows := slices.Clone(t.rows)
	if t.sorted < 0 || t.sorted >= len(t.columns) {
		return rows
	}
	column := t.sorted
	slices.SortStableFunc(rows, func(a, b Row) int {
		order := a.Keys[column].compare(b.Keys[column])
		if t.descending {
			return -order
		}
		return order
	})
	return rows
}

// head is the table's header: each column's name, its sort and, when
// it has a width of its own, its divider.
func (t *Table) head() *ui.Node {
	head := ui.Div(ui.Class("dt-trow", "dt-thead"))
	for i, column := range t.columns {
		cell := ui.Span(
			ui.ID("dt-column-"+t.id+"-"+column.ID),
			ui.Class("dt-cell"),
			ui.Attr("role", "button"),
			ui.TabIndex(0),
			ui.Span(ui.Class("dt-label"), ui.Text(column.Name)),
			ui.OnClick(func() { t.clicked(i) }),
		)
		toggle(cell, "dt-number", column.Number)
		toggle(cell, "dt-off", !t.showing(i))
		if i == t.sorted {
			cell.AddClass("sorted")
			toggle(cell, "descending", t.descending)
			arrow := "up"
			if t.descending {
				arrow = "down"
			}
			cell.Append(t.p.Icon(arrow))
		}
		if column.Width > 0 {
			cell.Append(t.grip(i))
		}
		head.Append(cell)
	}
	return head
}

// clicked sorts by column, the other way when it was already: a click
// that ends a drag of a divider sorts nothing.
func (t *Table) clicked(column int) {
	if t.p.pressedGrip {
		return
	}
	switch {
	case t.sorted == column && t.descending && t.Unsorts:
		t.sorted, t.descending = -1, false
	case t.sorted == column:
		t.descending = !t.descending
	default:
		t.sorted, t.descending = column, false
	}
	t.draw()
	if t.Sorted != nil {
		t.Sorted(t.sorted, t.descending)
	}
}

// grip is the divider on the right of column, which the panel follows
// the pointer on (Panel.followGrip).
func (t *Table) grip(column int) *ui.Node {
	node := ui.Span(
		ui.ID("dt-grip-"+t.id+"-"+t.columns[column].ID),
		ui.Class("dt-grip"),
	)
	t.grips = append(t.grips, node)
	t.p.grips[node] = &grip{
		width: func() int { return t.width(column) },
		set: func(width int) {
			t.widths[column] = min(max(width, minColumn), maxColumn)
			t.restyle()
		},
		keep: func() { t.p.keepWidth(t.key(column), t.widths[column]) },
		reset: func() {
			delete(t.widths, column)
			t.p.keepWidth(t.key(column), 0)
			t.restyle()
		},
	}
	return node
}

// key is what the screen keeps column's width by.
func (t *Table) key(column int) string {
	return t.id + "." + t.columns[column].ID
}

// width is column's width: dragged, else kept by the screen, else its
// own; 0 for one that fills the rest.
func (t *Table) width(column int) int {
	if t.columns[column].Width == 0 {
		return 0
	}
	if width, dragged := t.widths[column]; dragged {
		return width
	}
	if kept := t.p.keptWidth(t.key(column)); kept > 0 {
		return min(max(kept, minColumn), maxColumn)
	}
	return t.columns[column].Width
}

// template is the columns' widths as the rows' grid has them.
func (t *Table) template() string {
	var tracks []string
	for i := range t.columns {
		if !t.showing(i) {
			continue
		}
		track := "minmax(" + strconv.Itoa(fillLeast) + "px, 1fr)"
		if width := t.width(i); width > 0 {
			track = strconv.Itoa(width) + "px"
		}
		tracks = append(tracks, track)
	}
	return "grid-template-columns: " + strings.Join(tracks, " ")
}

// showing reports whether column shows (Narrow).
func (t *Table) showing(column int) bool {
	return t.shown == 0 || column < t.shown
}

// restyle gives every row the columns' widths again.
func (t *Table) restyle() {
	template := t.template()
	for _, row := range t.node.Children() {
		row.SetStyle(template)
	}
}
