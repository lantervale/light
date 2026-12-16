//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the Storage tab is checked against the window's clipboard and settings

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lantervale/ember/input"
)

// keepingSite is a site whose page keeps a value of a million characters,
// a JSON value and a short one in localStorage, two keys in
// sessionStorage, a cookie and a database; /bare keeps nothing.
func keepingSite(t *testing.T) string {
	t.Helper()
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<title>Keeper</title><script>
			localStorage.setItem("modules", "head-" + "x".repeat(999990) + "-tail");
			localStorage.setItem("settings", '{"fontSize":15,"tags":["inbox"]}');
			localStorage.setItem("theme", "dusk");
			sessionStorage.setItem("draft", "Milk, eggs, coffee beans");
			sessionStorage.setItem("tab-id", "6c1f0e9a");
			document.cookie = "flavour=dark; path=/";
			const open = indexedDB.open("notes-db", 3);
			open.onupgradeneeded = () => {
				const notes = open.result.createObjectStore("notes", { keyPath: "id" });
				notes.createIndex("byTag", "tags", { multiEntry: true });
				for (const id of ["n1", "n2", "n3"]) notes.put({ id: id, tags: ["home"] });
			};
			open.onsuccess = () => { document.title = "Kept"; };
		</script>`),
		"/bare": typed("text/html", `<title>Bare</title><p>Nothing kept.`),
	})
	return srv.URL
}

// openStorage opens the developer tools on Storage over WebDriver, in
// light's own window, and says how long the tab took to show.
func openStorage(t *testing.T, d *driven, address string) time.Duration {
	t.Helper()
	d.begin("{}")
	d.open(address)
	d.until("the page kept its database", func() bool { return d.text("/{s}/title") == "Kept" })
	d.ok("POST", "/{s}/light/devtools", `{"open":true}`)
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	began := time.Now()
	d.clickOn("#dt-tab-storage")
	return time.Since(began)
}

// clickOn clicks the element of light's window selector finds.
func (d *driven) clickOn(selector string) {
	d.t.Helper()
	d.ok("POST", "/{s}/element/"+d.find(selector)+"/click", "{}")
	d.world.RunFrames(2)
}

// shownText is the text of the element of light's window selector
// finds.
func (d *driven) shownText(selector string) string {
	d.t.Helper()
	return d.text("/{s}/element/" + d.find(selector) + "/text")
}

// rowsOf are the IDs of the rows a table of the Storage tab shows, top
// to bottom.
func (d *driven) rowsOf(table string) []string {
	var ids []string
	for _, row := range d.doc.ByID("dt-table-" + table).Children()[1:] {
		ids = append(ids, row.ID())
	}
	return ids
}

func TestTheStorageTabListsLocalStorageLargestFirstAndShowsTheValueSelected(t *testing.T) {
	d := drive(t)
	took := openStorage(t, d, keepingSite(t)+"/")
	if took > time.Second {
		t.Errorf("the Storage tab took %v to open on a value of a million characters", took)
	}
	for selector, want := range map[string]string{
		"#dt-storage-side-cookies": "Cookies1",
		"#dt-storage-side-local":   "Local storage3",
		"#dt-storage-side-session": "Session storage2",
	} {
		if got := strings.ReplaceAll(d.shownText(selector), "\n", ""); got != want {
			t.Errorf("the sidebar's %s reads %q, not %q", selector, got, want)
		}
	}
	rows := d.rowsOf("storage-local")
	if len(rows) != 3 || rows[0] != "dt-storage-local-modules" || rows[2] != "dt-storage-local-theme" {
		t.Fatalf("local storage lists %v, not the largest first", rows)
	}
	if row := d.doc.ByID(rows[0]); !row.HasClass("selected") || !strings.Contains(row.Text(), "large") {
		t.Errorf("the largest value is not selected and marked large: %q", row.Text())
	}
	if shown := len(d.doc.ByID("dt-storage").Text()); shown > 12000 {
		t.Fatalf("the tab shows %d characters of a value of a million", shown)
	}
	detail := d.shownText("#dt-storage-detail")
	for _, want := range []string{"Local storage key", "modules", "1,000,000 characters", "1.0 MB", "Copy value",
		"Copy as JSON", "Showing the first 4 kB. Copy value takes all 1,000,000 characters."} {
		if !strings.Contains(detail, want) {
			t.Errorf("the detail does not say %q", want)
		}
	}
	preview := strings.ReplaceAll(d.doc.ByID("dt-storage-preview").Text(), "\u200b", "")
	if len(preview) != 4096 || !strings.HasPrefix(preview, "head-xxx") {
		t.Errorf("the preview holds %d characters, not the first 4 kB", len(preview))
	}
	d.clickOn("#dt-storage-copy")
	if copied := d.win.Clipboard(); len(copied) != 1000000 || !strings.HasSuffix(copied, "-tail") {
		t.Fatalf("Copy value put %d characters on the clipboard", len(copied))
	}

	d.clickOn("#dt-storage-local-settings")
	preview = d.doc.ByID("dt-storage-preview").Text()
	if !strings.Contains(preview, "{\n  \"fontSize\": 15,\n  \"tags\": [\n    \"inbox\"\n  ]\n}") {
		t.Errorf("the JSON value is not shown pretty: %q", preview)
	}
	d.clickOn("#dt-storage-copy-json")
	if got, want := d.win.Clipboard(), `{"key":"settings","value":"{\"fontSize\":15,\"tags\":[\"inbox\"]}"}`; got != want {
		t.Errorf("Copy as JSON put %s", got)
	}

	d.clickOn("#dt-column-storage-local-size")
	if sorted := d.rowsOf("storage-local"); sorted[0] != "dt-storage-local-theme" {
		t.Fatalf("a click on Size, sorted largest first, leaves %v", sorted)
	}
	d.clean()
}

func TestTheStorageTabShowsSessionStorageCookiesAndWhatAKindLacks(t *testing.T) {
	d := drive(t)
	site := keepingSite(t)
	openStorage(t, d, site+"/")
	d.clickOn("#dt-storage-side-session")
	if rows := d.rowsOf("storage-session"); len(rows) != 2 || rows[0] != "dt-storage-session-draft" {
		t.Fatalf("session storage lists %v", rows)
	}
	if got := d.shownText("#dt-storage-summary"); got != "2 keys · 32 B" {
		t.Errorf("the summary of session storage reads %q", got)
	}
	d.clickOn("#dt-storage-side-cookies")
	row := d.shownText("#dt-storage-cookie-flavour")
	for _, want := range []string{"flavour", "dark", "127.0.0.1", "Session", "Lax"} {
		if !strings.Contains(row, want) {
			t.Errorf("the cookie's row does not say %q: %q", want, row)
		}
	}
	detail := d.shownText("#dt-storage-detail")
	for _, want := range []string{"Cookie", "Domain", "Path", "Expires", "Flags", "When the session ends"} {
		if !strings.Contains(detail, want) {
			t.Errorf("the cookie's detail does not say %q: %q", want, detail)
		}
	}

	d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
	d.open(strings.Replace(site, "127.0.0.1", "localhost", 1) + "/bare")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	d.clickOn("#dt-storage-refresh")
	d.clickOn("#dt-storage-side-session")
	if got := d.shownText("#dt-storage-table"); !strings.Contains(got, "This tab keeps nothing for the site.") {
		t.Errorf("an empty session storage reads %q", got)
	}
	d.clean()
}

func TestTheStorageTabsFilterKeepsTheKeysAndValuesThatMatch(t *testing.T) {
	d := drive(t)
	openStorage(t, d, keepingSite(t)+"/")
	d.clickOn("#dt-storage-filter")
	d.ok("POST", "/{s}/actions", keys("f", "o", "n", "t"))
	d.world.RunFrames(2)
	if rows := d.rowsOf("storage-local"); len(rows) != 1 || rows[0] != "dt-storage-local-settings" {
		t.Fatalf("filtered by %q local storage lists %v", "font", rows)
	}
	if got := d.shownText("#dt-storage-summary"); !strings.HasPrefix(got, "1 of 3 keys") {
		t.Errorf("the summary reads %q", got)
	}
	d.clean()
}

func TestTheStorageTabsSidebarAndDetailAreDraggedAndKept(t *testing.T) {
	d := drive(t)
	openStorage(t, d, keepingSite(t)+"/")
	side := d.columnWidth("dt-storage-side")
	d.dragBy(d.find("#dt-grip-storage-side"), 40)
	if got := d.columnWidth("dt-storage-side"); got != side+40 || d.config.Width("storage.side") != int(side+40) {
		t.Fatalf("the sidebar dragged 40 to the right is %v wide, was %v; the settings keep %q", got, side,
			d.config.ToolsWidths)
	}
	detail := d.columnWidth("dt-storage-detail")
	d.dragBy(d.find("#dt-grip-storage-detail"), -50)
	if got := d.columnWidth("dt-storage-detail"); got != detail+50 || d.config.Width("storage.detail") != int(got) {
		t.Fatalf("the detail dragged 50 to the left is %v wide, was %v; the settings keep %q", got, detail,
			d.config.ToolsWidths)
	}
	d.clean()
}

func TestTheStorageTabsSidebarListsTheDatabasesAndTheirStores(t *testing.T) {
	d := drive(t)
	openStorage(t, d, keepingSite(t)+"/")
	side := d.shownText("#dt-storage-side")
	for _, want := range []string{"IndexedDB\n1", "notes-db · v3", "notes\n3"} {
		if !strings.Contains(side, want) {
			t.Errorf("the sidebar does not say %q: %q", want, side)
		}
	}
	d.clean()
}

func TestTextCopiedFromThePreviewHasNoneOfTheBreaksItWrapsAt(t *testing.T) {
	d := drive(t)
	openStorage(t, d, keepingSite(t)+"/")
	preview := d.doc.ByID("dt-storage-preview")
	if !strings.Contains(preview.Text(), "\u200b") {
		t.Fatal("the preview of a run with no space has no break to wrap at")
	}
	box, _ := d.doc.BoxOf(preview)
	from := strconv.Itoa(int(box.X) + 2)
	to := strconv.Itoa(int(box.X + box.W - 4))
	top := strconv.Itoa(int(box.Y) + 4)
	below := strconv.Itoa(int(box.Y) + 40)
	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"pointer","id":"mouse","actions":[
		{"type":"pointerMove","x":`+from+`,"y":`+top+`},
		{"type":"pointerDown","button":0},{"type":"pause","duration":20},
		{"type":"pointerMove","x":`+to+`,"y":`+top+`},
		{"type":"pointerMove","x":`+to+`,"y":`+below+`},
		{"type":"pause","duration":20},{"type":"pointerUp","button":0}]}]}`)
	d.ok("DELETE", "/{s}/actions", "")
	d.world.RunFrames(2)
	if selected := d.doc.Selection().Text; len(selected) <= 64 {
		t.Fatalf("the selection, %d characters, crosses no break", len(selected))
	}

	held := "\uE009"
	if command(d.system) == input.KeySuper {
		held = "\uE03D"
	}
	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"key","id":"keys","actions":[
		{"type":"keyDown","value":"`+held+`"},{"type":"keyDown","value":"c"},
		{"type":"keyUp","value":"c"},{"type":"keyUp","value":"`+held+`"}]}]}`)
	d.world.RunFrames(3)
	copied := d.win.Clipboard()
	value := "head-" + strings.Repeat("x", 999990) + "-tail"
	if strings.Contains(copied, "\u200b") || len(copied) <= 64 || !strings.HasPrefix(value, copied) {
		t.Fatalf("the clipboard holds %d characters, not the value's own: %q", len(copied), copied)
	}
	if markup := d.win.ClipboardHTML(); strings.Contains(markup, "\u200b") {
		t.Fatalf("the clipboard's markup holds the breaks: %q", markup)
	}
	d.clean()
}
