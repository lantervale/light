package devtools

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lantervale/ember/caches"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"
)

// CachesTab is the ID of the tab that lists what light keeps to draw again faster.
const CachesTab = "caches"

// cachesLook is how often the tab reads the caches while it shows.
const cachesLook = 500 * time.Millisecond

// Cache is one of light's caches as the screen tells of it: one that all pages share, or those
// that each page has of its own under one name.
type Cache struct {
	// Name is ember's name for it, or light's.
	Name   string
	Shared bool
	// Parts are what each page keeps of it, or the one that is shared.
	Parts []CachePart
}

// CachePart is a cache of one Document, or a shared one.
type CachePart struct {
	// Page is the name of the page it is in, and Of tells that page from another of the same
	// name: the frames of a page have both of it.
	Page string
	Of   int
	caches.Stats
}

// Caches are the caches of light, and how many pages are open.
type Caches struct {
	List  []Cache
	Pages int
}

// known is what the tab says of a cache: its ID in the elements, what it is called, what it keeps
// and its colour.
type known struct {
	id, name, keeps, colour string
	// fills is set for a cache that is to be full: what it lets go of is its use, and no fault.
	fills bool
	// stays is set for a cache that nothing lets go of yet: its Empty does nothing, so none is offered.
	stays bool
}

// cacheKey is a cache by its name, and whether it is shared.
type cacheKey struct {
	name   string
	shared bool
}

// onTheGPU is what the caches of the renderer keep.
const onTheGPU = "the graphics card's copies"

//nolint:gochecknoglobals // a table
var knownCaches = map[cacheKey]known{
	{"glyph atlases", false}: {
		id:     "letters",
		name:   "Letters",
		keeps:  "each letter, drawn once",
		colour: "#c9bdf0",
	},
	{"parsed sheets", true}: {
		id:     "sheets",
		name:   "Stylesheets",
		keeps:  "sheets already read",
		colour: "#b9d0f2",
	},
	{"measured text", false}: {
		id:     "measured",
		name:   "Measured text",
		keeps:  "the width of each word",
		colour: "#bfe3c6",
	},
	{"shaped runs", false}: {
		id:     "shaped",
		name:   "Shaped text",
		keeps:  "lines with letters in place",
		colour: "#f5dc8a",
	},
	{"gradient ramps", true}: {
		id:     "ramps",
		name:   "Gradient colours",
		keeps:  "colours between two stops",
		colour: "#f2c98a",
	},
	{"fonts", true}: {
		id:     "fonts",
		name:   "Fonts",
		keeps:  "fonts that sites brought",
		colour: "#f0b8c4",
	},
	{"gradient pictures", true}: {
		id:     "pictures",
		name:   "Gradient pictures",
		keeps:  "gradients already drawn",
		colour: "#a9dfe0",
	},
	{"masks", true}: {
		id:     "masks",
		name:   "Round borders and clips",
		keeps:  "shapes that cut what is drawn",
		colour: "#a8d8c0",
	},
	{"shadows", true}: {
		id:     "shadows",
		name:   "Shadows",
		keeps:  "blurred shadows already drawn",
		colour: "#b9bfcc",
	},
	{"pages left", true}: {
		id:     "left",
		name:   "Pages you left",
		keeps:  "pages that Back shows at once",
		colour: "#b5cdb0",
		fills:  true,
	},
	{"network log", true}: {
		id:     "log",
		name:   "Network log",
		keeps:  "the answers the Network tab shows",
		colour: "#c4c9e8",
		stays:  true,
	},
	{"glyph atlas", true}: {
		id:     "own",
		name:   "Letters of light",
		keeps:  "the window itself",
		colour: "#d8d4c8",
	},
	{"kept layout", false}: {
		id:     "layout",
		name:   "Kept layout",
		keeps:  "where the parts of a page stand",
		colour: "#c7dbe8",
		stays:  true,
	},
	{"pictures", false}: {
		id:     "images",
		name:   "Pictures",
		keeps:  "the pictures of a page",
		colour: "#e6c3a5",
		stays:  true,
	},
	{"fonts read", false}: {
		id:     "read",
		name:   "Fonts in use",
		keeps:  "what was read of each font",
		colour: "#dcb9dc",
		stays:  true,
	},
	{"characters of the machine's fonts", true}: {
		id:     "machine",
		name:   "Installed fonts",
		keeps:  "which letters each font has",
		colour: "#cfd8a8",
		stays:  true,
	},
	{"glyph atlases on the GPU", true}: {
		id:     "gpu-letters",
		name:   "Letters on the GPU",
		keeps:  onTheGPU,
		colour: "#b3b0e0",
		stays:  true,
	},
	{"pictures on the GPU", true}: {
		id:     "gpu-images",
		name:   "Pictures on the GPU",
		keeps:  onTheGPU,
		colour: "#e0b39a",
		stays:  true,
	},
	{"masks on the GPU", true}: {
		id:     "gpu-masks",
		name:   "Clips on the GPU",
		keeps:  onTheGPU,
		colour: "#9cc9b8",
		stays:  true,
	},
}

// knownAs is what the tab says of c, by its own name for one the table does not hold.
func knownAs(c Cache) known {
	if k, ok := knownCaches[cacheKey{c.Name, c.Shared}]; ok {
		return k
	}
	name := c.Name
	if name != "" {
		name = strings.ToUpper(name[:1]) + name[1:]
	}

	id := strings.ReplaceAll(c.Name, " ", "-")
	if c.Shared {
		id += "-" + sharedScope
	}

	return known{id: id, name: name, colour: "#d8d4c8"}
}

// sum is what the parts of c hold and did together. Its Limit is what each may hold, 0 where they
// have not all the same, as pages loaded before and after it changed.
func (c Cache) sum() caches.Stats {
	var all caches.Stats
	for i, part := range c.Parts {
		if i == 0 {
			all.Limit, all.LimitBytes = part.Limit, part.LimitBytes
		}
		if part.Limit != all.Limit {
			all.Limit = 0
		}
		all = added(all, part.Stats)
	}

	return all
}

// fullest is how full the fullest part of c is, from 0 to 1: each has the limit for itself.
func (c Cache) fullest() float64 {
	most := 0.0
	for _, part := range c.Parts {
		if part.Limit <= 0 {
			continue
		}
		held := part.Entries
		if part.LimitBytes {
			held = part.Bytes
		}
		most = max(most, float64(held)/float64(part.Limit))
	}

	return min(most, 1)
}

// reused is the share of what was asked for that was there, below 0 where nothing was asked.
func reused(st caches.Stats) float64 {
	asked := st.Hits + st.Misses
	if asked == 0 {
		return -1
	}

	return float64(st.Hits) / float64(asked)
}

// The scopes the tab lists.
const (
	allScope    = "all"
	pageScope   = "page"
	sharedScope = "shared"
)

// heldPlace is the place of the column the table opens sorted by.
const heldPlace = 2

//nolint:gochecknoglobals // a table
var cacheColumns = []Column{
	{ID: "name", Name: "Cache"},
	{ID: "scope", Name: "Scope", Width: 64},
	{ID: "held", Name: "Held", Width: 80, Number: true, Down: true},
	{ID: "limit", Name: "Limit", Width: 104, Number: true, Down: true},
	{ID: "reused", Name: "Reused", Width: 112, Number: true, Down: true},
	{ID: "dropped", Name: "Dropped", Width: 84, Number: true, Down: true},
	{ID: "empty", Width: 30, Plain: true},
}

// cachesState is what the tab keeps of one tab: the scope listed and what the filter holds.
type cachesState struct {
	Scope, Filter string
	// Chosen is the ID of the cache the pane tells of, "" for none.
	Chosen string
}

// drop is when a cache was last seen to let go of something, and which.
type drop struct {
	at   time.Duration
	name string
}

// cachesTool is the Caches tab: a line for each cache, read again while it shows.
type cachesTool struct {
	p    *Panel
	kept Caches
	// lines are the rows shown, by the ID of their cache, and watches what
	// was seen of each cache since it was emptied.
	lines   map[string]*cacheLine
	watches map[string]*cacheWatch
	last    drop
	next    time.Duration
	// recording is what was held over the last minute, sampled only while it is on, and the
	// switch in the bar turns it on and off as the one in the pane.
	recording cacheRecording
	switches  *recordSwitch

	table                *Table
	strip                *cacheStrip
	pane                 *cachePane
	filter, bin          *ui.Node
	scopes               map[string]*ui.Node
	over, overText, foot *ui.Node
	// after is the point between how many overflow and the rest of the foot.
	after *ui.Node
	// recorded is whether it records, at the foot's right, in the words of live.
	recorded, live *ui.Node
}

//nolint:gochecknoinits // the registration of the Caches tab
func init() {
	Register(Tab{ID: CachesTab, Label: "Caches", Order: 500, Build: newCaches,
		Icon: `<path d="M8 2l6 3-6 3-6-3zM2 8l6 3 6-3M2 11l6 3 6-3"/>`})
}

func newCaches(p *Panel) Tool {
	c := &cachesTool{
		p:       p,
		lines:   map[string]*cacheLine{},
		watches: map[string]*cacheWatch{},
		scopes:  map[string]*ui.Node{},
	}
	c.table = p.Table(CachesTab, cacheColumns)
	c.table.SortBy(heldPlace, true)
	c.table.Sorted = func(int, bool) { c.list() }
	c.strip = newCacheStrip()
	c.pane = newCachePane(p, func() { c.choose("") }, c.record)

	c.overText = html.Span()
	c.over = html.Span(ui.ID("dt-caches-over"), p.Icon(pictureWarn), c.overText)
	c.live = html.Span()
	c.recorded = html.Span(
		ui.ID("dt-caches-live"),
		html.Span(ui.Class("dt-perf-dot")),
		c.live,
	)
	c.after = html.Span(ui.Text("·"))
	c.foot = html.Span(ui.ID("dt-caches-foot"))

	body := html.Div(
		ui.ID("dt-caches"),
		c.strip.node,
		html.Div(ui.Class("dt-body"), c.table.Node(), c.pane.node),
	)

	return Tool{
		Bar:    c.bar(),
		Body:   body,
		Show:   c.show,
		Update: c.update,
	}
}

// bar is the tab's bar: a bin for what is listed, a filter, the scopes and the way to the limits.
func (c *cachesTool) bar() *ui.Node {
	c.switches = newRecordSwitch("dt-caches-record", c.record)
	c.bin = c.glyph("dt-caches-empty", "clear", "Empty all", c.emptyListed)
	c.filter = html.Input(
		ui.ID("dt-caches-filter"),
		ui.Placeholder("Filter caches"),
		ui.Attr("aria-label", "Filter caches"),
	)
	ui.On(c.filter, ui.EventInput, func() {
		c.state().Filter = c.p.doc.Value(c.filter)
		c.list()
	})
	bar := html.Div(
		ui.Class("dt-bar"),
		c.switches.node,
		c.bin,
		html.Label(ui.Class("dt-field"), c.p.Icon("filter"), c.filter),
		html.Span(ui.Class("dt-rule")),
	)

	for _, scope := range [][2]string{{allScope, "All"}, {pageScope, "Page"}, {sharedScope, "Shared"}} {
		chip := html.Button(
			ui.ID("dt-caches-scope-"+scope[0]),
			ui.Class("dt-chip"),
			ui.Text(scope[1]),
			ui.OnClick(func() {
				c.state().Scope = scope[0]
				c.list()
			}),
		)
		c.scopes[scope[0]] = chip
		bar.Append(chip)
	}

	limits := c.glyph("dt-caches-limits", "sliders", "Limits", func() {
		if c.p.host.Limits != nil {
			c.p.host.Limits()
		}
	})
	bar.Append(html.Div(ui.Class("dt-space")), limits)

	return bar
}

// glyph is a button of one picture, which says what it does.
func (c *cachesTool) glyph(id, picture, says string, does func()) *ui.Node {
	return html.Button(
		ui.ID(id),
		ui.Class("dt-glyph"),
		ui.Attr("title", says),
		ui.Attr("aria-label", says),
		c.p.Icon(picture),
		ui.OnClick(does),
	)
}

// state is what the tab keeps for the tab shown.
func (c *cachesTool) state() *cachesState {
	state := c.p.State()
	if state.Tool == nil {
		state.Tool = map[string]any{}
	}
	kept, _ := state.Tool[CachesTab].(*cachesState)
	if kept == nil {
		kept = &cachesState{Scope: allScope}
		state.Tool[CachesTab] = kept
	}

	return kept
}

func (c *cachesTool) show() {
	if c.p.doc.Value(c.filter) != c.state().Filter {
		c.p.doc.SetValue(c.filter, c.state().Filter)
	}
	c.p.fillFoot(c.over, c.after, c.foot, c.recorded)
	c.look()
}

// record starts a recording, or stops the one under way, whose last minute stays.
func (c *cachesTool) record() {
	if c.recording.on {
		c.recording.on = false
	} else {
		c.recording.start()
	}
	c.look()
}

// update reads the caches again while the tab shows, or while it records under tools that are
// open, and asks for the frame that will.
func (c *cachesTool) update(shown bool) {
	records := c.recording.on && c.p.state.Open
	if !shown && !records {
		c.recording.paused = c.recording.on
		return
	}
	if shown {
		c.strip.fit(c.p.doc)
	}
	now := c.p.now()
	if now >= c.next {
		c.read()
		if shown && !c.pressed() {
			c.list()
		}
	}
	if shown {
		c.point()
	}
	if c.p.host.FrameIn != nil {
		c.p.host.FrameIn(c.next - now)
	}
}

// pressed reports whether the pointer's button is down: a line stays then where it was pressed.
func (c *cachesTool) pressed() bool {
	if c.p.host.Pointer == nil {
		return false
	}
	_, down := c.p.host.Pointer()

	return down
}

// look reads the caches and lists them.
func (c *cachesTool) look() {
	c.read()
	c.list()
}

func (c *cachesTool) read() {
	c.next = c.p.now() + cachesLook
	c.kept = Caches{}
	if c.p.host.Caches != nil {
		c.kept = c.p.host.Caches()
	}
	c.noteDrops()
	if c.recording.on {
		c.recording.take(c.kept.List, c.p.now())
	}
}

// noteDrops sees which caches let go of something since the last look, and which overflow.
func (c *cachesTool) noteDrops() {
	for _, cache := range c.kept.List {
		is := knownAs(cache)
		watch := c.watches[is.id]
		if watch == nil {
			watch = &cacheWatch{}
			c.watches[is.id] = watch
		}
		if watch.look(cache) {
			c.last = drop{at: c.p.now(), name: is.name}
		}
	}
}

// overflows reports whether cache was seen to let go of something to make room, where that tells of
// a cache that is too small.
func (c *cachesTool) overflows(cache Cache) bool {
	is := knownAs(cache)
	watch := c.watches[is.id]

	return watch != nil && watch.overflows && !is.fills
}

// listed are the caches of the scope chosen that the filter keeps.
func (c *cachesTool) listed() []Cache {
	state := c.state()
	words := strings.ToLower(strings.TrimSpace(state.Filter))

	return slices.DeleteFunc(slices.Clone(c.kept.List), func(cache Cache) bool {
		outside := state.Scope == pageScope && cache.Shared || state.Scope == sharedScope && !cache.Shared

		return outside || !strings.Contains(strings.ToLower(knownAs(cache).name), words)
	})
}

// list shows the caches listed, each on the line it had.
func (c *cachesTool) list() {
	state := c.state()
	for scope, chip := range c.scopes {
		toggle(chip, "chosen", scope == state.Scope)
	}
	says := "Empty these"
	if state.Scope == allScope && strings.TrimSpace(state.Filter) == "" {
		says = "Empty all"
	}
	c.bin.SetAttr("title", says)
	c.bin.SetAttr("aria-label", says)

	listed := c.listed()
	c.bin.RemoveAttr("disabled")
	if !slices.ContainsFunc(listed, mayBeEmptied) {
		c.bin.SetAttr("disabled", "")
	}
	rows := make([]Row, len(listed))
	for i, cache := range listed {
		is := knownAs(cache)
		line := c.lines[is.id]
		if line == nil {
			line = c.line(cache, is)
			c.lines[is.id] = line
		}
		rows[i] = line.say(cache, c.overflows(cache))
	}
	c.table.Refill(rows)
	c.strip.say(c.inOrder(listed))
	c.sayChosen()
	c.sayFoot(listed)
}

// choose shows the pane of the cache of id, or none for the one it shows.
func (c *cachesTool) choose(id string) {
	state := c.state()
	if state.Chosen == id {
		id = ""
	}
	state.Chosen = id
	c.list()
}

// sayChosen marks the line and the block of the cache chosen, and has the pane tell of it.
func (c *cachesTool) sayChosen() {
	chosen := c.state().Chosen
	for id, line := range c.lines {
		toggle(line.row, "selected", id == chosen)
	}
	c.strip.choose(chosen)

	at := slices.IndexFunc(c.kept.List, func(cache Cache) bool { return knownAs(cache).id == chosen })
	if at < 0 {
		c.pane.say(nil, false)
		return
	}
	c.pane.say(&c.kept.List[at], c.overflows(c.kept.List[at]))
	is := knownAs(c.kept.List[at])
	c.pane.lane.say(c.recording.lane(is.id, is.colour), c.recording.on)
}

// inOrder are the caches listed as the table has them, from the top.
func (c *cachesTool) inOrder(listed []Cache) []Cache {
	places := map[*ui.Node]int{}
	for i, row := range c.table.ordered() {
		places[row.Node] = i
	}
	ordered := slices.Clone(listed)
	slices.SortFunc(ordered, func(a, b Cache) int {
		return places[c.lines[knownAs(a).id].row] - places[c.lines[knownAs(b).id].row]
	})

	return ordered
}

func mayBeEmptied(cache Cache) bool { return !knownAs(cache).stays }

func (c *cachesTool) emptyListed() {
	for _, cache := range c.listed() {
		if mayBeEmptied(cache) {
			c.empty(cache)
		}
	}
	c.look()
}

func (c *cachesTool) empty(cache Cache) {
	if c.p.host.EmptyCache != nil {
		c.p.host.EmptyCache(cache.Name, cache.Shared)
	}
	// Its count starts over: what it lets go of next is news again.
	delete(c.watches, knownAs(cache).id)
}

// sayFoot says of the caches listed how many overflow and how much was reused, then the last drop
// seen and the pages open.
func (c *cachesTool) sayFoot(listed []Cache) {
	var all caches.Stats
	overflowing := 0
	for _, cache := range listed {
		sum := cache.sum()
		all.Hits += sum.Hits
		all.Misses += sum.Misses
		if c.overflows(cache) {
			overflowing++
		}
	}
	toggle(c.over, "away", overflowing == 0)
	toggle(c.after, "away", overflowing == 0)
	setText(c.overText, strconv.Itoa(overflowing)+" overflowing")

	var parts []string
	if share := reused(all); share >= 0 {
		parts = append(parts, percent(share)+" reused")
	}
	if c.last.name != "" {
		parts = append(parts, "last drop "+ago(c.p.now()-c.last.at)+", "+c.last.name)
	}
	parts = append(parts, counted(c.kept.Pages, "page")+" open")
	setText(c.foot, strings.Join(parts, " · "))

	says := "Stopped"
	if c.recording.on {
		says = "Recording, every 0.5 s"
	}
	setText(c.live, says)
	toggle(c.recorded, "dt-recording", c.recording.on)
	c.switches.say(c.recording.on)
}

// cacheLine is the row of a cache, whose elements stay from one look to the next: a press on one
// must find it where it was as it is let go of.
type cacheLine struct {
	row, held, limit, meter, filled, reused, share, dropped *ui.Node
	is                                                      known
}

func (c *cachesTool) line(cache Cache, is known) *cacheLine {
	l := &cacheLine{
		is:      is,
		held:    html.Span(),
		limit:   html.Span(),
		filled:  html.Span(),
		reused:  html.Span(),
		share:   html.Span(),
		dropped: html.Span(),
	}
	l.meter = html.Span(ui.Class("dt-meter"), l.filled)
	scope := sharedScope
	if !cache.Shared {
		scope = pageScope
	}
	binned := html.Span(ui.Class("dt-binned"))
	if mayBeEmptied(cache) {
		binned.Append(c.glyph("dt-cache-"+is.id+"-empty", "clear", "Empty "+is.name, func() {
			c.empty(cache)
			c.look()
		}))
	}
	l.row = html.Div(
		ui.ID("dt-cache-"+is.id),
		ui.Class("dt-trow"),
		ui.TabIndex(0),
		ui.OnClick(func() { c.choose(is.id) }),
		html.Span(
			html.Span(ui.Class("dt-dot"), css.Style("background: "+is.colour)),
			html.Span(ui.Text(is.name)),
			c.p.Icon(pictureWarn),
		),
		html.Span(ui.Text(scope)),
		html.Span(l.held),
		html.Span(l.limit, l.meter),
		html.Span(l.reused, html.Span(ui.Class("dt-share"), l.share)),
		html.Span(l.dropped),
		binned,
	)

	return l
}

// say has the line tell what cache holds now, and is the row of it.
func (l *cacheLine) say(cache Cache, overflows bool) Row {
	sum := cache.sum()
	share := reused(sum)
	setText(l.held, heldOf(sum))
	setText(l.limit, limitOf(sum))
	setText(l.dropped, times(sum.Drops))
	setText(l.reused, "–")
	if share >= 0 {
		setText(l.reused, percent(share))
	}
	toggle(l.meter, "away", sum.Limit == 0)
	css.SetStyle(l.filled, "width: "+percent(cache.fullest()))
	css.SetStyle(l.share, "width: "+percent(max(share, 0)))
	toggle(l.row, "dt-overflows", overflows)
	toggle(l.row, "dt-unused", sum.Entries == 0 && sum.Bytes == 0)

	return Row{
		Node:  l.row,
		Cells: l.row.Children(),
		Keys: []Key{
			Text(l.is.name),
			Text(strconv.FormatBool(cache.Shared)),
			Number(float64(sum.Bytes)),
			Number(float64(sum.Limit)),
			Number(share),
			Number(float64(sum.Drops)),
			Number(0),
		},
	}
}

// heldOf is what a cache holds: its bytes, or its entries where it counts none.
func heldOf(st caches.Stats) string {
	switch {
	case st.Bytes > 0:
		return keptBytes(st.Bytes)
	case st.Entries > 0:
		return grouped(st.Entries)
	}

	return "–"
}

// limitOf is the most a cache may hold, in bytes or in entries.
func limitOf(st caches.Stats) string {
	switch {
	case st.Limit == 0:
		return "–"
	case st.LimitBytes:
		return keptBytes(st.Limit)
	}

	return grouped(st.Limit)
}

// keptBytes is n bytes in kB or MB of 1024, as the limits are set.
func keptBytes(n int) string {
	const (
		kilo = 1 << 10
		mega = 1 << 20
	)
	in := func(unit float64) string {
		return strings.TrimSuffix(strconv.FormatFloat(float64(n)/unit, 'f', 1, 64), ".0")
	}
	switch {
	case n < kilo:
		return strconv.Itoa(n) + " B"
	case n < mega:
		return in(kilo) + " kB"
	}

	return in(mega) + " MB"
}

// percent is a share from 0 to 1, whole, and never all or nothing for what is nearly so.
func percent(share float64) string {
	const whole = 100
	n := int(share*whole + 0.5)
	switch {
	case n == whole && share < 1:
		n = whole - 1
	case n == 0 && share > 0:
		n = 1
	}

	return strconv.Itoa(n) + "%"
}

// ago is how long since, in seconds, minutes or hours.
func ago(since time.Duration) string {
	switch {
	case since < time.Second:
		return "now"
	case since < time.Minute:
		return fmt.Sprintf("%d s ago", int(since.Seconds()))
	case since < time.Hour:
		return fmt.Sprintf("%d min ago", int(since.Minutes()))
	}

	return fmt.Sprintf("%d h ago", int(since.Hours()))
}

// setText has n say text, and marks nothing where it did.
func setText(n *ui.Node, text string) {
	if n.Text() != text {
		n.SetText(text)
	}
}
