//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the Storage tab is checked against the window's clipboard

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/light/pkg/config"
)

// notesSite is a site whose page keeps a thousand notes in a store
// with an index on their date and one on their tags, and two outbox
// messages in a store with no date: n0999 is the latest note.
func notesSite(t *testing.T) string {
	t.Helper()
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<title>Notes</title><script>
			const open = indexedDB.open("notes-db", 3);
			open.onupgradeneeded = () => {
				const db = open.result;
				const notes = db.createObjectStore("notes", { keyPath: "id" });
				notes.createIndex("byUpdated", "updatedAt");
				notes.createIndex("byTag", "tags", { multiEntry: true });
				const outbox = db.createObjectStore("outbox", { keyPath: "id" });
				for (let i = 0; i < 1000; i++) {
					const id = "n" + String(i).padStart(4, "0");
					notes.put({ id: id, title: "Note " + i, updatedAt: new Date(Date.UTC(2026, 0, 1) + i * 60000),
						tags: i % 2 ? ["home"] : ["work", "inbox"] });
				}
				outbox.put({ id: "m2", to: "ann" });
				outbox.put({ id: "m1", to: "bob" });
			};
			open.onsuccess = () => { document.title = "Kept"; };
		</script>`),
	})
	return srv.URL
}

func TestAStoreOfAThousandRecordsOpensAtOnceWithFiftyTheLatestFirst(t *testing.T) {
	d := drive(t)
	openStorage(t, d, notesSite(t)+"/")
	began := time.Now()
	d.clickOn("#dt-storage-side-idb-notes-db-notes")
	if took := time.Since(began); took > time.Second {
		t.Errorf("a store of a thousand records took %v to open", took)
	}
	rows := d.rowsOf("storage-idb-notes-db-notes")
	if len(rows) != 50 || rows[0] != "dt-storage-record-n0999" || rows[49] != "dt-storage-record-n0950" {
		t.Fatalf("the store lists %d records, from %v: not the 50 latest, latest first", len(rows), rows[:1])
	}
	bar := d.shownText("#dt-storage-store")
	for _, want := range []string{"notes-db › notes", "key path id · 1000 records", "Browse by", "Primary key",
		"byTag", "byUpdated"} {
		if !strings.Contains(bar, want) {
			t.Errorf("the store's bar does not say %q: %q", want, bar)
		}
	}
	if !d.doc.ByID("dt-storage-by-byUpdated").HasClass("chosen") {
		t.Error("the store is not browsed by its date")
	}
	head := d.shownText("#dt-table-storage-idb-notes-db-notes")
	for _, want := range []string{"Key (id)", "Value", "updatedAt", "tags", "Size"} {
		if !strings.Contains(head, want) {
			t.Errorf("the store's table has no %q column", want)
		}
	}
	if got := d.shownText("#dt-storage-more"); !strings.Contains(got, "Showing 50 of 1000 records") {
		t.Errorf("the table's foot reads %q", got)
	}

	detail := d.shownText("#dt-storage-detail")
	for _, want := range []string{"IndexedDB record", "n0999", "notes-db v3 › notes", "Key path", "Indexes",
		"byTag (tags, multi-entry)", "byUpdated (updatedAt)"} {
		if !strings.Contains(detail, want) {
			t.Errorf("the record's detail does not say %q", want)
		}
	}
	preview := d.doc.ByID("dt-storage-preview").Text()
	if !strings.Contains(preview, "\"title\": \"Note 999\"") || !strings.Contains(preview,
		"\"updatedAt\": \"2026-01-01T16:39:00.000Z\"") {
		t.Errorf("the record's preview reads %q", preview)
	}
	d.clickOn("#dt-storage-copy-json")
	var copied struct {
		Key   string         `json:"key"`
		Value map[string]any `json:"value"`
	}
	if err := json.Unmarshal([]byte(d.win.Clipboard()), &copied); err != nil || copied.Key != "n0999" ||
		copied.Value["title"] != "Note 999" {
		t.Errorf("Copy as JSON put %q, %v", d.win.Clipboard(), err)
	}

	d.clickOn("#dt-storage-more-load")
	if loaded := d.rowsOf("storage-idb-notes-db-notes"); len(loaded) != 100 || loaded[99] != "dt-storage-record-n0900" {
		t.Fatalf("Load 50 more leaves %d records", len(loaded))
	}
	d.clickOn("#dt-storage-by-primary")
	if byKey := d.rowsOf("storage-idb-notes-db-notes"); len(byKey) != 50 || byKey[0] != "dt-storage-record-n0000" {
		t.Fatalf("by its primary key the store lists %d records from %v", len(byKey), byKey[:1])
	}
	d.clean()
}

func TestLoadMoreStandsAfterTheLastRowOfATableThatScrollsBothWays(t *testing.T) {
	d := drive(t)
	d.configure(func(c *config.Config) {
		*c = c.WithWidth("storage-idb-notes-db-notes.key", 1500)
	})
	openStorage(t, d, notesSite(t)+"/")
	d.clickOn("#dt-storage-side-idb-notes-db-notes")
	scrolled := d.doc.ByID("dt-storage-table")
	table := d.doc.ByID("dt-table-storage-idb-notes-db-notes")
	boxes, _ := d.doc.BoxesOf(scrolled)
	if boxes.Scrollable.X <= boxes.Padding.W || boxes.Scrollable.Y <= boxes.Padding.H {
		t.Fatalf("the table holds %v in %v: it should scroll both ways", boxes.Scrollable, boxes.Padding)
	}

	more := d.doc.ByID("dt-storage-more")
	if more.Parent() != scrolled {
		t.Fatal("Load 50 more is not in what the table scrolls")
	}
	rows := table.Children()
	last, _ := d.doc.BoxOf(rows[len(rows)-1])
	foot, _ := d.doc.BoxOf(more)
	if foot.Y < last.Y+last.H-0.5 {
		t.Fatalf("Load 50 more stands at %v, not after the last row at %v", foot, last)
	}

	d.clickOn("#dt-storage-more-load")

	loaded := d.rowsOf("storage-idb-notes-db-notes")
	if len(loaded) != 100 {
		t.Fatalf("a click on Load 50 more leaves %d records", len(loaded))
	}
	view, _ := d.doc.BoxOf(scrolled)
	next, _ := d.doc.BoxOf(d.doc.ByID("dt-storage-record-n0949"))
	if next.Y < view.Y || next.Y+next.H > view.Y+view.H {
		t.Errorf("the first record loaded is at %v, out of the table's view %v", next, view)
	}
	d.clean()
}

func TestAStoreWithNoDateListsByKeyAndItsFilterIsAKeyRange(t *testing.T) {
	d := drive(t)
	openStorage(t, d, notesSite(t)+"/")
	d.clickOn("#dt-storage-side-idb-notes-db-outbox")
	if rows := d.rowsOf("storage-idb-notes-db-outbox"); len(rows) != 2 || rows[0] != "dt-storage-record-m1" {
		t.Fatalf("a store with no date lists %v, not by key", rows)
	}
	if d.doc.ByID("dt-storage-more") != nil {
		t.Error("a store listed whole offers to load more")
	}

	d.clickOn("#dt-storage-side-idb-notes-db-notes")
	d.clickOn("#dt-storage-filter")
	d.ok("POST", "/{s}/actions", keys("n", "0", "9"))
	d.world.RunFrames(2)
	rows := d.rowsOf("storage-idb-notes-db-notes")
	if len(rows) != 50 || rows[0] != "dt-storage-record-n0999" || rows[49] != "dt-storage-record-n0950" {
		t.Fatalf("filtered by n09 the store lists %d records from %v", len(rows), rows[:1])
	}
	if got := d.shownText("#dt-storage-summary"); got != "100 of 1000 records" {
		t.Errorf("the summary reads %q", got)
	}
	if hint, _ := d.doc.ByID("dt-storage-filter").Attr("placeholder"); hint != "Filter by key range" {
		t.Errorf("a store's filter says %q", hint)
	}
	d.clean()
}
