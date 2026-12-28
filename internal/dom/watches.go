package dom

import (
	"math"
	"slices"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// watch is an element an observer of the page's scripts watches: what
// comes in view of it, or its size (sizes).
type watch struct {
	id   int
	node *webdom.Node
	// told is whether the observer was told of it, once at least.
	told bool
	// hosts are the elements whose shadow trees it is in, from the inside
	// out: light keeps those trees apart from the page's.
	hosts []*webdom.Node

	// root is the element it is seen in, nil for the view, rooted and
	// scrolled its margins, and reached how many of its thresholds what
	// shows of it reached when its observer was last told.

	root             *webdom.Node
	rooted, scrolled margins
	thresholds       []float64
	reached          int

	sizes *sizes
}

// sizes are the boxes of an element a ResizeObserver watches one of.
type sizes struct {
	box                     string
	content, border, pixels geom.Vec2
}

// watched is one box of them, the one the observer asked for.
func (s *sizes) watched() geom.Vec2 {
	switch s.box {
	case "border-box":
		return s.border
	case "device-pixel-content-box":
		return s.pixels
	default:
		return s.content
	}
}

// watches are the elements the page's observers watch: none for most
// pages, which pay nothing for it.
type watches struct {
	all []*watch
	// fresh is whether one was not looked at yet, and changes the count
	// of what scripts changed (sheets) when they were last looked at.
	fresh   bool
	changes int
	// look is what looks at them, and told whether the page's scripts
	// were told of them this frame, the page being drawn since or not.
	look eye
	told bool
}

// Watched is how many elements the page's observers watch.
func (r *Runtime) Watched() int { return len(r.watches.all) }

// watchSight has an observer told what comes in view of a node, by the
// number it gives the pair: with its root, 0 for the view, its margins
// and its thresholds.
func (r *Runtime) watchSight(a arguments) (any, error) {
	node, err := r.node(a, 0)
	if err != nil {
		return nil, err
	}
	w := &watch{
		id:         int(a.number(1)),
		node:       node,
		root:       r.nodes[int(a.number(2))],
		rooted:     marginsOf(a, 3),  //nolint:mnd // the place of an argument
		scrolled:   marginsOf(a, 11), //nolint:mnd // as above
		thresholds: numbersFrom(a, 19),
	}
	r.watch(w)

	return nothing()
}

// marginsOf reads the four sides of a margin: each its number, and
// whether it is in percents.
func marginsOf(a arguments, at int) margins {
	var out margins
	for i := range out {
		out[i] = margin{of: a.number(at + 2*i), percent: a.flag(at + 2*i + 1)}
	}

	return out
}

func numbersFrom(a arguments, at int) []float64 {
	var out []float64
	for i := at; i < len(a); i++ {
		out = append(out, a.number(i))
	}

	return out
}

// watchSize has an observer told the sizes of a node, by the number it
// gives the pair, as one of its boxes changes.
func (r *Runtime) watchSize(a arguments) (any, error) {
	node, err := r.node(a, 0)
	if err != nil {
		return nil, err
	}
	w := &watch{id: int(a.number(1)), node: node, sizes: &sizes{box: a.text(2)}} //nolint:mnd // as above
	for _, host := range numbersFrom(a, 3) {                                     //nolint:mnd // as above
		w.hosts = append(w.hosts, r.nodes[int(host)])
	}
	r.watch(w)

	return nothing()
}

func (r *Runtime) watch(w *watch) {
	r.watches.all = append(r.watches.all, w)
	r.watches.fresh = true
}

// unwatch ends what the numbers given name.
func (r *Runtime) unwatch(a arguments) (any, error) {
	ended := map[int]bool{}
	for i := range a {
		ended[int(a.number(i))] = true
	}
	r.watches.all = slices.DeleteFunc(r.watches.all, func(w *watch) bool { return ended[w.id] })

	return nothing()
}

// watchMoved reports whether an observer is to be told of an element at
// the page's next frame.
func (r *Runtime) watchMoved() bool {
	if len(r.watches.all) == 0 {
		return false
	}
	look := &r.watches.look
	look.opens(r.watches.told)
	r.watches.told = false

	return slices.ContainsFunc(r.watches.all, func(w *watch) bool {
		if w.sizes != nil {
			_, moved := r.sizeOf(w)
			return moved
		}
		_, _, _, moved := r.sightOf(look, w)
		return moved
	})
}

// tellWatches tells the page's observers what moved since they last
// heard: the sizes first, then what is in view, as browsers do once
// they laid a frame out. The page is laid out for it when a script just
// changed it (changed), or watches something new, as the frame is about to be
// anyway; else it is read as it was last drawn.
func (r *Runtime) tellWatches(changed bool) {
	if len(r.watches.all) == 0 {
		r.watches.look.forgets()
		return
	}
	defer func() { r.watches.changes, r.watches.told = r.sheets.changes, true }()
	r.watches.look.opens(false)
	if r.watches.fresh || changed {
		r.watches.fresh = false
		r.layWatched()
	}
	r.letWatchesGo()
	r.tellSizes()
	r.tellSights()
}

// layWatched lays out the page, and those of its kin with an element it
// watches.
func (r *Runtime) layWatched() {
	r.watches.look.forgets()
	laid := map[*Runtime]bool{}
	for _, w := range r.watches.all {
		kept := r.keeper(w.node)
		if !laid[kept] {
			laid[kept] = true
			kept.fresh()
			kept.layout()
		}
	}
}

// letWatchesGo ends the watch of the elements no script holds any more
// and that left the page: none can come back.
func (r *Runtime) letWatchesGo() {
	gone := []any{}
	r.watches.all = slices.DeleteFunc(r.watches.all, func(w *watch) bool {
		held := r.number(w.node) != 0
		if !held {
			gone = append(gone, float64(w.id))
		}
		return !held
	})
	if len(gone) > 0 {
		r.enter("watchersGone", gone...)
	}
}

// tellSizes tells of the sizes that changed. A callback may resize what
// is under its target: that is told in the same frame, each time deeper
// in the page, and the rest at the next one, for it to end.
func (r *Runtime) tellSizes() {
	above := -1
	for {
		told, left := []any{}, false
		shallowest := math.MaxInt
		for _, w := range r.watches.all {
			if w.sizes == nil {
				continue
			}
			now, moved := r.sizeOf(w)
			if !moved {
				continue
			}
			depth := w.depth()
			if depth <= above {
				left = true
				continue
			}
			shallowest = min(shallowest, depth)
			w.sizes, w.told = &now.sizes, true
			told = append(told, now.entry(r, w)...)
		}
		if len(told) == 0 {
			if left {
				r.enter("resizedAgain")
			}
			return
		}
		above = shallowest
		r.enter("resized", told...)
		if len(r.watches.all) == 0 {
			return
		}
		r.layWatched()
	}
}

// depth is how deep w's element is, under the hosts of its shadow trees.
func (w *watch) depth() int {
	depth := depthOf(w.node)
	for _, host := range w.hosts {
		depth += depthOf(host) + 1
	}

	return depth
}

func depthOf(n *webdom.Node) int {
	depth := 0
	for ; webdom.Parent(n) != nil; n = webdom.Parent(n) {
		depth++
	}

	return depth
}

// extent is an element's sizes now, where its content starts in its
// padding box, and whether its lines run down.
type extent struct {
	sizes

	start    geom.Vec2
	vertical bool
}

// sizeOf is the size of what w watches now, and whether its observer is
// to be told of it. What is not laid out, and what is inline but not
// replaced, has none.
func (r *Runtime) sizeOf(w *watch) (extent, bool) {
	now := extent{sizes: sizes{box: w.sizes.box}}
	kept := r.keeper(w.node)
	n := kept.tree.Node(w.node)
	boxes, laid := kept.doc.BoxesOf(n)
	if laid {
		zoom := kept.doc.Zoom()
		now.content = geom.V2(boxes.Content.W, boxes.Content.H).Scale(1 / zoom)
		now.border = geom.V2(boxes.Border.W, boxes.Border.H).Scale(1 / zoom)
		now.start = geom.V2(boxes.Content.X-boxes.Padding.X, boxes.Content.Y-boxes.Padding.Y).Scale(1 / zoom)
		pixels := now.content.Scale(kept.pixelRatio())
		now.pixels = geom.V2(float32(math.Round(float64(pixels.X))), float32(math.Round(float64(pixels.Y))))
	}
	if w.told && now.watched() == w.sizes.watched() {
		return now, false
	}
	if laid && r.hasNoSize(kept.doc, w.node, n) {
		now = extent{sizes: sizes{box: w.sizes.box}}
	}
	if w.told && now.watched() == w.sizes.watched() {
		return now, false
	}
	mode, _ := css.ComputedValue(kept.doc, n, "writing-mode")
	now.vertical = laid && mode != "horizontal-tb" && mode != ""

	return now, true
}

// hasNoSize reports whether an element is inline and not replaced.
func (r *Runtime) hasNoSize(doc *ui.Document, element *webdom.Node, n *ui.Node) bool {
	if !ofHTML(element) || replaced[webdom.AtomOf(element)] {
		return false
	}

	return r.watches.look.held(doc, n).inline()
}

// pixelRatio is how many pixels a px of the page is drawn with.
func (r *Runtime) pixelRatio() float32 {
	if r.host.Ratio == nil {
		return 1
	}
	if ratio := r.host.Ratio(); ratio > 0 {
		return ratio
	}

	return 1
}

// entry is what a script makes a ResizeObserverEntry of: the number of
// the watch and of its element, the content rectangle, then the inline
// and block sizes of the three boxes.
func (s extent) entry(r *Runtime, w *watch) []any {
	out := []any{
		float64(w.id),
		float64(r.ref(w.node)),
		float64(s.start.X),
		float64(s.start.Y),
		float64(s.content.X),
		float64(s.content.Y),
	}
	for _, size := range []geom.Vec2{s.border, s.content, s.pixels} {
		if s.vertical {
			size.X, size.Y = size.Y, size.X
		}
		out = append(out, float64(size.X), float64(size.Y))
	}

	return out
}

// tellSights tells of what came in view, or left it, by a threshold of
// its observer.
func (r *Runtime) tellSights() {
	told, look := []any{}, &r.watches.look
	for _, w := range r.watches.all {
		if w.sizes != nil {
			continue
		}
		seen, ratio, reached, moved := r.sightOf(look, w)
		if !moved {
			continue
		}
		w.told, w.reached = true, reached
		told = append(told, float64(w.id), float64(r.ref(w.node)), reached > 0, ratio, seen.rooted)
		for _, rect := range []edges{seen.target, seen.shown, seen.root} {
			told = append(told, rect.left, rect.top, rect.width(), rect.height())
		}
	}
	if len(told) > 0 {
		r.enter("sighted", told...)
	}
}

// sightOf is what shows of what w watches now: how much of it, how many
// of its thresholds that reaches, and whether its observer is to be
// told, that count having changed.
func (r *Runtime) sightOf(look *eye, w *watch) (sight, float64, int, bool) {
	var seen sight
	kept := r.keeper(w.node)
	n := kept.tree.Node(w.node)
	at := look.standing(kept)
	switch {
	case n == nil || at.size == (geom.Vec2{}):
	case w.root == nil:
		seen = look.inView(kept.doc, n, at.size, at.holder, w.rooted, w.scrolled)
	case r.keeper(w.root) == kept:
		if root := kept.tree.Node(w.root); root != nil {
			seen = look.inRoot(kept.doc, n, root, at.size, w.rooted, w.scrolled)
		}
	}
	ratio, reached := 0.0, 0
	if seen.meets {
		ratio = 1
		if area := seen.target.area(); area > 0 {
			ratio = min(seen.shown.area()/area, 1)
		}
		for reached < len(w.thresholds) && w.thresholds[reached] <= ratio {
			reached++
		}
	}

	return seen, ratio, reached, !w.told || reached != w.reached
}

// standing is where a page stands: the size of its view, and the frame
// it is shown in.
type standing struct {
	size   geom.Vec2
	holder *Holder
}

func (l *eye) standing(r *Runtime) standing {
	if known, asked := l.stands[r]; asked {
		return known
	}
	found := standing{size: r.viewLaid()}
	if r.host.Held != nil {
		found.holder = r.host.Held()
	}
	if l.stands == nil {
		l.stands = map[*Runtime]standing{}
	}
	l.stands[r] = found

	return found
}
