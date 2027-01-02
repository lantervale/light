package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lantervale/light/pkg/config"
	"github.com/lantervale/light/pkg/search"
	"github.com/lantervale/light/pkg/tabs"
)

func TestTheDefaultsAreWhatLightDidBeforeItHadSettings(t *testing.T) {
	c := config.Default()
	want := config.Config{
		StartPage: tabs.Home, SearchEngine: search.DuckDuckGo, KeepHistory: true, HistoryLimit: 2000, Zoom: 100,
		Pictures: true, Timeout: 30, Redirects: 10, MetaRefresh: true, Requests: 1000,
		JavaScript: true, Frames: true, Cookies: true, CategoryHours: 24, ScrollSpeed: 100, SheetCache: 64,
		MeasuredText: 16,
		FontCache:    32,
		PageElements: 200_000,
		PageText:     4,
		LeftPages:    256,
		KeptShadows:  1_048_576,
		Preset:       config.PresetBalanced,
		RenderScale:  100,
		ScriptMemory: 512,

		AnimatedPictures: config.PlayNormally,
	}
	if c != want {
		t.Fatalf("the defaults are %+v, want %+v", c, want)
	}
	if c.Valid() != c {
		t.Fatalf("the defaults are not valid: %+v", c.Valid())
	}
}

func TestAValueOutOfItsBoundsFallsBackToItsDefault(t *testing.T) {
	c := config.Default()
	c.StartPage, c.UserAgent = "  ", "light\nX-Injected: 1"
	c.HistoryLimit, c.Zoom, c.Timeout, c.Redirects, c.Requests = 3, 500, 0, -1, 1<<30
	c.ToolsHeight = 40
	if got := c.Valid(); got != config.Default() {
		t.Fatalf("the bad values became %+v", got)
	}
	c = config.Default()
	c.StartPage, c.Downloads, c.UserAgent = " https://example.com ", " /tmp/files ", " Mozilla/5.0 "
	c.HistoryLimit, c.Zoom, c.Timeout, c.Redirects, c.Requests = 100, 200, 300, 0, 100
	c.ToolsHeight = 120
	want := c
	want.StartPage, want.Downloads, want.UserAgent = "https://example.com", "/tmp/files", "Mozilla/5.0"
	if got := c.Valid(); got != want {
		t.Fatalf("values at their bounds became %+v, want %+v", got, want)
	}
}

func TestTheUserAgentLightOnceWroteIsTheDefaultAndOneThatWasSetIsKept(t *testing.T) {
	former, err := config.Decode([]byte(`{"version": 1, "user_agent": "light/1.0 (ember)", "zoom": 150}`))
	if err != nil || former.UserAgent != "" || former.Zoom != 150 {
		t.Fatalf("the file of an earlier light is read as %+v (%v)", former, err)
	}
	set, err := config.Decode([]byte(
		`{"version": 1, "user_agent": "Probe/2.0", "accept_language": "fr_ch, fr;q=0.9,, en"}`))
	if err != nil || set.UserAgent != "Probe/2.0" || set.Languages != "fr-CH, fr, en" {
		t.Fatalf("what was set is read as %+v (%v)", set, err)
	}
	if got := (config.Config{Languages: "no language, here!"}).Valid().Languages; got != "no, language" {
		t.Fatalf("words are read as the tags %q", got)
	}
	if got := (config.Config{Languages: "fr\nX-Injected: 1"}).Valid().Languages; got != "" {
		t.Fatalf("a list with a line break is kept as %q", got)
	}
}

func TestWhatIsWrittenIsReadBack(t *testing.T) {
	c := config.Default()
	c.StartPage, c.Downloads, c.KeepHistory, c.Zoom, c.MetaRefresh, c.PreserveLog = "https://example.com", "/d", false,
		150, false, true
	c.JavaScript = false
	data, err := c.Encode()
	if err != nil || !strings.Contains(string(data), `"version": 1`) {
		t.Fatalf("%s, %v", data, err)
	}
	got, err := config.Decode(data)
	if err != nil || got != c {
		t.Fatalf("read back %+v, %v, want %+v", got, err, c)
	}
}

func TestReadingIsTolerant(t *testing.T) {
	got, err := config.Decode([]byte(`{"version": 7, "zoom": 125, "theme": "dark", "timeout": "soon",
		"keep_history": false, "redirects": 99, "pictures": null, "javascript": "yes"}`))
	want := config.Default()
	want.Zoom, want.KeepHistory = 125, false
	if err != nil || got != want {
		t.Fatalf("read %+v, %v, want %+v: an unknown key ignored, a bad value its default", got, err, want)
	}
	for _, corrupt := range []string{"", "{", `[1, 2]`, `"zoom"`} {
		got, err = config.Decode([]byte(corrupt))
		if err == nil || got != config.Default() {
			t.Errorf("%q read as %+v, %v, want the defaults and why", corrupt, got, err)
		}
	}
}

func TestTheFileIsTheDefaultsUntilWrittenAndACorruptOneSaysSo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "light", "config.json")
	got, err := config.Load(path)
	if err != nil || got != config.Default() {
		t.Fatalf("no file read as %+v, %v", got, err)
	}
	got.Zoom = 150
	if err = config.Save(path, got); err != nil {
		t.Fatal(err)
	}
	again, err := config.Load(path)
	if err != nil || again.Zoom != 150 {
		t.Fatalf("read back %+v, %v", again, err)
	}
	if err = os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err = config.Load(path); err == nil || got != config.Default() {
		t.Fatalf("a corrupt file read as %+v, %v", got, err)
	}
	if data, _ := os.ReadFile(path); string(data) != "{not json" {
		t.Fatalf("reading rewrote the corrupt file: %q", data)
	}
}

func TestCookiesAreKeptUntilSetNotToAndThirdPartiesOnesNot(t *testing.T) {
	if d := config.Default(); !d.Cookies || d.ThirdPartyCookies {
		t.Fatalf("light starts with cookies %v, a third party's %v", d.Cookies, d.ThirdPartyCookies)
	}
	got, err := config.Decode([]byte(`{"version": 1, "cookies": false, "third_party_cookies": true}`))
	if err != nil || got.Cookies || !got.ThirdPartyCookies {
		t.Fatalf("read %+v, %v, want cookies off and a third party's on", got, err)
	}
	for _, bad := range []string{`"yes"`, `1`, `null`} {
		got, err = config.Decode([]byte(`{"cookies": ` + bad + `, "third_party_cookies": ` + bad + `}`))
		if err != nil || got != config.Default() {
			t.Errorf("cookies of %s read as %+v, %v, want the default", bad, got, err)
		}
	}
	path := filepath.Join(t.TempDir(), "config.json")
	set := config.Default()
	set.Cookies, set.ThirdPartyCookies = false, true
	if err = config.Save(path, set); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `"cookies": false`) ||
		!strings.Contains(string(data), `"third_party_cookies": true`) {
		t.Fatalf("the file holds %s", data)
	}
	if got, err = config.Load(path); err != nil || got != set {
		t.Fatalf("read back %+v, %v, want %+v", got, err, set)
	}
}

func TestPagesAreKeptFromTheLocalNetworkUntilSetNotToBe(t *testing.T) {
	if config.Default().LocalNetwork {
		t.Fatal("light starts with pages let into the local network")
	}
	got, err := config.Decode([]byte(`{"version": 1, "local_network": true}`))
	if err != nil || !got.LocalNetwork {
		t.Fatalf("read %+v, %v, want pages let into the local network", got, err)
	}
	if got, err = config.Decode([]byte(`{"version": 1}`)); err != nil || got.LocalNetwork {
		t.Fatalf("read %+v, %v from a file that says nothing of it", got, err)
	}
}

func TestTheSearchEngineIsDuckDuckGoUntilSetAndOneLightDoesNotKnowIsTheDefault(t *testing.T) {
	if got := config.Default().SearchEngine; got != search.DuckDuckGo {
		t.Fatalf("light starts searching with %q", got)
	}
	got, err := config.Decode([]byte(`{"version": 1, "search_engine": "light"}`))
	if err != nil || got.SearchEngine != search.Own {
		t.Fatalf("read %+v, %v, want light's own pages", got, err)
	}
	for _, bad := range []string{`"altavista"`, `""`, `" light "`, `7`, `null`, `["light"]`} {
		got, err = config.Decode([]byte(`{"search_engine": ` + bad + `}`))
		if err != nil || got != config.Default() {
			t.Errorf("a search engine of %s read as %+v, %v, want the default", bad, got, err)
		}
	}
	path := filepath.Join(t.TempDir(), "config.json")
	own := config.Default()
	own.SearchEngine = search.Own
	if err = config.Save(path, own); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), `"search_engine": "light"`) {
		t.Fatalf("the file holds %s", data)
	}
	if got, err = config.Load(path); err != nil || got != own {
		t.Fatalf("read back %+v, %v, want %+v", got, err, own)
	}
}

func TestAPagesCategoryIsKeptADayUntilSetOtherwiseAndNotAtAllAtZero(t *testing.T) {
	if got := config.Default().CategoryHours; got != 24 {
		t.Fatalf("a page's category is kept %d hours", got)
	}
	for raw, want := range map[string]int{`0`: 0, `1`: 1, `720`: 720, `721`: 24, `-1`: 24, `"a day"`: 24, `null`: 24} {
		got, err := config.Decode([]byte(`{"version": 1, "category_hours": ` + raw + `}`))
		if err != nil || got.CategoryHours != want {
			t.Errorf("category_hours %s is read as %d, %v, want %d", raw, got.CategoryHours, err, want)
		}
	}
	c := config.Default()
	c.CategoryHours = config.MaxCategoryHours
	data, _ := c.Encode()
	if got, err := config.Decode(data); err != nil || got.CategoryHours != 720 ||
		!strings.Contains(string(data), `"category_hours": 720`) {
		t.Fatalf("written and read back, it is %d, %v", got.CategoryHours, err)
	}
}

func TestTheStylesheetCacheIsSixtyFourMegabytesUnlessSetWithinItsBounds(t *testing.T) {
	older, err := config.Decode([]byte(`{"zoom": 120, "sheet_cache_mb": 16}`))
	if err != nil || older.SheetCache != 64 {
		t.Fatalf("a file written before the setting reads %d, %v", older.SheetCache, err)
	}
	for set, want := range map[int]int{0: 0, 16: 16, config.MaxSheetCache: config.MaxSheetCache, -1: 64,
		config.MaxSheetCache + 1: 64} {
		c := config.Default()
		c.SheetCache = set
		if got := c.Valid().SheetCache; got != want {
			t.Errorf("%d MB is kept as %d", set, got)
		}
	}
}

func TestTheMeasuredTextIsSixteenMegabytesAPageUnlessSetWithinItsBounds(t *testing.T) {
	older, err := config.Decode([]byte(`{"zoom": 120}`))
	if err != nil || older.MeasuredText != 16 {
		t.Fatalf("a file written before the setting reads %d, %v", older.MeasuredText, err)
	}
	for set, want := range map[int]int{0: 0, 64: 64, config.MaxMeasuredText: config.MaxMeasuredText, -1: 16,
		config.MaxMeasuredText + 1: 16} {
		c := config.Default()
		c.MeasuredText = set
		if got := c.Valid().MeasuredText; got != want {
			t.Errorf("%d MB is kept as %d", set, got)
		}
	}
}

func TestAPageIsReadUpToTwoHundredThousandElementsUnlessSetWithinItsBounds(t *testing.T) {
	older, err := config.Decode([]byte(`{"zoom": 120}`))
	if err != nil || older.PageElements != 200_000 {
		t.Fatalf("a file written before the setting reads %d, %v", older.PageElements, err)
	}
	for set, want := range map[int]int{
		config.MinPageElements:     config.MinPageElements,
		32_000:                     32_000,
		config.MaxPageElements:     config.MaxPageElements,
		config.MinPageElements - 1: 200_000,
		config.MaxPageElements + 1: 200_000,
	} {
		c := config.Default()
		c.PageElements = set
		if got := c.Valid().PageElements; got != want {
			t.Errorf("%d elements are kept as %d", set, got)
		}
	}
}

func TestAPagesTextIsReadUpToFourMegabytesUnlessSetWithinItsBounds(t *testing.T) {
	older, err := config.Decode([]byte(`{"zoom": 120}`))
	if err != nil || older.PageText != 4 {
		t.Fatalf("a file written before the setting reads %d, %v", older.PageText, err)
	}
	for set, want := range map[int]int{
		config.MinPageText:     config.MinPageText,
		32:                     32,
		config.MaxPageText:     config.MaxPageText,
		config.MinPageText - 1: 4,
		config.MaxPageText + 1: 4,
	} {
		c := config.Default()
		c.PageText = set
		if got := c.Valid().PageText; got != want {
			t.Errorf("%d megabytes are kept as %d", set, got)
		}
	}
}

func TestThePagesLeftHoldTwoHundredAndFiftySixMegabytesUnlessSetWithinTheirBounds(t *testing.T) {
	older, err := config.Decode([]byte(`{"zoom": 120}`))
	if err != nil || older.LeftPages != 256 {
		t.Fatalf("a file written before the setting reads %d, %v", older.LeftPages, err)
	}
	for set, want := range map[int]int{
		config.MinLeftPages:     config.MinLeftPages,
		1024:                    1024,
		config.MaxLeftPages:     config.MaxLeftPages,
		config.MinLeftPages - 1: 256,
		config.MaxLeftPages + 1: 256,
	} {
		c := config.Default()
		c.LeftPages = set
		if got := c.Valid().LeftPages; got != want {
			t.Errorf("%d megabytes are kept as %d", set, got)
		}
	}
}

func TestTheToolsWidthsAreKeptWithinTheirBounds(t *testing.T) {
	read, err := config.Decode([]byte(`{"tools_widths": "network.domain=140, network.file=12, storage.side=99999,` +
		` =200, inspector.styles=x"}`))
	if err != nil {
		t.Fatal(err)
	}
	if read.ToolsWidths != "network.domain=140" || read.Width("network.domain") != 140 || read.Width("x") != 0 {
		t.Fatalf("the widths read are %q", read.ToolsWidths)
	}
	older, err := config.Decode([]byte(`{"zoom": 120}`))
	if err != nil || older.ToolsWidths != "" {
		t.Fatalf("a file written before keeps %q, %v", older.ToolsWidths, err)
	}

	c := config.Default()
	c = c.WithWidth("storage.side", 260)
	c = c.WithWidth("network.domain", 140)
	c = c.WithWidth("storage.side", 300)
	if c.ToolsWidths != "network.domain=140,storage.side=300" {
		t.Fatalf("two widths set, one twice, are kept as %q", c.ToolsWidths)
	}
	c = c.WithWidth("network.domain", 0)
	if c.ToolsWidths != "storage.side=300" || c.Valid() != c {
		t.Fatalf("a width forgotten leaves %q", c.ToolsWidths)
	}
}

func TestTheFontsKeptAreThirtyTwoMegabytesUnlessSetWithinItsBounds(t *testing.T) {
	older, err := config.Decode([]byte(`{"zoom": 120}`))
	if err != nil || older.FontCache != 32 {
		t.Fatalf("a file written before the setting reads %d, %v", older.FontCache, err)
	}

	for set, want := range map[int]int{
		0:                       0,
		64:                      64,
		config.MaxFontCache:     config.MaxFontCache,
		-1:                      32,
		config.MaxFontCache + 1: 32,
	} {
		c := config.Default()
		c.FontCache = set
		if got := c.Valid().FontCache; got != want {
			t.Errorf("%d MB is kept as %d", set, got)
		}
	}
}

func TestAMillionPointsOfShadowsAreKeptUnlessSetWithinTheirBounds(t *testing.T) {
	older, err := config.Decode([]byte(`{"zoom": 120}`))
	if err != nil || older.KeptShadows != 1_048_576 {
		t.Fatalf("a file written before the setting reads %d, %v", older.KeptShadows, err)
	}
	for set, want := range map[int]int{
		0:                         0,
		5000:                      5000,
		config.MaxKeptShadows:     config.MaxKeptShadows,
		-1:                        1_048_576,
		config.MaxKeptShadows + 1: 1_048_576,
	} {
		c := config.Default()
		c.KeptShadows = set
		if got := c.Valid().KeptShadows; got != want {
			t.Errorf("%d points are kept as %d", set, got)
		}
	}
}
