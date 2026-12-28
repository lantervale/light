package devtools

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/cookies"
	"github.com/lantervale/light/pkg/idb"
)

// StorageTab is the ID of the tab that lists what the site keeps.
const StorageTab = "storage"

// The kinds of what a site keeps, by their IDs.
const (
	cookiesKind = "cookies"
	localKind   = "local"
	sessionKind = "session"
)

// The names of the columns more than one table has.
const (
	domainColumn = "Domain"
	sizeColumn   = "Size"
	sizeID       = "size"
	valueColumn  = "Value"
	valueID      = "value"
)

const (
	// shownRunes is how much of a kept name or value a row shows: a site
	// may keep a megabyte under one key, which no line should hold whole.
	shownRunes = 200
	// previewBytes is how much of a value the detail shows.
	previewBytes = 4096
	// largeValue is the size past which a value is marked large.
	largeValue = 100_000
)

// Stored is what the site of a tab's page keeps in the browser.
type Stored struct {
	// Site is the site they are of, "" for a page that has none.
	Site string
	// Cookies are those a request of the page to itself carries.
	Cookies []cookies.Cookie
	// Local is the site's localStorage and Session the tab's
	// sessionStorage for it, a key and its value each.
	Local, Session [][2]string
	// Databases are the site's IndexedDB databases.
	Databases []idb.Info
}

// kind is a kind of what a site keeps, which the sidebar lists and a
// table shows.
type kind struct {
	// id names it: its sidebar item is dt-storage-side-<id>, its table
	// storage-<id>; a row of it is dt-storage-<row>-<key>.
	id, row string
	// name is what the sidebar calls it, about what the detail calls one
	// of its entries, and empty what its table says with none.
	name, about, empty string
}

//nolint:gochecknoglobals // a table
var storedKinds = []kind{
	{id: cookiesKind, row: "cookie", name: "Cookies", about: "Cookie", empty: "No cookie goes to this page."},
	{id: localKind, row: localKind, name: "Local storage", about: "Local storage key",
		empty: "The site stores nothing."},
	{id: sessionKind, row: sessionKind, name: "Session storage", about: "Session storage key",
		empty: "This tab keeps nothing for the site."},
}

// keyColumns are the columns of local and session storage.
//
//nolint:gochecknoglobals // a table
var keyColumns = []Column{
	{ID: "key", Name: "Key", Width: 300},
	{ID: valueID, Name: valueColumn},
	{ID: sizeID, Name: sizeColumn, Width: 110, Number: true},
}

// cookieColumns are the columns of the cookies.
//
//nolint:gochecknoglobals // a table
var cookieColumns = []Column{
	{ID: "name", Name: "Name", Width: 210},
	{ID: valueID, Name: valueColumn},
	{ID: "domain", Name: domainColumn, Width: 140},
	{ID: "expires", Name: "Expires", Width: 130},
	{ID: "flags", Name: "Flags", Width: 170},
	{ID: sizeID, Name: sizeColumn, Width: 80, Number: true},
}

// storageState is what the Storage tab keeps of one tab: the kind shown,
// the entry selected in each, and what the filter holds.
type storageState struct {
	Section  string
	Selected map[string]string
	Filter   string
	// Index is the index each store is browsed by, "" for its keys, and
	// Loaded how many of its records are listed, by its section.
	Index  map[string]string
	Loaded map[string]int
}

// entry is one thing a site keeps: a key and its value, and the cookie
// it is for a cookie.
type entry struct {
	key, value string
	cookie     *cookies.Cookie
}

// storage is the Storage tab: a sidebar of what the page's site keeps,
// the table of the kind chosen, and the detail of the entry selected.
type storage struct {
	p      *Panel
	kept   Stored
	tables map[string]*Table
	// attrs sizes the labels of the detail's attributes.
	attrs *gridSizer

	sideList, filter, summary, store, table, more, detail *ui.Node
}

//nolint:gochecknoinits // the registration of the Storage tab
func init() {
	Register(Tab{ID: StorageTab, Label: "Storage", Order: 400, Build: newStorage,
		Icon: `<path d="M3 4.5v7c0 1 2.2 1.8 5 1.8s5-.8 5-1.8v-7M3 4.5c0 1 2.2 1.8 5 1.8s5-.8 5-1.8-2.2-1.8-5-1.8-5 ` +
			`.8-5 1.8M3 8c0 1 2.2 1.8 5 1.8s5-.8 5-1.8"/>`})
}

// newStorage is the Storage tab, read again from the screen each time it
// is shown and at a click on Refresh.
func newStorage(p *Panel) Tool {
	s := &storage{p: p, tables: map[string]*Table{}}
	s.attrs = p.gridSizer("storage.attrs", gridColumn{labelsColumn, 70}, gridColumn{"values", 0})
	s.tables[cookiesKind] = p.Table("storage-cookies", cookieColumns)
	s.tables[localKind] = p.Table("storage-local", keyColumns)
	s.tables[localKind].SortBy(2, true)
	s.tables[sessionKind] = p.Table("storage-session", keyColumns)

	s.sideList = html.Div(ui.Class("dt-storage-list"))
	side := html.Div(ui.ID("dt-storage-side"), s.sideList)
	side.Append(p.edgeGrip("dt-grip-storage-side", "storage.side", side, edge{own: 220, least: 120, most: 360}))

	s.filter = html.Input(
		ui.ID("dt-storage-filter"),
		ui.Placeholder("Filter keys and values"),
		ui.Attr("aria-label", "Filter keys and values"),
	)
	ui.On(s.filter, ui.EventInput, func() {
		s.state().Filter = p.doc.Value(s.filter)
		s.list()
	})
	s.summary = html.Span(ui.ID("dt-storage-summary"))
	refresh := html.Button(
		ui.ID("dt-storage-refresh"),
		ui.Text("Refresh"),
		ui.OnClick(s.show),
	)
	bar := html.Div(
		ui.Class("dt-bar"),
		html.Label(ui.Class("dt-field"), p.Icon("filter"), s.filter),
		s.summary,
		html.Div(ui.Class("dt-space")),
		refresh,
	)

	s.store = html.Div(ui.ID("dt-storage-store"))
	s.table = html.Div(ui.ID("dt-storage-table"))
	s.more = html.Div(ui.ID("dt-storage-foot"))
	s.detail = html.Div(ui.Class("dt-storage-detail-body"))
	detail := html.Div(ui.ID("dt-storage-detail"), s.detail)
	detail.Append(p.edgeGrip("dt-grip-storage-detail", "storage.detail", detail,
		edge{own: 400, least: 240, most: 640, left: true}))

	listed := html.Div(ui.ID("dt-storage-listed"), s.table, s.more)
	split := html.Div(ui.ID("dt-storage-split"), listed, detail)
	main := html.Div(ui.ID("dt-storage-main"), bar, s.store, split)
	body := html.Div(ui.ID("dt-storage"), ui.Class("dt-body"), side, main)
	return Tool{Body: body, Show: s.show}
}

// state is what the tab keeps for the tab shown.
func (s *storage) state() *storageState {
	state := s.p.State()
	if state.Tool == nil {
		state.Tool = map[string]any{}
	}
	kept, _ := state.Tool[StorageTab].(*storageState)
	if kept == nil {
		kept = &storageState{Section: localKind, Selected: map[string]string{}, Index: map[string]string{},
			Loaded: map[string]int{}}
		state.Tool[StorageTab] = kept
	}
	return kept
}

// show reads what the site keeps again and lists it.
func (s *storage) show() {
	s.kept = Stored{}
	if s.p.host.Storage != nil {
		s.kept = s.p.host.Storage()
	}
	if s.p.doc.Value(s.filter) != s.state().Filter {
		s.p.doc.SetValue(s.filter, s.state().Filter)
	}
	s.list()
}

// list fills the sidebar, the table of the kind chosen and the detail.
func (s *storage) list() {
	if s.kept.Site == "" {
		fill(s.sideList)
		fill(s.table, none("This tab's page is of no site: it keeps nothing."))
		fill(s.detail)
		s.summary.SetText("")
		s.p.SetFoot("")
		return
	}
	state := s.state()
	s.sidebar(state.Section)
	s.store.RemoveClass("shown")
	fill(s.more)
	if st, ok := s.storeOf(state.Section); ok {
		s.filter.SetAttr("placeholder", "Filter by key range")
		s.listStore(st)
		s.footer()
		return
	}
	s.filter.SetAttr("placeholder", "Filter keys and values")
	shown := kindOf(state.Section)
	all := s.entries(shown.id)
	kept := filtered(all, state.Filter)
	s.summary.SetText(storedSummary(shown.id, kept, len(all)))

	table := s.tables[shown.id]
	rows := make([]Row, len(kept))
	for i, e := range kept {
		rows[i] = s.row(shown, e)
	}
	table.Fill(rows)
	fill(s.table, table.Node())
	if len(all) == 0 {
		s.table.Append(none(shown.empty))
	}

	selected := s.selected(shown, kept, table)
	s.showDetail(shown, selected)
	s.footer()
}

func (s *storage) footer() {
	s.p.SetFoot(fmt.Sprintf("%s keeps %d cookies for this page, %d keys, %d session keys and %d databases",
		s.kept.Site, len(s.kept.Cookies), len(s.kept.Local), len(s.kept.Session), len(s.kept.Databases)))
}

// selected is the entry selected in the kind shown: the one clicked
// last while the filter keeps it, else the table's first; its row is
// marked.
func (s *storage) selected(shown kind, kept []entry, table *Table) *entry {
	key, chosen := s.state().Selected[shown.id]
	rows := table.Node().Children()[1:]
	if !chosen && len(rows) > 0 {
		key = strings.TrimPrefix(rows[0].ID(), "dt-storage-"+shown.row+"-")
	}
	for _, row := range rows {
		toggle(row, "selected", row.ID() == "dt-storage-"+shown.row+"-"+key)
	}
	for i := range kept {
		if kept[i].key == key {
			return &kept[i]
		}
	}
	return nil
}

// sidebar lists the kinds with their counts, then the site's databases
// and their stores.
func (s *storage) sidebar(chosen string) {
	counts := map[string]int{
		cookiesKind: len(s.kept.Cookies),
		localKind:   len(s.kept.Local),
		sessionKind: len(s.kept.Session),
	}
	site := html.Div(ui.Class("dt-storage-site"), ui.Text(s.kept.Site))
	fill(s.sideList, site)
	for _, k := range storedKinds {
		item := html.Div(
			ui.ID("dt-storage-side-"+k.id),
			ui.Class("dt-storage-item"),
			ui.TabIndex(0),
			html.Span(ui.Text(k.name)),
			html.Span(ui.Class("dt-storage-count"), ui.Text(strconv.Itoa(counts[k.id]))),
			ui.OnClick(func() {
				s.state().Section = k.id
				s.list()
			}),
		)
		toggle(item, "chosen", k.id == chosen)
		s.sideList.Append(item)
	}
	databases := html.Div(
		ui.ID("dt-storage-side-idb"),
		ui.Class("dt-storage-label"),
		html.Span(ui.Text("IndexedDB")),
		html.Span(ui.Class("dt-storage-count"), ui.Text(strconv.Itoa(len(s.kept.Databases)))),
	)
	s.sideList.Append(databases)
	for _, db := range s.kept.Databases {
		name := cut(db.Name) + " · v" + strconv.FormatUint(db.Version, 10)
		s.sideList.Append(html.Div(ui.Class("dt-storage-label", "dt-storage-db"), html.Span(ui.Text(name))))
		for _, st := range db.Stores {
			s.sideList.Append(s.storeItem(db, st, chosen))
		}
	}
}

// entries are what the site keeps of kind id.
func (s *storage) entries(id string) []entry {
	var pairs [][2]string
	switch id {
	case cookiesKind:
		out := make([]entry, len(s.kept.Cookies))
		for i := range s.kept.Cookies {
			c := &s.kept.Cookies[i]
			out[i] = entry{key: c.Name, value: c.Value, cookie: c}
		}
		return out
	case localKind:
		pairs = s.kept.Local
	case sessionKind:
		pairs = s.kept.Session
	}
	out := make([]entry, len(pairs))
	for i, pair := range pairs {
		out[i] = entry{key: pair[0], value: pair[1]}
	}
	return out
}

// filtered are the entries whose key or value holds filter, whatever
// its case.
func filtered(all []entry, filter string) []entry {
	filter = strings.ToLower(strings.TrimSpace(filter))
	if filter == "" {
		return all
	}
	var kept []entry
	for _, e := range all {
		if strings.Contains(strings.ToLower(e.key), filter) || strings.Contains(strings.ToLower(e.value), filter) {
			kept = append(kept, e)
		}
	}
	return kept
}

// storedSummary counts the entries listed, of all, and their size.
func storedSummary(id string, kept []entry, all int) string {
	noun := "keys"
	if id == cookiesKind {
		noun = cookiesKind
	}
	count := strconv.Itoa(len(kept))
	if len(kept) != all {
		count += " of " + strconv.Itoa(all)
	}
	if id == cookiesKind {
		return count + " " + noun
	}
	total := 0
	for _, e := range kept {
		total += len(e.value)
	}
	return count + " " + noun + " · " + sizeOf(total)
}

// row is an entry's row in the table of kind k.
func (s *storage) row(k kind, e entry) Row {
	args := []ui.Arg{
		ui.ID("dt-storage-" + k.row + "-" + e.key),
		ui.TabIndex(0),
		ui.OnClick(func() {
			s.state().Selected[k.id] = e.key
			s.list()
		}),
	}
	if e.cookie != nil {
		return Row{Args: args, Cells: cookieCells(*e.cookie), Keys: cookieKeys(*e.cookie)}
	}
	cells := []*ui.Node{
		html.Span(ui.Text(cut(e.key))),
		html.Span(ui.Class("dt-quiet"), ui.Text(cut(e.value))),
		sizeCell(len(e.value)),
	}
	keys := []Key{
		Text(e.key),
		Text(cut(e.value)),
		Number(float64(len(e.value))),
	}
	return Row{Args: args, Cells: cells, Keys: keys}
}

// sizeCell is a size, marked large past largeValue.
func sizeCell(size int) *ui.Node {
	cell := html.Span(ui.Text(sizeOf(size)))
	if size > largeValue {
		cell.Append(html.Span(ui.Class("dt-large"), ui.Text("large")))
	}
	return cell
}

// sizeOf is a size in bytes as the tab says it: 919 kB, 1.0 MB.
func sizeOf(n int) string {
	switch {
	case n < 1000:
		return strconv.Itoa(n) + " B"
	case n < 1_000_000:
		return rounded(float64(n)/1000) + " kB"
	}
	return rounded(float64(n)/1_000_000) + " MB"
}

// rounded is x to a tenth below 10, to a unit above.
func rounded(x float64) string {
	if x < 10 {
		return strconv.FormatFloat(x, 'f', 1, 64)
	}
	return strconv.FormatFloat(x, 'f', 0, 64)
}

// kindOf is the kind of id, local storage for one not known.
func kindOf(id string) kind {
	for _, k := range storedKinds {
		if k.id == id {
			return k
		}
	}
	return storedKinds[1]
}

func none(text string) *ui.Node {
	return html.Div(ui.Class("dt-none"), ui.Text(text))
}

// copy puts text on the clipboard, when the host has one.
func (p *Panel) copy(text string) {
	if p.host.Copy != nil {
		p.host.Copy(text)
	}
}

// cut is text as a row shows it: whole when short, else its first
// shownRunes runes and an ellipsis.
func cut(text string) string {
	if utf8.RuneCountInString(text) <= shownRunes {
		return text
	}
	runes := []rune(text[:min(len(text), shownRunes*utf8.UTFMax)])
	return string(runes[:shownRunes]) + "…"
}

// grouped is n with its thousands parted by commas, as 1,000,000.
func grouped(n int) string {
	digits := strconv.Itoa(n)
	var b strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(digit)
	}
	return b.String()
}
