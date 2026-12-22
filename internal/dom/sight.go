package dom

import (
	"math"
	"strings"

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

	return edges{
		left:   e.left - by[3].px(width),
		top:    e.top - by[0].px(height),
		right:  e.right + by[1].px(width),
		bottom: e.bottom + by[2].px(height),
	}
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
// a root. It keeps what it asked of the elements above, which targets
// share, for as long as nothing moves.
type eye struct {
	clips  map[*ui.Node]clipping
	stands map[*Runtime]standing
}

// clipping is how an element holds those under it: whether it clips
// them, scrolls them, and is what an absolute or a fixed one is placed
// by, and how it is placed itself.
type clipping struct {
	clips, scrolls, places, traps bool
	position                      string
}

func (l *eye) clipping(doc *ui.Document, n *ui.Node) clipping {
	if known, asked := l.clips[n]; asked {
		return known
	}
	value := func(name string) string {
		v, _ := doc.ComputedValue(n, name)
		return v
	}
	position, overflow := value("position"), value("overflow-x")+" "+value("overflow-y")
	inline := value("display") == inlined
	transformed := value("transform") != noEffect || value("filter") != noEffect
	found := clipping{
		clips:    overflow != "visible visible" && !inline,
		scrolls:  overflow != "visible visible" && !strings.Contains(overflow, "clip") && !inline,
		places:   position != "static" || transformed,
		traps:    transformed,
		position: position,
	}
	if l.clips == nil {
		l.clips = map[*ui.Node]clipping{}
	}
	l.clips[n] = found

	return found
}

// through is what shows of a rectangle of n in doc, once the elements
// above it clip it, those that scroll by their padding boxes grown by
// scrolled: up to root, which has to hold n, or to the page for none.
func (l *eye) through(doc *ui.Document, n, root *ui.Node, rect edges, scrolled margins) (edges, bool) {
	if root == nil && !l.clipped(doc, n, rect) {
		return rect, true
	}
	position := l.clipping(doc, n).position
	for above := n.Parent(); above != nil; above = above.Parent() {
		holds := l.clipping(doc, above)
		skipped := position == "fixed" && !holds.traps || position == "absolute" && !holds.places
		if above == root {
			return rect, !skipped
		}
		if skipped {
			continue
		}
		position = holds.position
		if !holds.clips || l.ofTheView(doc, above) {
			continue
		}
		boxes, laid := doc.BoxesOf(above)
		if !laid {
			continue
		}
		clip := edgesOf(boxes.Padding, doc.Zoom())
		if holds.scrolls {
			clip = clip.grown(scrolled)
		}
		shared, meet := rect.with(clip)
		if !meet {
			return edges{}, false
		}
		rect = shared
	}

	return rect, root == nil
}

// clipped reports whether something above n may clip a rectangle of it:
// it goes past its padding box. Only then is their style asked, which
// costs more.
func (l *eye) clipped(doc *ui.Document, n *ui.Node, rect edges) bool {
	for above := n.Parent(); above != nil; above = above.Parent() {
		boxes, laid := doc.BoxesOf(above)
		if laid && !edgesOf(boxes.Padding, doc.Zoom()).holds(rect) && l.clipping(doc, above).clips {
			return true
		}
	}

	return false
}

// ofTheView reports whether what n clips is the page's view: the root
// element's, and the body's when the root element clips nothing.
func (l *eye) ofTheView(doc *ui.Document, n *ui.Node) bool {
	return n == doc.HTML() || n == doc.Body() && !l.clipping(doc, doc.HTML()).clips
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
	if holds := l.clipping(doc, root); holds.clips {
		inner := around.Padding
		inner.W -= around.Scrollbar.X
		inner.H -= around.Scrollbar.Y
		found.root = edgesOf(inner, doc.Zoom())
		if holds.scrolls {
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
