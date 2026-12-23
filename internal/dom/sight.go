package dom

import (
	"math"
	"time"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
)

// edges is a rectangle by its sides, in px.
type edges struct{ left, top, right, bottom float64 }

// layoutUnit is what browsers round a side to: 1/64 of a px.
const layoutUnit = 64

// noEffect is a transform or a filter that does nothing.
const noEffect = "none"

// inlined is the display of what is laid out in lines.
const inlined = "inline"

// The values of overflow that make no scroll container.
const (
	overflowing = "visible"
	clipped     = "clip"
)

// edgesOf is a box of a Document zoomed by zoom.
func edgesOf(box geom.Rect, zoom float32) edges {
	side := func(at float64) float64 { return math.Round(at/float64(zoom)*layoutUnit) / layoutUnit }
	left, top := float64(box.X), float64(box.Y)

	return edges{
		left:   side(left),
		top:    side(top),
		right:  side(left + float64(box.W)),
		bottom: side(top + float64(box.H)),
	}
}

func (e edges) width() float64  { return e.right - e.left }
func (e edges) height() float64 { return e.bottom - e.top }
func (e edges) area() float64   { return e.width() * e.height() }

func (e edges) holds(o edges) bool {
	return e.left <= o.left && e.top <= o.top && e.right >= o.right && e.bottom >= o.bottom
}

// with is what e and o share, and whether they meet: by a side is
// enough.
func (e edges) with(o edges) (edges, bool) {
	shared := edges{
		left:   max(e.left, o.left),
		top:    max(e.top, o.top),
		right:  min(e.right, o.right),
		bottom: min(e.bottom, o.bottom),
	}

	return shared, shared.left <= shared.right && shared.top <= shared.bottom
}

func (e edges) moved(x, y float64) edges {
	return edges{left: e.left + x, top: e.top + y, right: e.right + x, bottom: e.bottom + y}
}

// margin is one side of a rootMargin or a scrollMargin: px, or percents
// of what it is around.
type margin struct {
	of      float64
	percent bool
}

func (m margin) px(size float64) float64 {
	if m.percent {
		return m.of * size / 100 //nolint:mnd // percents
	}
	return m.of
}

// margins are the four, from the top as CSS writes them.
type margins [4]margin

func (e edges) grown(by margins) edges {
	width, height := e.width(), e.height()
	left, right := met(e.left-by[3].px(width), e.right+by[1].px(width))
	top, bottom := met(e.top-by[0].px(height), e.bottom+by[2].px(height))

	return edges{
		left:   left,
		top:    top,
		right:  right,
		bottom: bottom,
	}
}

// met is two sides that margins bring together, which rounding alone
// may have crossed.
func met(from, to float64) (float64, float64) {
	if from > to && from-to < 1.0/layoutUnit {
		return to, to
	}

	return from, to
}

// Holder is where a frame's document is shown: the iframe of the
// document around it, the size of that one's view, in px, and where that
// one is shown, nil for a tab's page. Kin is whether the two are of one
// origin.
type Holder struct {
	Doc   *ui.Document
	Frame *ui.Node
	Size  geom.Vec2
	Kin   bool
	Outer *Holder
}

// eye looks for what shows of an element: through what clips it, up to
// a root. A style costs the cascade of its element, so the eye keeps
// what it read of one from a look to the next, until something of its
// document is restyled.
type eye struct {
	read   map[*ui.Document]*readStyles
	stands map[*Runtime]standing
}

// readStyles are what an eye read of the elements of a document, drawn
// being when that one was last drawn.
type readStyles struct {
	of    map[*ui.Node]*held
	drawn time.Time
}

// opens begins a look. follows is whether one draw at most came since
// the last one: what a document restyled in it is then told by its
// costs, where those of the draws before are lost.
func (l *eye) opens(follows bool) {
	clear(l.stands)
	for doc, read := range l.read {
		drawn := lastDrawn(doc)
		if drawn.Equal(read.drawn) {
			continue
		}
		read.drawn = drawn
		if !follows || doc.Costs().Restyled > 0 {
			clear(read.of)
		}
	}
}

// lastDrawn is when a document was last drawn: zero before its first
// time.
func lastDrawn(doc *ui.Document) time.Time {
	runs := doc.Costs().Runs
	if len(runs) == 0 {
		return time.Time{}
	}

	return runs[0].Began
}

// forgets drops the styles read, a script having changed the page.
func (l *eye) forgets() { l.read = nil }

// held is how an element is styled, for what is under it: its display,
// its position and its overflow, each read once it is asked for.
type held struct {
	doc  *ui.Document
	node *ui.Node

	display, position, across, down string
}

func (l *eye) held(doc *ui.Document, n *ui.Node) *held {
	read := l.read[doc]
	if read == nil {
		read = &readStyles{of: map[*ui.Node]*held{}, drawn: lastDrawn(doc)}
		if l.read == nil {
			l.read = map[*ui.Document]*readStyles{}
		}
		l.read[doc] = read
	}
	if known, asked := read.of[n]; asked {
		return known
	}
	found := &held{doc: doc, node: n}
	read.of[n] = found

	return found
}

// read is the value of a property, asked for once: into is where it is
// kept.
func (h *held) read(name string, into *string) string {
	if *into == "" {
		*into, _ = css.ComputedValue(h.doc, h.node, name)
	}

	return *into
}

func (h *held) inline() bool      { return h.read("display", &h.display) == inlined }
func (h *held) placedBy() string  { return h.read("position", &h.position) }
func (h *held) overflowX() string { return h.read("overflow-x", &h.across) }
func (h *held) overflowY() string { return h.read("overflow-y", &h.down) }
func (h *held) clipsAcross() bool { return h.overflowX() != overflowing && !h.inline() }
func (h *held) clipsDown() bool   { return h.overflowY() != overflowing && !h.inline() }
func (h *held) clips() bool       { return h.clipsAcross() || h.clipsDown() }

// scrolls reports whether it is a scroll container, which clips both
// ways: overflow: clip is none.
func (h *held) scrolls() bool {
	return h.clips() && h.overflowX() != clipped && h.overflowY() != clipped
}

// traps reports whether it is what a fixed element under it is placed
// by. An animation changes that and restyles nothing, so it is read each
// time.
func (h *held) traps() bool {
	for _, name := range []string{"transform", "filter"} {
		if value, _ := css.ComputedValue(h.doc, h.node, name); value != noEffect {
			return true
		}
	}

	return false
}

// skips reports whether an element under it, of that position, is placed
// by something further up.
func (h *held) skips(position string) bool {
	switch position {
	case "fixed":
		return !h.traps()
	case "absolute":
		return h.placedBy() == "static" && !h.traps()
	default:
		return false
	}
}

// clip is what it shows of what is under it: its padding box, grown by
// scrolled when it scrolls, without end the way it does not clip.
func (h *held) clip(padding edges, scrolled margins) edges {
	if h.scrolls() {
		padding = padding.grown(scrolled)
	}
	if !h.clipsAcross() {
		padding.left, padding.right = math.Inf(-1), math.Inf(1)
	}
	if !h.clipsDown() {
		padding.top, padding.bottom = math.Inf(-1), math.Inf(1)
	}

	return padding
}

// through is what shows of a rectangle of n in doc, once the elements
// above it clip it, those that scroll by their padding boxes grown by
// scrolled: up to root, which has to hold n, or to the page for none.
func (l *eye) through(doc *ui.Document, n, root *ui.Node, rect edges, scrolled margins) (edges, bool) {
	if root == nil && !l.clipped(doc, n, rect) {
		return rect, true
	}
	position := l.held(doc, n).placedBy()
	for above := n.Parent(); above != nil; above = above.Parent() {
		holds := l.held(doc, above)
		skipped := holds.skips(position)
		if above == root {
			return rect, !skipped
		}
		if skipped {
			continue
		}
		position = holds.placedBy()
		padding, past := goesPast(doc, above, rect)
		if !past || !holds.clips() || l.ofTheView(doc, above) {
			continue
		}
		shared, meet := rect.with(holds.clip(padding, scrolled))
		if !meet {
			return edges{}, false
		}
		rect = shared
	}

	return rect, root == nil
}

// goesPast is the padding box of n, and whether a rectangle goes past
// it.
func goesPast(doc *ui.Document, n *ui.Node, rect edges) (edges, bool) {
	boxes, laid := doc.BoxesOf(n)
	if !laid {
		return edges{}, false
	}
	padding := edgesOf(boxes.Padding, doc.Zoom())

	return padding, !padding.holds(rect)
}

// clipped reports whether something above n may clip a rectangle of it:
// it goes past its padding box. Only then is their style asked, which
// costs more.
func (l *eye) clipped(doc *ui.Document, n *ui.Node, rect edges) bool {
	for above := n.Parent(); above != nil; above = above.Parent() {
		_, past := goesPast(doc, above, rect)
		if past && !l.ofTheView(doc, above) && l.held(doc, above).clips() {
			return true
		}
	}

	return false
}

// ofTheView reports whether what n clips is the page's view: the root
// element's, and the body's when the root element clips nothing.
func (l *eye) ofTheView(doc *ui.Document, n *ui.Node) bool {
	return n == doc.HTML() || n == doc.Body() && !l.held(doc, doc.HTML()).clips()
}

// sight is how much of a target shows: its rectangle, what shows of it
// and the root's rectangle, in the target's document, and whether the
// target and the root meet. A root the target's document may not know
// has none.
type sight struct {
	target, shown, root edges
	rooted, meets       bool
}

// inView is what shows of n of doc in the view of the tab: through its
// own, size px, then through each document around it. rooted grows the
// tab's view and scrolled what scrolls, as long as all are kin.
func (l *eye) inView(doc *ui.Document, n *ui.Node, size geom.Vec2, holder *Holder, rooted, scrolled margins) sight {
	var found sight
	box, laid := doc.BoxesOf(n)
	if !laid {
		return found
	}
	found.target = edgesOf(box.Border, doc.Zoom())
	found.rooted, found.meets = true, true
	rect := found.target
	var x, y float64
	for {
		view := edges{right: float64(size.X), bottom: float64(size.Y)}
		switch {
		case holder == nil && found.rooted:
			view = view.grown(rooted)
			found.root = view
		case holder != nil && found.rooted && holder.Kin:
			view = view.grown(scrolled)
		}
		if found.meets {
			rect, found.meets = rect.with(view)
		}
		if found.meets {
			rect, found.meets = l.through(doc, n, nil, rect, scrolled)
		}
		if holder == nil {
			break
		}
		content, shown := holder.Doc.BoxOf(holder.Frame)
		if !shown {
			return sight{target: found.target}
		}
		if !holder.Kin {
			found.rooted, scrolled = false, margins{}
		}
		at := edgesOf(content, holder.Doc.Zoom())
		rect = rect.moved(at.left, at.top)
		x, y = x+at.left, y+at.top
		doc, n, size, holder = holder.Doc, holder.Frame, holder.Size, holder.Outer
	}
	if found.meets {
		found.shown = rect.moved(-x, -y)
	}

	return found
}

// inRoot is what shows of n of doc in an element above it that is the
// root, or in the page's own view for the root element.
func (l *eye) inRoot(doc *ui.Document, n, root *ui.Node, size geom.Vec2, rooted, scrolled margins) sight {
	if root == doc.HTML() {
		return l.inView(doc, n, size, nil, rooted, scrolled)
	}
	var found sight
	box, laid := doc.BoxesOf(n)
	around, shown := doc.BoxesOf(root)
	if !laid || !shown {
		return found
	}
	found.target = edgesOf(box.Border, doc.Zoom())
	found.root, found.rooted = edgesOf(around.Border, doc.Zoom()), true
	if holds := l.held(doc, root); holds.clips() {
		inner := around.Padding
		inner.W -= around.Scrollbar.X
		inner.H -= around.Scrollbar.Y
		found.root = edgesOf(inner, doc.Zoom())
		if holds.scrolls() {
			found.root = found.root.grown(scrolled)
		}
	}
	found.root = found.root.grown(rooted)

	rect, held := l.through(doc, n, root, found.target, scrolled)
	if held {
		found.shown, found.meets = rect.with(found.root)
	}
	if !found.meets {
		found.shown = edges{}
	}

	return found
}
