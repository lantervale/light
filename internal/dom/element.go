package dom

import (
	"math"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// put sets an attribute of n, and what of n's state it stands for.
func (r *Runtime) put(n *webdom.Node, name, value string) {
	_, had := attribute(n, name)
	showed := showsPicture(n)
	follow := r.changing(n, name)
	r.tree.SetAttr(n, name, value)
	r.stated(n, name, value)
	follow()
	if name == "src" || name == "srcset" || !showed && showsPicture(n) {
		r.watchImage(n)
	}
	r.scriptAttr(n, name, had)
}

func (r *Runtime) attr(n *webdom.Node, a arguments) (any, error) {
	if value, ok := r.tree.Attr(n, a.text(1)); ok {
		return value, nil
	}
	return nothing()
}

func (r *Runtime) setAttr(n *webdom.Node, a arguments) (any, error) {
	r.put(n, a.text(1), a.text(2))
	return nothing()
}

func (r *Runtime) removeAttr(n *webdom.Node, a arguments) (any, error) {
	name := a.text(1)
	follow := r.changing(n, name)
	r.tree.RemoveAttr(n, name)
	if name == checked {
		r.tickedAsWritten(n)
	}
	follow()
	return nothing()
}

// attrs are the attributes of n in the order its markup wrote them.
func (r *Runtime) attrs(n *webdom.Node, _ arguments) (any, error) {
	out := [][2]string{}
	for a := range webdom.AttributesOf(n) {
		out = append(out, [2]string{a.Name, a.Value})
	}
	return out, nil
}

func (r *Runtime) value(n *ui.Node, _ arguments) (any, error) {
	if r.takesText(n) {
		return r.doc.Value(n), nil
	}
	value, set := n.Attr("value")
	if kind, _ := n.Attr("type"); !set && (kind == checkbox || kind == radios) {
		return "on", nil
	}
	return value, nil
}

// takesText reports whether n's value is what was typed in it.
func (r *Runtime) takesText(n *ui.Node) bool {
	switch r.tagOf(n) {
	case "textarea", selects:
		return true
	case input:
		kind, _ := n.Attr("type")
		switch strings.ToLower(kind) {
		case checkbox, radios, button, submit, reset, "hidden", "image":
			return false
		}
		return true
	}
	return false
}

// changing is asked before a script changes the attribute name of n, and answers what of n's
// state to put right after.
func (r *Runtime) changing(n *webdom.Node, name string) func() {
	if name == selectedMark && webdom.IsHTML(n, option) {
		return r.marking(n)
	}
	if list := listAsked(n, name); list != nil {
		was := has(n, name)

		return func() {
			if was != has(n, name) || name == "size" {
				r.choosesOne(list, n)
			}
		}
	}

	retyped := r.retyping(n, name)
	reticked := r.retick(n, name)
	started := r.startsCaret(n, name)

	return func() {
		retyped()
		reticked()
		started()
	}
}

// retyping is asked before the attribute name of n changes, and answers what to do after: an
// input that held what was typed and becomes a button, a box to tick or a hidden field has it
// written on it, as its value. What the other changes of type do is ui's.
func (r *Runtime) retyping(n *webdom.Node, name string) func() {
	if name != "type" || !webdom.IsHTML(n, input) || !r.holdsTyped(n) {
		return func() {}
	}

	typed := r.doc.Value(n)

	return func() {
		if typed != "" && !r.takesText(n) {
			r.tree.SetAttr(n, "value", typed)
		}
	}
}

// startsCaret is asked before the attribute name of n changes, and answers what to do after: an
// input that told no caret and tells one now has it before its text.
func (r *Runtime) startsCaret(n *webdom.Node, name string) func() {
	if name != "type" || !webdom.IsHTML(n, input) || r.hasCaret(n) {
		return func() {}
	}

	return func() {
		if r.hasCaret(n) {
			r.doc.SetSelectionRange(n, 0, 0)
		}
	}
}

// holdsTyped reports whether n's value is its own, neither what is written on it nor its files.
func (r *Runtime) holdsTyped(n *ui.Node) bool {
	kind, _ := n.Attr("type")

	return r.takesText(n) && !strings.EqualFold(kind, "file")
}

func (r *Runtime) setValue(n *ui.Node, a arguments) (any, error) {
	if r.takesText(n) {
		r.doc.SetValue(n, a.text(1))
	} else {
		n.SetAttr("value", a.text(1))
	}
	return nothing()
}

// markChanged says a person changed the control n, by a click the page acted on (activated).
func (r *Runtime) markChanged(n *ui.Node, _ arguments) (any, error) {
	r.doc.MarkChanged(n)
	return nothing()
}

// selectedText is the text selected, as the page shows it once it is laid
// out.
func (r *Runtime) selectedText(arguments) (any, error) {
	r.fresh()
	r.layout()

	return r.doc.Selection().Text, nil
}

// selectedEnds are where the selection of the page's text begins and
// where it was led: each a text node's number and the characters of it
// before that place. They are none while nothing is selected.
func (r *Runtime) selectedEnds(arguments) (any, error) {
	selected := r.doc.Selection()
	anchor := r.refOf(selected.Anchor.Node)
	focus := r.refOf(selected.Focus.Node)
	if selected.Empty() || anchor == 0 || focus == 0 {
		return []int{}, nil
	}

	from := r.doc.WrittenOffset(selected.Anchor.Node, selected.Anchor.Offset)
	to := r.doc.WrittenOffset(selected.Focus.Node, selected.Focus.Offset)

	return []int{anchor, from, focus, to}, nil
}

// drawn reports whether light has something to draw n with, which it has
// not for what a script or a style holds.
func (r *Runtime) drawn(n *webdom.Node, _ arguments) (any, error) {
	return r.tree.Node(n) != nil, nil
}

// selectText selects from a place in the text of a node to one in the
// text of another, each told in UTF-16 units. Its styles say how the text
// shows, and so where that is.
func (r *Runtime) selectText(n *webdom.Node, a arguments) (any, error) {
	last, err := r.node(a, 2)
	if err != nil {
		return nil, err
	}

	r.fresh()
	r.layout()
	r.doc.Select(r.place(n, a.number(1)), r.place(last, a.number(3)))

	return nothing()
}

func (r *Runtime) place(n *webdom.Node, units float64) ui.Position {
	shown := r.tree.Node(n)
	if shown == nil {
		return ui.Position{}
	}

	return ui.Position{
		Node:   shown,
		Offset: r.shownAt(shown, units),
	}
}

func (r *Runtime) selectNoText(arguments) (any, error) {
	r.doc.ClearSelection()
	return nothing()
}

// selection is where a field's selection begins and ends, in the UTF-16 units that scripts count.
func (r *Runtime) selection(n *ui.Node, _ arguments) (any, error) {
	from, to := r.doc.SelectionRange(n)
	text := []rune(r.doc.Value(n))

	return []int{unitsIn(text, from), unitsIn(text, to)}, nil
}

// unitsIn is how many UTF-16 units the first characters of text take.
func unitsIn(text []rune, characters int) int {
	return len(utf16.Encode(text[:min(characters, len(text))]))
}

// tellsCaret answers a script whether n tells its selection, and lets it be set.
func (r *Runtime) tellsCaret(n *ui.Node, _ arguments) (any, error) { return r.hasCaret(n), nil }

// hasCaret reports whether scripts know of a selection in n: in a line of text of any kind but an
// e-mail address, and in a textarea.
func (r *Runtime) hasCaret(n *ui.Node) bool {
	if r.tagOf(n) != input {
		return r.tagOf(n) == "textarea"
	}

	kind, _ := n.Attr("type")
	switch strings.ToLower(kind) {
	case "email", "number", "date", "month", "week", "time", "datetime-local", "range", "color", "file":
		return false
	}

	return r.takesText(n)
}

// selectRange selects a field's text from one place to another, where the caret
// stands: a selection backward ends before it begins.
func (r *Runtime) selectRange(n *ui.Node, a arguments) (any, error) {
	text := r.doc.Value(n)
	from, to := charactersIn(text, int(a.number(1))), charactersIn(text, int(a.number(2)))
	r.doc.SetSelectionRange(n, from, to)

	return nothing()
}

func (r *Runtime) focus(n *ui.Node, a arguments) (any, error) {
	if !r.connected(n) || r.inert(n) || !r.takesFocus(n) {
		return nothing()
	}
	give := r.doc.Focus
	if a.flag(1) {
		give = r.focusStill
	}

	r.focusing = nil
	give(n)
	if a.flag(2) && !r.doc.Focused(n) {
		// ui gives it the focus once it was drawn: until then the page is
		// told that it has it, and no other element does.
		r.doc.Blur()
		give(n)
		r.focusing = n
	}

	return nothing()
}

// takesFocus reports whether n is shown, as the page now is, so that it may
// have the focus: one without a box, one that is invisible and one among
// contents that are skipped may not.
func (r *Runtime) takesFocus(n *ui.Node) bool {
	r.fresh()
	r.reflow(n)
	if _, boxed := r.doc.BoxOf(n); !boxed {
		return false
	}
	if visibility, _ := css.ComputedValue(r.doc, n, "visibility"); visibility != "visible" {
		return false
	}

	const property, skipped = "content-visibility", "hidden"
	for above := n.Parent(); above != nil; above = above.Parent() {
		if value, _ := css.ComputedValue(r.doc, above, property); value == skipped {
			return false
		}
	}
	return true
}

// focusStill gives n the focus with everything around it scrolled as it
// was: ui brings what takes the focus into view, and each scroller it
// moved goes back. One not laid out yet takes the focus later, and is
// brought into view then.
func (r *Runtime) focusStill(n *ui.Node) {
	var around []*ui.Node
	var were []geom.Vec2
	for scroller := n.Parent(); scroller != nil; scroller = scroller.Parent() {
		around = append(around, scroller)
		were = append(were, r.doc.Scroll(scroller))
	}

	r.doc.Focus(n)

	for i, scroller := range around {
		if r.doc.Scroll(scroller) != were[i] || r.doc.ScrollUnderWay(scroller) {
			r.doc.SetScroll(scroller, were[i])
		}
	}
}

// blur takes the focus off n when n has it, to no element.
func (r *Runtime) blur(n *ui.Node, _ arguments) (any, error) {
	if r.doc.Focused(n) || r.focusing == n {
		r.focusing = nil
		r.doc.Blur()
	}
	return nothing()
}

// holder is the element of the page that has the focus, nil for none.
func (r *Runtime) holder() *ui.Node {
	n := r.doc.FocusedElement()
	if n == nil || !inside(r.doc.Body(), n) {
		return nil
	}

	return n
}

func (r *Runtime) active(arguments) (any, error) {
	if n := r.focusing; n != nil && r.connected(n) && r.holder() == nil {
		return r.refOf(n), nil
	}
	return r.refOf(r.holder()), nil
}

// box is where n is in the page's view: left, top, width and height.
func (r *Runtime) box(n *ui.Node, _ arguments) (any, error) {
	r.fresh()
	r.reflow(n)
	b := r.doc.BorderBox(n)
	return edged(b), nil
}

// exact are lengths as scripts read them. A float32 goes to a script in the
// fewest digits that tell it from the next one, 1740.8047 for 1740.8046875, and
// two lengths then differ by a remainder; a float64 goes whole.
func exact(lengths ...float32) []float64 {
	out := make([]float64, len(lengths))
	for i, length := range lengths {
		out[i] = float64(length)
	}

	return out
}

// edged is a rectangle as scripts read it, [x, y, w, h], its edges on
// Chrome's grid of 1/64 px. Two boxes that touch have edges that ui's
// float32 lengths put a remainder apart: each edge goes to the grid by
// itself, not the size, so that they read as one.
func edged(rect geom.Rect) []float64 {
	left, right := onGrid(rect.X), onGrid(rect.X+rect.W)
	top, bottom := onGrid(rect.Y), onGrid(rect.Y+rect.H)

	return []float64{left, top, right - left, bottom - top}
}

func onGrid(length float32) float64 {
	const steps = 64

	return math.Round(float64(length)*steps) / steps
}

// boxes are the rectangles of the element n, one on each line or in each
// column it spans, [x, y, w, h].
func (r *Runtime) boxes(n *ui.Node, _ arguments) (any, error) {
	r.fresh()
	r.reflow(n)

	out := []any{}
	for _, rect := range r.doc.BoxRects(n) {
		out = append(out, edged(rect))
	}

	return out, nil
}

// textRects are the rectangles of the characters from to to of the text
// node n, counted in UTF-16 units as scripts count them: each line's
// part, [x, y, w, h].
func (r *Runtime) textRects(n *ui.Node, a arguments) (any, error) {
	r.fresh()
	r.reflow(n)
	from := r.shownAt(n, a.number(1))
	to := r.shownAt(n, a.number(2))

	out := []any{}
	for _, rect := range r.doc.TextRects(n, from, to) {
		out = append(out, edged(rect))
	}

	return out, nil
}

// shownAt is the place, in what the text node n shows, of the character
// after units UTF-16 units of what it holds.
func (r *Runtime) shownAt(n *ui.Node, units float64) int {
	written := charactersIn(n.Text(), int(units))

	return r.doc.ShownOffset(n, written)
}

// charactersIn is how many characters of text its first units UTF-16
// units hold.
func charactersIn(text string, units int) int {
	count := 0
	for _, c := range text {
		if units <= 0 {
			break
		}
		units -= utf16.RuneLen(c)
		count++
	}

	return count
}

// replaced are the elements whose box is a replaced element's, which
// keeps its size inline.
//
//nolint:gochecknoglobals // a constant table
var replaced = map[string]bool{
	webdom.Img: true, webdom.Video: true, webdom.Canvas: true, webdom.Iframe: true, webdom.Embed: true,
	webdom.Object: true, webdom.Input: true, webdom.Select: true, webdom.Textarea: true, webdom.Button: true,
}

func isReplaced(n *webdom.Node) bool {
	return ofHTML(n) && replaced[webdom.TagName(n)] || webdom.IsSVG(n, webdom.Svg)
}

// clientBox is what CSSOM View's client and scroll sizes read of an
// element, in px: the widths of its left and top borders, its padding
// box less its scrollbars, and its scrolling area, its scrollable
// overflow and at least that padding box. A table's are its border box,
// with no border, as browsers read it. All are 0 for an inline box that
// is not a replaced element's, or one not laid out.
func (r *Runtime) clientBox(element *webdom.Node, _ arguments) (any, error) {
	n := r.shown(element)
	r.fresh()
	r.reflow(n)
	none := exact(0, 0, 0, 0, 0, 0)

	boxes, laid := r.doc.BoxesOf(n)
	if !laid {
		return none, nil
	}
	display, _ := css.ComputedValue(r.doc, n, "display")
	if display == inlined && !isReplaced(element) {
		return none, nil
	}

	zoom := r.doc.Zoom()
	if display == "table" || display == "inline-table" {
		width := boxes.Border.W / zoom
		height := boxes.Border.H / zoom
		return exact(0, 0, width, height, width, height), nil
	}
	left := (boxes.Padding.X - boxes.Border.X) / zoom
	top := (boxes.Padding.Y - boxes.Border.Y) / zoom
	client := geom.V2(boxes.Padding.W, boxes.Padding.H).Sub(boxes.Scrollbar).Scale(1 / zoom)
	scrolling := boxes.Scrollable.Scale(1 / zoom)

	return exact(
		left,
		top,
		client.X,
		client.Y,
		max(scrolling.X, client.X),
		max(scrolling.Y, client.Y),
	), nil
}

// laid reports whether n is laid out: shown, whatever its size.
func (r *Runtime) laid(n *ui.Node, _ arguments) (any, error) {
	r.fresh()
	r.reflow(n)
	_, shown := r.doc.BoxOf(n)
	return shown, nil
}

// scrolls answers whether n holds more than it shows a way its user scrolls it.
func (r *Runtime) scrolls(n *ui.Node, _ arguments) (any, error) {
	r.fresh()
	r.reflow(n)

	return r.scrollsFurther(n), nil
}

// scroller is the first element in n that scrolls further than it shows, none for no such.
func (r *Runtime) scroller(n *ui.Node, _ arguments) (any, error) {
	r.fresh()
	r.reflow(n)
	for inside := range n.Descendants() {
		if r.scrollsFurther(inside) {
			return r.refOf(inside), nil
		}
	}

	return nothing()
}

// scrollsFurther reports of n, as it was last laid out, what scrolls answers. It asks for a style
// only where something overflows, as a page has thousands of elements and few such.
func (r *Runtime) scrollsFurther(n *ui.Node) bool {
	boxes, laid := r.doc.BoxesOf(n)
	if !laid {
		return false
	}
	client := geom.V2(boxes.Padding.W, boxes.Padding.H).Sub(boxes.Scrollbar)

	return boxes.Scrollable.Y > client.Y && r.scrollsBy(n, "overflow-y") ||
		boxes.Scrollable.X > client.X && r.scrollsBy(n, "overflow-x")
}

// scrollsBy reports whether n's user scrolls it, by the overflow property of one axis.
func (r *Runtime) scrollsBy(n *ui.Node, property string) bool {
	const asNeeded, always = "auto", "scroll"
	value, _ := css.ComputedValue(r.doc, n, property)

	return value == asNeeded || value == always
}

// scrolled is how far n's content is scrolled, in px: its scrollLeft
// and scrollTop, 0 for an element that scrolls nothing.
func (r *Runtime) scrolled(n *ui.Node, _ arguments) (any, error) {
	r.fresh()
	r.reflow(n)
	at := r.doc.Scroll(n)

	return exact(at.X, at.Y), nil
}

// scrollTo scrolls n's content to the offset a script gave, kept within
// what n scrolls, as element.scrollTo and scrollLeft's setter do.
func (r *Runtime) scrollTo(n *ui.Node, a arguments) (any, error) {
	r.fresh()
	r.reflow(n)
	to := geom.V2(float32(a.number(1)), float32(a.number(2)))
	r.scrollByScript(n, func() { r.doc.SetScroll(n, to) })

	return nothing()
}

// scrollBy scrolls n's content by what a script gave, as
// element.scrollBy does.
func (r *Runtime) scrollBy(n *ui.Node, a arguments) (any, error) {
	r.fresh()
	r.reflow(n)
	by := geom.V2(float32(a.number(1)), float32(a.number(2)))
	r.scrollByScript(n, func() { r.doc.ScrollBy(n, by) })

	return nothing()
}

func (r *Runtime) reveal(n *ui.Node, _ arguments) (any, error) {
	if r.connected(n) {
		r.doc.ScrollIntoView(n)
	}
	return nothing()
}

// at is the element at a point of the view as the page stands now, what a script changed
// just before laid out, 0 for none.
func (r *Runtime) at(a arguments) (any, error) {
	point := r.pointed(a)
	n := r.nodeOf(r.doc.ElementAt(point))
	if n == nil || !r.tree.Connected(n) {
		return 0, nil
	}

	return r.ref(n), nil
}

// allAt are the elements at a point of the view, front to back.
func (r *Runtime) allAt(a arguments) (any, error) {
	refs := []int{}
	for _, u := range r.doc.ElementsAt(r.pointed(a)) {
		n := r.nodeOf(u)
		if n == nil || !r.tree.Connected(n) {
			continue
		}
		refs = append(refs, r.ref(n))
	}

	return slices.Compact(refs), nil
}

// caretAt is the place in a text at a point of the view: its text node or its field, and how
// many characters stand before it. It is nothing where no text is.
func (r *Runtime) caretAt(a arguments) (any, error) {
	place, ok := r.doc.PositionAt(r.pointed(a))
	n := r.nodeOf(place.Node)
	if !ok || n == nil || !r.tree.Connected(n) {
		return nothing()
	}

	offset := place.Offset
	if place.Node.IsText() {
		offset = r.doc.WrittenOffset(place.Node, offset)
	}

	return []int{r.ref(n), offset}, nil
}

// pointed is the point a script names, in the page as it stands now.
func (r *Runtime) pointed(a arguments) geom.Vec2 {
	r.fresh()
	r.layout()

	return geom.V2(float32(a.number(0)), float32(a.number(1))).Scale(r.doc.Zoom())
}

// void are the elements written without an end.
//
//nolint:gochecknoglobals // a constant set
var void = map[string]bool{
	"area": true, "base": true, "basefont": true, "bgsound": true, "br": true, "col": true, "embed": true,
	"frame": true, "hr": true, "img": true, input: true, "keygen": true, "link": true, "meta": true, "param": true,
	"source": true, "track": true, "wbr": true,
}

// raw are the elements whose text is written as it is.
//
//nolint:gochecknoglobals // a constant set
var raw = map[string]bool{
	"script": true, style: true, "xmp": true, "iframe": true, "noembed": true, "noframes": true, "plaintext": true,
	"noscript": true,
}

// html is the markup of what n holds, of n too when asked for its
// outer markup, as a browser writes it.
func (r *Runtime) html(n *webdom.Node, a arguments) (any, error) {
	if r.xmlOf(n) {
		return web.MarkupXML(n, a.flag(1)), nil
	}
	var out strings.Builder
	if a.flag(1) {
		r.write(&out, n)
	} else {
		r.inner(&out, n)
	}
	return out.String(), nil
}

func (r *Runtime) inner(out *strings.Builder, n *webdom.Node) {
	holder := n
	if content := r.tree.Content(n); content != nil {
		holder = content
	}
	for c := webdom.FirstChild(holder); c != nil; c = webdom.NextSibling(c) {
		r.write(out, c)
	}
}

func (r *Runtime) write(out *strings.Builder, n *webdom.Node) {
	switch webdom.KindOf(n) {
	case webdom.KindText, webdom.KindCDATA:
		if p := webdom.Parent(n); p != nil && ofHTML(p) && raw[webdom.TagName(p)] {
			out.WriteString(webdom.Text(n))
		} else {
			out.WriteString(textEscaper.Replace(webdom.Text(n)))
		}
	case webdom.KindInstruction:
		out.WriteString("<?" + webdom.TagName(n) + " " + webdom.Text(n) + ">")
	case webdom.KindComment:
		out.WriteString("<!--" + webdom.Text(n) + "-->")
	case webdom.KindDoctype:
		out.WriteString("<!DOCTYPE " + webdom.TagName(n) + ">")
	case webdom.KindDocument:
		r.inner(out, n)
	case webdom.KindElement:
		name := r.written(n)
		out.WriteString("<" + name)
		for a := range webdom.AttributesOf(n) {
			out.WriteString(" " + a.Name + `="` + valueEscaper.Replace(a.Value) + `"`)
		}
		out.WriteString(">")
		if ofHTML(n) && void[webdom.TagName(n)] {
			return
		}
		r.inner(out, n)
		out.WriteString("</" + name + ">")
	}
}

//nolint:gochecknoglobals // how markup escapes text and attribute values
var (
	textEscaper  = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\u00a0", "&nbsp;")
	valueEscaper = strings.NewReplacer("&", "&amp;", `"`, "&quot;", "<", "&lt;", ">", "&gt;", "\u00a0", "&nbsp;")
)
