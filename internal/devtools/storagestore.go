package devtools

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/idb"
)

const (
	// storePrefix begins the section of a database's store.
	storePrefix = "idb:"
	// pageRecords is how many records a store lists at first, and how
	// many more Load more adds.
	pageRecords = 50
)

// isoDate is how a date kept as text begins.
var isoDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}`)

// shownStore is a store of a database as the tab shows it.
type shownStore struct {
	db    idb.Info
	store idb.StoreInfo
	// section is its section, id its part of the IDs of its elements.
	section, id string
}

// storeSection is the section of a database's store.
func storeSection(db, store string) string {
	return storePrefix + db + "\x00" + store
}

// storeOf is the store a section shows, false for another section.
func (s *storage) storeOf(section string) (shownStore, bool) {
	for _, db := range s.kept.Databases {
		for _, st := range db.Stores {
			if storeSection(db.Name, st.Name) == section {
				return shownStore{db: db, store: st, section: section, id: db.Name + "-" + st.Name}, true
			}
		}
	}
	return shownStore{}, false
}

// storeItem is a store's item in the sidebar, which shows it.
func (s *storage) storeItem(db idb.Info, st idb.StoreInfo, chosen string) *ui.Node {
	section := storeSection(db.Name, st.Name)
	item := html.Div(
		ui.ID("dt-storage-side-idb-"+db.Name+"-"+st.Name),
		ui.Class("dt-storage-item", "dt-storage-store"),
		ui.TabIndex(0),
		html.Span(ui.Text(cut(st.Name))),
		html.Span(ui.Class("dt-storage-count"), ui.Text(strconv.Itoa(st.Count))),
		ui.OnClick(func() {
			s.state().Section = section
			s.list()
		}),
	)
	toggle(item, "chosen", section == chosen)
	return item
}

// browsing is how the store is read: by its index chosen, else by its
// date when it has one, the latest first, else by its keys; the
// records the filter's key range keeps; those loaded.
func (s *storage) browsing(st shownStore) idb.Browsing {
	state := s.state()
	dated := s.dateIndex(st)
	by, chosen := state.Index[st.section]
	if !chosen {
		by = dated
	}
	b := idb.Browsing{
		Database:   st.db.Name,
		Store:      st.store.Name,
		Index:      by,
		Descending: by != "" && by == dated,
		Limit:      pageRecords,
	}
	if loaded := state.Loaded[st.section]; loaded > 0 {
		b.Limit = loaded
	}
	if filter := state.Filter; filter != "" {
		b.Keys = idb.Range{Lower: idb.Text(filter), Upper: idb.Text(filter + "￿")}
	}
	return b
}

// dateIndex is the store's first index whose field holds a date, read
// on its first record, "" for none.
func (s *storage) dateIndex(st shownStore) string {
	first := s.browse(idb.Browsing{Database: st.db.Name, Store: st.store.Name, Limit: 1})
	if len(first.Records) == 0 {
		return ""
	}
	value, err := readClone(first.Records[0].Value)
	if err != nil {
		return ""
	}
	for _, x := range st.store.Indexes {
		switch field := fieldAt(value, keyPathOf(x.KeyPath)).(type) {
		case time.Time:
			return x.Name
		case string:
			if isoDate.MatchString(field) {
				return x.Name
			}
		}
	}
	return ""
}

func (s *storage) browse(b idb.Browsing) idb.Page {
	if s.p.host.Browse == nil {
		return idb.Page{}
	}
	return s.p.host.Browse(b)
}

// listStore shows a store: its bar, a page of its records, and the
// detail of the one selected.
func (s *storage) listStore(st shownStore) {
	state := s.state()
	b := s.browsing(st)
	page := s.browse(b)
	count := strconv.Itoa(page.Total)
	if b.Keys != (idb.Range{}) {
		count += " of " + strconv.Itoa(st.store.Count)
	}
	s.summary.SetText(count + " records")
	s.storeBar(st, b.Index)

	table := s.storeTable(st)
	records := make(map[string]storedRecord, len(page.Records))
	rows := make([]Row, len(page.Records))
	for i, found := range page.Records {
		r := readRecord(found)
		records[r.key] = r
		rows[i] = s.recordRow(st, r)
	}
	table.Fill(rows)
	fill(s.table, table.Node())
	if page.Total == 0 {
		s.table.Append(none("The store holds no record."))
	}
	if len(page.Records) < page.Total {
		more := html.Div(
			ui.ID("dt-storage-more"),
			html.Span(ui.Text("Showing "+strconv.Itoa(len(page.Records))+" of "+count+" records")),
			html.Button(ui.ID("dt-storage-more-load"), ui.Text("Load 50 more"), ui.OnClick(func() {
				state.Loaded[st.section] = len(page.Records) + pageRecords
				s.list()
			})),
		)
		s.table.Append(more)
	}

	key, chosen := state.Selected[st.section]
	rowsShown := table.Node().Children()[1:]
	if (!chosen || records[key].key == "") && len(rowsShown) > 0 {
		key = strings.TrimPrefix(rowsShown[0].ID(), "dt-storage-record-")
	}
	for _, row := range rowsShown {
		toggle(row, "selected", row.ID() == "dt-storage-record-"+key)
	}
	s.showRecord(st, records[key])
}

// storeBar names the store, its key path and count, and the ways it is
// browsed: by its primary key or by one of its indexes.
func (s *storage) storeBar(st shownStore, by string) {
	path := keyPathOf(st.store.KeyPath)
	about := "key path " + path + " · " + strconv.Itoa(st.store.Count) + " records"
	if path == "" {
		about = "keys of its own · " + strconv.Itoa(st.store.Count) + " records"
	}
	fill(s.store,
		html.Span(ui.Class("dt-storage-store-name"), ui.Text(cut(st.db.Name)+" › "+cut(st.store.Name))),
		html.Span(ui.Class("dt-storage-meta"), ui.Text(about)),
		html.Div(ui.Class("dt-space")),
		html.Span(ui.Class("dt-storage-meta"), ui.Text("Browse by")),
		s.byButton(st, "primary", "Primary key", "", by == ""),
	)
	for _, x := range st.store.Indexes {
		s.store.Append(s.byButton(st, x.Name, x.Name, x.Name, by == x.Name))
	}
	s.store.AddClass("shown")
}

// byButton is a way to browse the store, by index, "" for its keys.
func (s *storage) byButton(st shownStore, id, label, index string, chosen bool) *ui.Node {
	button := html.Button(
		ui.ID("dt-storage-by-"+id),
		ui.Class("dt-chip"),
		ui.Text(label),
		ui.OnClick(func() {
			state := s.state()
			state.Index[st.section] = index
			delete(state.Loaded, st.section)
			delete(state.Selected, st.section)
			s.list()
		}),
	)
	toggle(button, "chosen", chosen)
	return button
}

// storeTable is the store's table: its key named by its key path, its
// value, a column a index and its size.
func (s *storage) storeTable(st shownStore) *Table {
	if table := s.tables[st.section]; table != nil {
		return table
	}
	key := "Key"
	if path := keyPathOf(st.store.KeyPath); path != "" {
		key += " (" + path + ")"
	}
	shown := []Column{
		{ID: "key", Name: key, Width: 160},
		{ID: valueID, Name: valueColumn},
	}
	for _, x := range st.store.Indexes {
		shown = append(shown, Column{ID: "index-" + x.Name, Name: keyPathOf(x.KeyPath), Width: 140})
	}
	shown = append(shown, Column{ID: sizeID, Name: sizeColumn, Width: 80, Number: true})
	table := s.p.Table("storage-idb-"+st.id, shown)
	s.tables[st.section] = table
	return table
}

// storedRecord is a record as the tab shows it.
type storedRecord struct {
	key   string
	value any
	size  int
	err   error
}

func readRecord(found idb.Found) storedRecord {
	value, err := readClone(found.Value)
	return storedRecord{
		key:   keyText(found.Primary),
		value: value,
		size:  len(found.Primary) + len(found.Value),
		err:   err,
	}
}

// recordRow is a record's row: its key, its value on one line, its
// indexed fields and its size.
func (s *storage) recordRow(st shownStore, r storedRecord) Row {
	summary := cut(cloneJSON(r.value, ""))
	if r.err != nil {
		summary = "(a value light cannot read)"
	}
	cells := []*ui.Node{
		html.Span(ui.Text(cut(r.key))),
		html.Span(ui.Class("dt-quiet"), ui.Text(summary)),
	}
	keys := []Key{
		Text(r.key),
		Text(summary),
	}
	for _, x := range st.store.Indexes {
		shown := fieldText(fieldAt(r.value, keyPathOf(x.KeyPath)))
		cells = append(cells, html.Span(ui.Text(cut(shown))))
		keys = append(keys, Text(shown))
	}
	cells = append(cells, sizeCell(r.size))
	keys = append(keys, Number(float64(r.size)))
	args := []ui.Arg{
		ui.ID("dt-storage-record-" + r.key),
		ui.TabIndex(0),
		ui.OnClick(func() {
			s.state().Selected[st.section] = r.key
			s.list()
		}),
	}
	return Row{Args: args, Cells: cells, Keys: keys}
}

// showRecord fills the detail with a record: its key, size and place,
// the buttons that copy it, its key path, indexes and indexed fields,
// and its value as JSON.
func (s *storage) showRecord(st shownStore, r storedRecord) {
	if r.key == "" {
		fill(s.detail,
			html.Div(ui.Class("dt-storage-head"),
				html.Div(ui.Class("dt-storage-kind"), ui.Text("IndexedDB record")),
				html.Div(ui.Class("dt-storage-key"), ui.Text("Nothing selected"))))
		return
	}
	pretty := cloneJSON(r.value, "  ")
	place := st.db.Name + " v" + strconv.FormatUint(st.db.Version, 10) + " › " + st.store.Name
	copyValue := html.Button(
		ui.ID("dt-storage-copy"),
		ui.Text("Copy value"),
		ui.OnClick(func() { s.p.copy(pretty) }),
	)
	copyJSON := html.Button(
		ui.ID("dt-storage-copy-json"),
		ui.Text("Copy as JSON"),
		ui.OnClick(func() { s.p.copy(`{"key":` + quoted(r.key) + `,"value":` + cloneJSON(r.value, "") + `}`) }),
	)
	fill(s.detail,
		html.Div(
			ui.Class("dt-storage-head"),
			html.Div(ui.Class("dt-storage-kind"), ui.Text("IndexedDB record")),
			html.Div(ui.Class("dt-storage-key"), ui.Text(cutBytes(r.key, previewBytes))),
			html.Div(ui.Class("dt-storage-meta"), ui.Text(sizeOf(r.size)+" · "+place)),
			html.Div(ui.Class("dt-storage-buttons"), copyValue, copyJSON),
		),
		s.sizeAttrs(recordAttributes(st, r)),
	)
	shown, whole := preview(pretty)
	s.detail.Append(
		html.Div(ui.Class("dt-storage-kind", "dt-storage-label-value"), ui.Text("Value")),
		html.Pre(ui.ID("dt-storage-preview"), ui.Text(shown)),
	)
	if !whole {
		s.detail.Append(html.Div(ui.ID("dt-storage-cut"), ui.Text("Showing the first 4 kB. Copy value takes it all.")))
	}
}

// recordAttributes are a record's key path, its store's indexes and
// its indexed fields.
func recordAttributes(st shownStore, r storedRecord) *ui.Node {
	var indexes []string
	for _, x := range st.store.Indexes {
		about := keyPathOf(x.KeyPath)
		if x.Multi {
			about += ", multi-entry"
		}
		if x.Unique {
			about += ", unique"
		}
		indexes = append(indexes, x.Name+" ("+about+")")
	}
	pairs := [][2]string{
		{"Key path", keyPathOf(st.store.KeyPath)},
		{"Indexes", strings.Join(indexes, ", ")},
	}
	for _, x := range st.store.Indexes {
		path := keyPathOf(x.KeyPath)
		pairs = append(pairs, [2]string{path, fieldText(fieldAt(r.value, path))})
	}
	grid := html.Div(ui.Class("dt-storage-attrs"))
	for _, pair := range pairs {
		grid.Append(
			html.Span(ui.Class("dt-storage-attr"), ui.Text(pair[0])),
			html.Span(ui.Text(cut(pair[1]))),
		)
	}
	return grid
}

// fieldText is a field as a cell shows it: a text as it is, the items
// of a list parted by commas, the rest as JSON.
func fieldText(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = fieldText(item)
		}
		return strings.Join(parts, ", ")
	}
	return strings.Trim(cloneJSON(value, ""), `"`)
}

// keyText is a key as the tab shows it: a text without its quotes.
func keyText(k idb.Key) string {
	shown := k.String()
	if text, err := strconv.Unquote(shown); err == nil {
		return text
	}
	return shown
}

// keyPathOf is a key path as light keeps it, JSON, as the tab says it:
// "" for none, the paths of a list parted by commas.
func keyPathOf(kept string) string {
	var path any
	if err := json.Unmarshal([]byte(kept), &path); err != nil {
		return kept
	}
	switch p := path.(type) {
	case string:
		return p
	case []any:
		parts := make([]string, len(p))
		for i, part := range p {
			parts[i], _ = part.(string)
		}
		return strings.Join(parts, ", ")
	}
	return ""
}
