package dom

import (
	"maps"
	"slices"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/light/internal/webdom"
)

// The events a page hears as its view moves.
const (
	resizing  = "resize"
	scrolling = "scroll"
	scrollEnd = "scrollend"
)

// viewMoves is what a page's scripts hear of its view: the events
// something listens to, and the view as they last heard of it.
type viewMoves struct {
	heeded map[string]bool
	size   geom.Vec2
	// within are the scroll events something can hear of any element,
	// and boxes what scrolls, the page included, as it last was.
	within map[string]bool
	boxes  map[*ui.Node]scrolledBox
	// stirred are those a script moved since, which the page hears of
	// though they are back where they were, as in Chrome.
	stirred map[*ui.Node]bool
}

// scrolledBox is what scrolls as the page last heard of it: how far it
// was, and whether the end of that scroll is still to come.
type scrolledBox struct {
	at     geom.Vec2
	ending bool
}

// scrollMove is what the page is to hear of one of them.
type scrollMove struct {
	node         *ui.Node
	moved, ended bool
}

// heed marks an event of the view, or of any element for one that
// scrolls, as listened to: until then, light tells the page nothing of
// it.
func (r *Runtime) heed(a arguments) (any, error) {
	if a.flag(1) {
		if r.moves.within == nil {
			r.moves.within = map[string]bool{}
		}
		r.moves.within[a.text(0)] = true

		return nothing()
	}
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
	body := element(element(r.tree.Root(), ""), webdom.Body)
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

// viewResized reports whether the page is to hear that its view was
// resized. A view that is not laid out has no size: neither losing it
// nor its first one is a resize.
func (r *Runtime) viewResized() bool {
	was, size := r.moves.size, r.viewLaid()
	none := geom.Vec2{}
	resized := was != none && size != none && size != was

	return resized && r.heeds(resizing)
}

// scrollMoves are what scrolled since the last frame, or came to rest,
// the page as its root element, in the order each first scrolled.
func (r *Runtime) scrollMoves() []scrollMove {
	var moves []scrollMove
	for _, n := range r.doc.Scrolled() {
		was := r.moves.boxes[n]
		moved := r.moves.stirred[n] || r.doc.Scroll(n) != was.at
		if !moved && !was.ending {
			continue
		}
		moves = append(moves, scrollMove{node: n, moved: moved, ended: !r.doc.ScrollUnderWay(n)})
	}

	return moves
}

// scrollByScript has scroll move n's content, and notes that it did.
func (r *Runtime) scrollByScript(n *ui.Node, scroll func()) {
	was := r.doc.Scroll(n)
	scroll()
	if r.doc.Scroll(n) == was {
		return
	}

	if r.moves.stirred == nil {
		r.moves.stirred = map[*ui.Node]bool{}
	}
	r.moves.stirred[n] = true
}

// Scrolling reports whether a scroll in the page is not over.
func (r *Runtime) Scrolling() bool {
	return slices.ContainsFunc(r.doc.Scrolled(), r.doc.ScrollUnderWay)
}

// hearsScroll reports whether something listens to an event of what
// scrolls: of the page, or of an element, by a listener that can be told
// of any or by the attribute it is written with.
func (r *Runtime) hearsScroll(n *ui.Node, event string) bool {
	if r.moves.within[event] {
		return true
	}
	if n == r.doc.HTML() {
		return r.heeds(event)
	}
	_, written := n.Attr("on" + event)

	return written
}

// scrollHeard reports whether the page is to hear of a scroll, or of the
// end of one.
func (r *Runtime) scrollHeard() bool {
	return slices.ContainsFunc(r.scrollMoves(), func(move scrollMove) bool {
		return move.moved && r.hearsScroll(move.node, scrolling) || move.ended && r.hearsScroll(move.node, scrollEnd)
	})
}

// ViewMoved reports whether the page's view moved since the last frame,
// and its scripts are to hear of it at the next: it was drawn at another
// size, it or an element of it scrolled or came to rest, an element its
// observers watch moved, or a media query changed its answer. A host
// whose frames come on demand asks for that frame once the page is
// drawn, which is when its view moves. A page that waits for an answer
// is to hear nothing before it.
func (r *Runtime) ViewMoved() bool {
	if r.closed || r.withheld() {
		r.watches.told = false
		return false
	}

	return r.viewResized() || r.scrollHeard() || r.mediaMoved() || r.watchMoved()
}

// tellView tells the page's scripts how its view moved since the last
// frame: once for each event, whatever moved in between.
func (r *Runtime) tellView() {
	resized := r.viewResized()
	if size := r.viewLaid(); size != (geom.Vec2{}) {
		r.moves.size = size
	}
	if resized {
		r.enter("viewResized")
	}
	r.tellScrolls()
}

// tellScrolls tells them of each box that scrolled, then of each whose
// scroll is over.
func (r *Runtime) tellScrolls() {
	moves := r.scrollMoves()
	clear(r.moves.stirred)
	if len(moves) == 0 {
		return
	}

	maps.DeleteFunc(r.moves.boxes, func(n *ui.Node, _ scrolledBox) bool { return !r.connected(n) })

	var moved, ended []any
	for _, move := range moves {
		r.keepScroll(move)
		if move.moved && r.hearsScroll(move.node, scrolling) {
			moved = append(moved, scrolling, r.scrolledRef(move.node))
		}
		if move.ended && r.hearsScroll(move.node, scrollEnd) {
			ended = append(ended, scrollEnd, r.scrolledRef(move.node))
		}
	}

	if told := slices.Concat(moved, ended); len(told) > 0 {
		r.enter("scrolled", told...)
	}
}

// keepScroll keeps what scrolled as the page now knows it.
func (r *Runtime) keepScroll(move scrollMove) {
	if r.moves.boxes == nil {
		r.moves.boxes = map[*ui.Node]scrolledBox{}
	}
	r.moves.boxes[move.node] = scrolledBox{at: r.doc.Scroll(move.node), ending: !move.ended}
}

// scrolledRef is what scrolled as the page knows it: the document for
// its root element.
func (r *Runtime) scrolledRef(n *ui.Node) any {
	if n == r.doc.HTML() {
		return nil
	}
	return r.refOf(n)
}

// viewAt is how far the page is scrolled, in px, once it is laid out.
func (r *Runtime) viewAt(arguments) (any, error) {
	return r.scrolled(r.doc.HTML(), nil)
}

// viewKept is how far the page is scrolled as it was last laid out: what
// an event reads, which lays nothing out.
func (r *Runtime) viewKept(arguments) (any, error) {
	at := r.doc.Scroll(r.doc.HTML())

	return exact(at.X, at.Y), nil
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

	return exact(extent.X, extent.Y), nil
}

// viewTo scrolls the page to the offset a script gave, and viewBy by
// what it gave, kept within what the page scrolls.
func (r *Runtime) viewTo(a arguments) (any, error) {
	return r.scrollTo(r.doc.HTML(), append(arguments{nil}, a...))
}

func (r *Runtime) viewBy(a arguments) (any, error) {
	return r.scrollBy(r.doc.HTML(), append(arguments{nil}, a...))
}
