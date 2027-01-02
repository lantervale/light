//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the Tuning page is checked against the settings it writes and what it applies

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/pkg/config"
)

func TestTheStylesheetCacheIsTunedOnItsPageAndKept(t *testing.T) {
	dir := t.TempDir()
	d := driveWith(t, Options{Dir: dir, Downloads: t.TempDir()})
	d.begin("{}")
	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	if limit, _ := css.KeptSheets(); limit != 64<<20 {
		t.Fatalf("light keeps %d bytes of sheets parsed at first, not 64 MB", limit)
	}

	row := d.text("/{s}/element/" + d.find("#tune-sheet-cache-row") + "/text")
	for _, said := range []string{"Stylesheet cache", "Higher:", "Lower:", "0 keeps none"} {
		if !strings.Contains(row, said) {
			t.Errorf("the row does not say %q: %q", said, row)
		}
	}

	field := d.find("#tune-sheet-cache")
	d.ok("POST", "/{s}/element/"+field+"/click", "{}")
	d.ok("POST", "/{s}/actions", keys("\uE003", "\uE003", "4", "\uE007"))
	if d.config.SheetCache != 4 {
		t.Fatalf("the setting is %d MB after 4 was typed", d.config.SheetCache)
	}
	if limit, _ := css.KeptSheets(); limit != 4<<20 {
		t.Fatalf("ember keeps %d bytes of sheets parsed, not 4 MB", limit)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	kept, err := config.Load(filepath.Join(dir, configFile))
	if err != nil || kept.SheetCache != 4 {
		t.Fatalf("the file holds %d MB, %v", kept.SheetCache, err)
	}
	css.KeepParsedSheets(64 << 20)
}

func TestTheFontCacheIsTunedOnItsPageAndKept(t *testing.T) {
	dir := t.TempDir()
	d := driveWith(t, Options{Dir: dir, Downloads: t.TempDir()})
	d.begin("{}")
	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)

	row := d.text("/{s}/element/" + d.find("#tune-font-cache-row") + "/text")
	for _, said := range []string{"Font cache", "Higher:", "Lower:", "0 keeps none"} {
		if !strings.Contains(row, said) {
			t.Errorf("the row does not say %q: %q", said, row)
		}
	}

	field := d.find("#tune-font-cache")
	d.ok("POST", "/{s}/element/"+field+"/click", "{}")
	d.ok("POST", "/{s}/actions", keys("\uE003", "\uE003", "4", "\uE007"))
	if d.config.FontCache != 4 {
		t.Fatalf("the setting is %d MB after 4 was typed", d.config.FontCache)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	kept, err := config.Load(filepath.Join(dir, configFile))
	if err != nil || kept.FontCache != 4 {
		t.Fatalf("the file holds %d MB, %v", kept.FontCache, err)
	}
}

// keys are Perform Actions pressing and letting go of each key in turn,
// as light's own window hears them.
func keys(pressed ...string) string {
	var steps []string
	for _, key := range pressed {
		steps = append(steps, `{"type":"keyDown","value":"`+key+`"}`, `{"type":"keyUp","value":"`+key+`"}`)
	}
	return `{"actions":[{"type":"key","id":"k","actions":[` + strings.Join(steps, ",") + `]}]}`
}

func TestTheMeasuredTextIsTunedOnItsPageAndKept(t *testing.T) {
	var handed []int
	keepMeasuredText = func(limit int) { handed = append(handed, limit) }
	t.Cleanup(func() { keepMeasuredText = ui.KeepMeasuredText })
	dir := t.TempDir()
	d := driveWith(t, Options{Dir: dir, Downloads: t.TempDir()})
	d.begin("{}")
	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	if len(handed) == 0 || handed[len(handed)-1] != 16<<20 {
		t.Fatalf("ember is handed %v bytes of measured text at first, not 16 MB", handed)
	}

	row := d.text("/{s}/element/" + d.find("#tune-measured-text-row") + "/text")
	for _, said := range []string{"Measured text", "from now on", "Higher:", "Lower:", "0 keeps none"} {
		if !strings.Contains(row, said) {
			t.Errorf("the row does not say %q: %q", said, row)
		}
	}

	field := d.find("#tune-measured-text")
	d.ok("POST", "/{s}/element/"+field+"/click", "{}")
	d.ok("POST", "/{s}/actions", keys("\uE003", "\uE003", "4", "\uE007"))
	if d.config.MeasuredText != 4 {
		t.Fatalf("the setting is %d MB after 4 was typed", d.config.MeasuredText)
	}
	if handed[len(handed)-1] != 4<<20 {
		t.Fatalf("ember is handed %v bytes of measured text after 4 MB was typed", handed)
	}

	d.ok("POST", "/{s}/element/"+field+"/click", "{}")
	d.ok("POST", "/{s}/actions", keys("\uE003", "0", "\uE007"))
	if d.config.MeasuredText != 0 || handed[len(handed)-1] != 0 {
		t.Fatalf("0 typed keeps %d MB and hands ember %v bytes", d.config.MeasuredText, handed)
	}
	d.ok("POST", "/{s}/element/"+field+"/click", "{}")
	d.ok("POST", "/{s}/actions", keys("\uE003", "4", "\uE007"))
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	kept, err := config.Load(filepath.Join(dir, configFile))
	if err != nil || kept.MeasuredText != 4 {
		t.Fatalf("the file holds %d MB, %v", kept.MeasuredText, err)
	}
}

// TestTheTextOfAPageIsTunedAndHoldsForTheNextOne types how much is read and opens a page of more text.
func TestTheTextOfAPageIsTunedAndHoldsForTheNextOne(t *testing.T) {
	paragraph := "<p>" + strings.Repeat("words ", 200)
	srv, _ := answers(t, map[string]answer{"/text": typed("text/html", strings.Repeat(paragraph, 1200))})
	d := driveWith(t, Options{Dir: t.TempDir(), Downloads: t.TempDir()})
	d.begin("{}")
	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	field := d.find("#tune-page-text")
	d.ok("POST", "/{s}/element/"+field+"/click", "{}")
	d.ok("POST", "/{s}/actions", keys("\uE003", "1", "\uE007"))
	if d.config.PageText != 1 {
		t.Fatalf("the setting is %d after 1 was typed", d.config.PageText)
	}

	d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
	d.open(srv.URL + "/text")
	d.frame()

	says := d.doc.ByID("cut-says")
	if says == nil || !strings.Contains(says.Text(), "first 1 MB of text") {
		t.Errorf("a page of more text than was typed says %v", says)
	}
}

// TestTheLengthOfAPageIsTunedAndHoldsForTheNextOne types a shorter length and opens a page longer than that.
func TestTheLengthOfAPageIsTunedAndHoldsForTheNextOne(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/long": typed("text/html", lines(shortest+1))})
	d := driveWith(t, Options{Dir: t.TempDir(), Downloads: t.TempDir()})
	d.begin("{}")
	d.open(srv.URL + "/long")
	d.frame()
	if d.doc.ByID("cut") != nil {
		t.Fatal("a page is cut before its length was set")
	}

	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	field := d.find("#tune-page-elements")
	d.ok("POST", "/{s}/element/"+field+"/click", "{}")
	erase := []string{"\uE003", "\uE003", "\uE003", "\uE003", "\uE003", "\uE003"}
	d.ok("POST", "/{s}/actions", keys(append(erase, "1", "0", "0", "0", "0", "\uE007")...))
	if d.config.PageElements != shortest {
		t.Fatalf("the setting is %d after 10000 was typed", d.config.PageElements)
	}

	d.ok("POST", "/{s}/light/context", `{"context":"content"}`)
	d.open(srv.URL + "/long")
	d.frame()
	if d.doc.ByID("cut") == nil {
		t.Error("a page longer than the length typed is not said to be cut")
	}
}

func TestTheKeptShadowsAreTunedOnTheirPageAndKept(t *testing.T) {
	t.Cleanup(func() { ui.KeepShadows(ui.DefaultKeptShadows) })
	dir := t.TempDir()
	d := driveWith(t, Options{Dir: dir, Downloads: t.TempDir()})
	d.begin("{}")
	d.open("light://tuning")
	d.ok("POST", "/{s}/light/context", `{"context":"chrome"}`)
	limit, _ := ui.KeptShadows()
	require.Equal(t, ui.DefaultKeptShadows, limit)

	row := d.text("/{s}/element/" + d.find("#tune-kept-shadows-row") + "/text")
	words := []string{"Kept shadows", "points", "40 to 100 MB", "Higher:", "Lower:", "0 keeps the last one alone"}
	for _, said := range words {
		assert.Contains(t, row, said)
	}

	field := d.find("#tune-kept-shadows")
	d.ok("POST", "/{s}/element/"+field+"/click", "{}")
	erase := slices.Repeat([]string{"\uE003"}, len("1048576"))
	d.ok("POST", "/{s}/actions", keys(append(erase, "5", "0", "0", "0", "\uE007")...))
	limit, _ = ui.KeptShadows()
	assert.Equal(t, 5000, d.config.KeptShadows)
	assert.Equal(t, 5000, limit, "ember has it at once")

	require.NoError(t, d.Close())
	kept, err := config.Load(filepath.Join(dir, configFile))
	require.NoError(t, err)
	assert.Equal(t, 5000, kept.KeptShadows)
}
