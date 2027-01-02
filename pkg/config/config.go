// Package config is light's settings, in plain Go: their defaults, the
// bounds each is kept in, and the file they are kept in between runs.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/lantervale/light/pkg/identity"
	"github.com/lantervale/light/pkg/search"
	"github.com/lantervale/light/pkg/tabs"
)

// version is the version of the file's form.
const version = 1

// The bounds of the settings that are numbers.
const (
	MinHistory   = 100
	MaxHistory   = 100000
	MinZoom      = 80
	MaxZoom      = 200
	MinTimeout   = 1
	MaxTimeout   = 300
	MinRedirects = 0
	MaxRedirects = 20
	MinRequests  = 100
	MaxRequests  = 10000
	// A height of the developer tools out of these is their own.
	MinToolsHeight = 120
	MaxToolsHeight = 4000
	// A width of a column or a pane of the developer tools out of these
	// is its own.
	MinToolsWidth = 40
	MaxToolsWidth = 2000
	// Hours a page keeps the category the model gave it; none at 0.
	MinCategoryHours = 0
	MaxCategoryHours = 720
	MinScrollSpeed   = 25
	MaxScrollSpeed   = 400
	// Megabytes of stylesheet text kept parsed; none at 0.
	MinSheetCache = 0
	MaxSheetCache = 256
	// Megabytes of text kept measured by each page; none at 0.
	MinMeasuredText = 0
	MaxMeasuredText = 256
	MinFontCache    = 0
	MaxFontCache    = 256
	MinPageElements = 10_000
	MaxPageElements = 1_000_000
	// Megabytes of a page's text; a longer answer is not taken at all.
	MinPageText  = 1
	MaxPageText  = 64
	MinLeftPages = 0
	MaxLeftPages = 4096
	// Points of the shapes of blurred shadows, up to a hundred bytes each.
	MinKeptShadows = 0
	MaxKeptShadows = 8 << 20
)

// The appearances light's own pages are drawn in.
const (
	// AppearanceSystem follows the system's, light where it says none.
	AppearanceSystem = ""
	AppearanceLight  = "light"
	AppearanceDark   = "dark"
)

// formerDarkMode is the key an earlier light kept its dark mode under,
// on or off: on, it is read as AppearanceDark in a file that names no
// appearance, and it is not written again.
const formerDarkMode = "dark_mode"

// Config is every setting. The file names each by its json name.
type Config struct {
	// StartPage is the address a new tab and the home button show.
	StartPage string `json:"start_page"`
	// SearchEngine is the engine what is typed in the address bar and
	// is not an address is sent to, by its id (search.Engines).
	SearchEngine string `json:"search_engine"`
	// Appearance is how light's own pages are drawn: AppearanceLight,
	// AppearanceDark, or AppearanceSystem for as the system is.
	Appearance string `json:"appearance"`
	// ScrollReversed is whether the wheel scrolls a page the other way
	// than it comes from the system, and ScrollSpeed how far, in percent
	// of what the system says.
	ScrollReversed bool `json:"scroll_reversed"`
	ScrollSpeed    int  `json:"scroll_speed"`
	// Downloads is the folder files are saved to, "" for the user's
	// Downloads folder.
	Downloads string `json:"downloads"`
	// KeepHistory is whether visits are noted; HistoryLimit how many are
	// kept.
	KeepHistory  bool `json:"keep_history"`
	HistoryLimit int  `json:"history_limit"`
	// Zoom is the size a page of the web is shown at, in percent.
	Zoom int `json:"zoom"`
	// Pictures is whether a page's pictures are fetched.
	Pictures bool `json:"pictures"`
	// Timeout is how long a page and its sheets may take, in seconds;
	// Redirects how many redirects one navigation follows.
	Timeout   int `json:"timeout"`
	Redirects int `json:"redirects"`
	// UserAgent is the User-Agent requests are sent with, "" for
	// light's own (identity.UserAgent).
	UserAgent string `json:"user_agent"`
	// Languages is the languages a site is asked for, most wanted
	// first, as "fr-FR, en"; "" for the system's.
	Languages string `json:"accept_language"`
	// MetaRefresh is whether a page that refreshes elsewhere at once is
	// followed there.
	MetaRefresh bool `json:"meta_refresh"`
	// JavaScript is whether a page's scripts run, in a build that has an
	// engine for them.
	JavaScript bool `json:"javascript"`
	// Frames is whether the documents a page shows in its iframes are
	// loaded.
	Frames bool `json:"frames"`
	// Cookies is whether sites' cookies are kept and sent, and
	// ThirdPartyCookies whether those of another site than the page's
	// are too.
	Cookies           bool `json:"cookies"`
	ThirdPartyCookies bool `json:"third_party_cookies"`
	// LocalNetwork is whether pages of the Internet reach this machine
	// and the network around it, which they do not unless it is set.
	LocalNetwork bool `json:"local_network"`
	// PreserveLog is whether a new tab's developer tools keep the
	// requests over a navigation; Requests how many its log keeps.
	PreserveLog bool `json:"preserve_log"`
	Requests    int  `json:"requests"`
	// ToolsHeight is the height the developer tools were dragged to, 0
	// for their own.
	ToolsHeight int `json:"tools_height"`
	// ToolsWidths are the widths the developer tools' columns and panes
	// were dragged to, as "network.domain=140,storage.side=260", by key
	// (<table>.<column>, <tab>.<pane>); one not there has its own. Width
	// reads one, WithWidth sets one.
	ToolsWidths string `json:"tools_widths"`
	// SheetCache is how many megabytes of memory the sheets kept parsed
	// for every page may take (css.KeepParsedSheets), 0 for none: memory
	// against parsing a sheet seen before again. A file's sheet_cache_mb
	// counted their text instead, a few times less, and is left unread.
	SheetCache int `json:"parsed_sheets_mb"`
	// MeasuredText is how many megabytes of text, measured in its fonts,
	// each page loaded from now on keeps across its layouts
	// (ui.KeepMeasuredText), 0 for none: memory a page against shaping
	// a word seen before again.
	MeasuredText int `json:"measured_text_mb"`
	// FontCache is how many megabytes of fonts are kept for the next
	// pages of the sites that brought them, 0 for none: memory against
	// asking for a font again.
	FontCache int `json:"font_cache_mb"`
	// PageElements is how many elements a page loaded from now on is read up
	// to: memory, and time at each change of its layout, against its end.
	PageElements int `json:"page_elements"`
	// PageText is how many megabytes of text a page loaded from now on is read
	// up to: memory, and time in which nothing moves, against its end.
	PageText int `json:"page_text_mb"`
	// LeftPages is how many megabytes the pages that a window's tabs left may
	// hold together, 0 for none: memory against fetching a page gone back to.
	LeftPages int `json:"left_pages_mb"`
	// KeptShadows is how many points the shapes of the blurred shadows kept for
	// every page may have, 0 for the last one alone: memory against working a
	// shadow out again.
	KeptShadows int `json:"kept_shadows_points"`
	// Preset is how much quality and care light trades for speed, one of
	// Presets: it sets the values below when it is chosen (WithPreset),
	// each of which a person may then move, and rules those that are no
	// setting (ScriptSlice, SlowNotice).
	Preset string `json:"preset"`
	// InstantScrolls is whether the wheel and the keys scroll at once,
	// in place of gliding.
	InstantScrolls bool `json:"instant_scrolls"`
	// RenderScale is the size light's windows are drawn at before they
	// are stretched, in percent of the display's pixels: one of
	// RenderScales.
	RenderScale int `json:"render_scale"`
	// AnimatedPictures is how the animated pictures of the pages play:
	// one of PicturePlays.
	AnimatedPictures string `json:"animated_pictures"`
	// ScriptMemory is how many megabytes the scripts of a page loaded
	// from now on may use before they are stopped: one of
	// ScriptMemories.
	ScriptMemory int `json:"script_memory_mb"`
	// Model is whether the language model that runs on this device is
	// on: nothing of it is downloaded or started until it is. ModelID is
	// the one chosen among those light knows (model.Known), "" for the
	// one proposed to this device, and ModelFile the path of a GGUF file
	// of the user's in its place: never both. ModelThreads is how many
	// threads compute, 0 for light's own choice, and ModelCPU whether
	// the graphics card is left out of it.
	Model        bool   `json:"model"`
	ModelID      string `json:"model_id"`
	ModelFile    string `json:"model_file"`
	ModelThreads int    `json:"model_threads"`
	ModelCPU     bool   `json:"model_cpu"`
	// HideSummaries is whether the start page keeps to itself what the
	// model wrote of the pages visited.
	HideSummaries bool `json:"hide_summaries"`
	// PreviewSeen is the release whose warning, that light is an early
	// preview, its user agreed to; "" for none.
	PreviewSeen string `json:"preview_seen"`
	// TranslateInto is the language a selection, a page and a text typed
	// on light://translate are translated into, by its tag, "" for the
	// reader's.
	TranslateInto string `json:"translate_into"`
	// TranslateAlways and TranslateNever are the languages whose pages
	// are translated as they show and those whose pages are never
	// offered a translation, as "fr, de" (PageRule).
	TranslateAlways string `json:"translate_always"`
	TranslateNever  string `json:"translate_never"`
	// RecallExcluded are the sites whose pages are never remembered for
	// the history asked by meaning, by their hosts, as "bank.example,
	// mail.example".
	RecallExcluded string `json:"recall_excluded"`
	// NotifyAllowedSites and NotifyBlockedSites are the sites whose pages
	// may show notifications and those that may not, by their origins,
	// as "https://mail.example, https://news.example" (NotifyRule).
	NotifyAllowedSites string `json:"notify_allowed"`
	NotifyBlockedSites string `json:"notify_blocked"`
	// CategoryHours is how many hours a page keeps the category the
	// model gave it before the model is asked again, 0 for not at all.
	CategoryHours int `json:"category_hours"`
}

// formerUserAgent is the User-Agent light once had by default and wrote
// in its file: it is read as the default.
const formerUserAgent = "light/1.0 (ember)"

// Default is the settings light starts with.
func Default() Config {
	return Config{
		StartPage: tabs.Home, SearchEngine: search.Default, KeepHistory: true, HistoryLimit: 2000, Zoom: 100,
		Pictures: true, Timeout: 30, Redirects: 10, MetaRefresh: true, Requests: 1000,
		JavaScript: true, Frames: true, Cookies: true, CategoryHours: 24, ScrollSpeed: 100, SheetCache: 64,
		MeasuredText: 16,
		FontCache:    32,
		PageElements: 200_000,
		PageText:     4,
		LeftPages:    256,
		KeptShadows:  1 << 20,
		Preset:       PresetBalanced,
		RenderScale:  FullScale,
		ScriptMemory: NormalScriptMemory,

		AnimatedPictures: PlayNormally,
	}
}

// Valid is c with every value out of its bounds replaced by its default.
func (c Config) Valid() Config {
	d := Default()
	c.StartPage = text(c.StartPage, d.StartPage)
	if !search.Known(c.SearchEngine) {
		c.SearchEngine = d.SearchEngine
	}
	if c.Appearance != AppearanceLight && c.Appearance != AppearanceDark {
		c.Appearance = AppearanceSystem
	}
	c.ScrollSpeed = within(c.ScrollSpeed, MinScrollSpeed, MaxScrollSpeed, d.ScrollSpeed)
	c.Downloads = strings.TrimSpace(c.Downloads)
	if c.UserAgent = text(c.UserAgent, d.UserAgent); c.UserAgent == formerUserAgent {
		c.UserAgent = d.UserAgent
	}
	c.Languages = strings.Join(identity.Tags(text(c.Languages, d.Languages)), ", ")
	c.HistoryLimit = within(c.HistoryLimit, MinHistory, MaxHistory, d.HistoryLimit)
	c.Zoom = within(c.Zoom, MinZoom, MaxZoom, d.Zoom)
	c.Timeout = within(c.Timeout, MinTimeout, MaxTimeout, d.Timeout)
	c.Redirects = within(c.Redirects, MinRedirects, MaxRedirects, d.Redirects)
	c.Requests = within(c.Requests, MinRequests, MaxRequests, d.Requests)
	c.ToolsHeight = within(c.ToolsHeight, MinToolsHeight, MaxToolsHeight, d.ToolsHeight)
	c.ToolsWidths = joinWidths(splitWidths(c.ToolsWidths))
	c.SheetCache = within(c.SheetCache, MinSheetCache, MaxSheetCache, d.SheetCache)
	c.MeasuredText = within(c.MeasuredText, MinMeasuredText, MaxMeasuredText, d.MeasuredText)
	c.FontCache = within(c.FontCache, MinFontCache, MaxFontCache, d.FontCache)
	c.PageElements = within(c.PageElements, MinPageElements, MaxPageElements, d.PageElements)
	c.PageText = within(c.PageText, MinPageText, MaxPageText, d.PageText)
	c.LeftPages = within(c.LeftPages, MinLeftPages, MaxLeftPages, d.LeftPages)
	c.KeptShadows = within(c.KeptShadows, MinKeptShadows, MaxKeptShadows, d.KeptShadows)
	c.CategoryHours = within(c.CategoryHours, MinCategoryHours, MaxCategoryHours, d.CategoryHours)
	return c.validPreset().validModel().validRecall().validTranslate()
}

// text is value trimmed, or fallback when nothing is left or it holds a
// control character.
func text(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" || strings.ContainsFunc(value, func(r rune) bool { return r < ' ' || r == 0x7f }) {
		return fallback
	}
	return value
}

// Dark reports whether light's own pages are drawn dark on a system
// that is dark or not: as set, else as the system.
func (c Config) Dark(system bool) bool {
	return c.Appearance == AppearanceDark || c.Appearance == AppearanceSystem && system
}

// ScrollFactor is how many times what the wheel says a page scrolls
// by, negative the other way.
func (c Config) ScrollFactor() float32 {
	factor := float32(c.ScrollSpeed) / 100
	if c.ScrollReversed {
		return -factor
	}
	return factor
}

// Width is the width the developer tools' column or pane of key was
// dragged to, 0 for its own.
func (c Config) Width(key string) int {
	return splitWidths(c.ToolsWidths)[key]
}

// WithWidth is c with the width of key's column or pane set, 0 or one
// out of bounds forgetting it.
func (c Config) WithWidth(key string, width int) Config {
	widths := splitWidths(c.ToolsWidths)
	delete(widths, key)
	if key != "" {
		widths[key] = width
	}
	c.ToolsWidths = joinWidths(widths)
	return c
}

// splitWidths are the widths of ToolsWidths by key, those of no key, no
// number or out of bounds left out.
func splitWidths(kept string) map[string]int {
	widths := map[string]int{}
	for pair := range strings.SplitSeq(kept, ",") {
		key, value, _ := strings.Cut(pair, "=")
		key = strings.TrimSpace(key)
		width, err := strconv.Atoi(strings.TrimSpace(value))
		if key == "" || err != nil || width < MinToolsWidth || width > MaxToolsWidth {
			continue
		}
		widths[key] = width
	}
	return widths
}

// joinWidths is widths as ToolsWidths holds them, by key in order, those
// out of bounds left out.
func joinWidths(widths map[string]int) string {
	var pairs []string
	for _, key := range slices.Sorted(maps.Keys(widths)) {
		width := widths[key]
		if width < MinToolsWidth || width > MaxToolsWidth {
			continue
		}
		pairs = append(pairs, key+"="+strconv.Itoa(width))
	}
	return strings.Join(pairs, ",")
}

func within(value, low, high, fallback int) int {
	if value < low || value > high {
		return fallback
	}
	return value
}

// Encode is c as the file holds it.
func (c Config) Encode() ([]byte, error) {
	fields := map[string]any{"version": version}
	value := reflect.ValueOf(c)
	for i := range value.NumField() {
		fields[value.Type().Field(i).Tag.Get("json")] = value.Field(i).Interface()
	}
	data, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encoding the settings: %w", err)
	}
	return data, nil
}

// Decode reads what Encode wrote, each setting alone: a key it does not
// know is ignored, and a value that is not of its kind or out of its
// bounds is the default. The dark mode an earlier light kept is read as
// its appearance. Data that is no such file is the defaults and an
// error.
func Decode(data []byte) (Config, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || fields == nil {
		return Default(), errors.New("the settings' file is not one light wrote")
	}
	c := Default()
	value := reflect.ValueOf(&c).Elem()
	for i := range value.NumField() {
		raw, ok := fields[value.Type().Field(i).Tag.Get("json")]
		if !ok || string(raw) == "null" {
			continue
		}
		read := reflect.New(value.Field(i).Type())
		if json.Unmarshal(raw, read.Interface()) == nil {
			value.Field(i).Set(read.Elem())
		}
	}
	if _, named := fields["appearance"]; !named && string(fields[formerDarkMode]) == "true" {
		c.Appearance = AppearanceDark
	}
	return c.Valid(), nil
}

// Load reads the settings saved at path. A file that is not there is the
// defaults; one that cannot be read is the defaults too, and the reason.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Default(), nil
	case err != nil:
		return Default(), fmt.Errorf("reading the settings: %w", err)
	}
	return Decode(data)
}

// Save writes c at path, making its folder, the file whole or not at
// all.
func Save(path string, c Config) error {
	data, err := c.Encode()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("saving the settings: %w", err)
	}
	draft := path + ".tmp"
	if err = os.WriteFile(draft, data, 0o600); err != nil {
		return fmt.Errorf("saving the settings: %w", err)
	}
	if err = os.Rename(draft, path); err != nil {
		return fmt.Errorf("saving the settings: %w", err)
	}
	return nil
}
