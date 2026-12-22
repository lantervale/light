package dom

import (
	"golang.org/x/net/html/atom"

	"github.com/lantervale/ember/geom"
)

// The events a page hears as its view moves.
const (
	resizing  = "resize"
	scrolling = "scroll"
)

// viewMoves is what a page's scripts hear of its view: the events
// something listens to, and the view as they last heard of it.
type viewMoves struct {
	heeded map[string]bool
	size   geom.Vec2
	scroll geom.Vec2
}

// heed marks an event of the view as listened to: until then, light
// tells the page nothing of it.
func (r *Runtime) heed(a arguments) (any, error) {
	if r.moves.heeded == nil {
		r.moves.heeded = map[string]bool{}
	}
	r.moves.heeded[a.text(0)] = true

	return nothing()
}

// heeds reports whether the page listens to an event of its view: by a
// script, or by the attribute its body is written with.
func (r *Runtime) heeds(event string) bool {
	if r.moves.heeded[event] {
		return true
	}
	body := element(element(r.tree.Root(), 0), atom.Body)
	if body == nil {
		return false
	}
	_, written := r.tree.Attr(body, "on"+event)

	return written
}

// viewLaid is the size the page's view is laid out at, in px, 0 while it
// is not.
func (r *Runtime) viewLaid() geom.Vec2 {
	if r.host.Unseen != nil && r.host.Unseen() {
		return geom.Vec2{}
	}
	return r.viewSize()
}

// viewSize is the size of the page's view, in px.
func (r *Runtime) viewSize() geom.Vec2 {
	if r.host.Viewport == nil {
		return geom.Vec2{}
	}
	width, height := r.host.Viewport()

	return geom.V2(width, height)
}

// viewMoved reports whether the page is to hear that its view was
// resized, then whether that it was scrolled. A view that is not laid
// out has no size: neither losing it nor its first one is a resize.
func (r *Runtime) viewMoved() (bool, bool) {
	was, size := r.moves, r.viewLaid()
	none := geom.Vec2{}
	resized := was.size != none && size != none && size != was.size
	scrolled := r.doc.Scroll(r.doc.HTML()) != was.scroll

	return resized && r.heeds(resizing), scrolled && r.heeds(scrolling)
}

// ViewMoved reports whether the page's scripts are to hear at the next
// frame of what moved since the last one: its view, drawn or scrolled at
// another size or place, an element its observers watch, or the answer
// of a media query. A host whose frames come on demand asks for that
// frame once the page is drawn, which is when its view moves. A page
// that waits for an answer is to hear nothing before it.
func (r *Runtime) ViewMoved() bool {
	if r.closed || r.withheld() {
		r.watches.told = false
		return false
	}
	resized, scrolled := r.viewMoved()

	return resized || scrolled || r.mediaMoved() || r.watchMoved()
}

// tellView tells the page's scripts how its view moved since the last
// frame: once for each event, whatever moved in between.
func (r *Runtime) tellView() {
	resized, scrolled := r.viewMoved()
	if size := r.viewLaid(); size != (geom.Vec2{}) {
		r.moves.size = size
	}
	r.moves.scroll = r.doc.Scroll(r.doc.HTML())
	if resized || scrolled {
		r.enter("viewMoved", resized, scrolled)
	}
}

// viewAt is how far the page is scrolled, in px, once it is laid out.
func (r *Runtime) viewAt(arguments) (any, error) {
	return r.scrolled(r.doc.HTML(), nil)
}

// viewKept is how far the page is scrolled as it was last laid out: what
// an event reads, which lays nothing out.
func (r *Runtime) viewKept(arguments) (any, error) {
	at := r.doc.Scroll(r.doc.HTML())

	return []float32{at.X, at.Y}, nil
}

// viewExtent is the size of what the page's view scrolls over, in px:
// the page with what overflows it, and at least the view.
func (r *Runtime) viewExtent(arguments) (any, error) {
	root := r.doc.HTML()
	r.fresh()
	r.reflow(root)

	extent := r.viewSize()
	if boxes, laid := r.doc.BoxesOf(root); laid {
		zoom := r.doc.Zoom()
		page := geom.V2(boxes.Margin.W, boxes.Margin.H).Scale(1 / zoom)
		overflow := boxes.Scrollable.Scale(1 / zoom)
		extent.X = max(extent.X, page.X, overflow.X)
		extent.Y = max(extent.Y, page.Y, overflow.Y)
	}

	return []float32{extent.X, extent.Y}, nil
}

// viewTo scrolls the page to the offset a script gave, and viewBy by
// what it gave, kept within what the page scrolls.
func (r *Runtime) viewTo(a arguments) (any, error) {
	return r.scrollTo(r.doc.HTML(), append(arguments{nil}, a...))
}

func (r *Runtime) viewBy(a arguments) (any, error) {
	return r.scrollBy(r.doc.HTML(), append(arguments{nil}, a...))
}
