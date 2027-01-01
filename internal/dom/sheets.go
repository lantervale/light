package dom

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// sheets are the page's stylesheets as scripts change them: one for
// each style element and each link to a stylesheet in the page, in the
// page's order, then those scripts made themselves (new CSSStyleSheet).
// The tree is read again for them at the frame after a change (repaged),
// and before a script reads what a change it made may have moved (stale).
type sheets struct {
	by  map[*webdom.Node]*sheet
	ids map[int]*sheet
	// made are the sheets scripts made, adopted or not.
	made  []*sheet
	last  int
	stale bool
	// edited is set by an operation of restyles, and read is what the
	// sheets were last read from.
	edited bool
	read   readFrom
	// loading counts the links whose sheets are on their way.
	loading int
	// changes counts what may have changed a computed style: each
	// operation of restyles and each frame.
	changes int
}

// readFrom is the page the sheets were read from: how many times its tree
// had changed, and the address its references are read from.
type readFrom struct {
	changes    int
	references string
}

// sheet is one stylesheet: of the element owner, or a script's own.
type sheet struct {
	id    int
	owner *webdom.Node
	// has is the Document's sheet, nil for a link not loaded yet.
	has *ui.Sheet
	// text is the text a style element's sheet was last read from, and
	// version counts the times its rules were read again.
	text    string
	version int
	// href is the address a link's sheet is asked or was read from,
	// from where it came from after its redirects, and stop forgets a
	// request on its way; prepared is the sheet parsed as it arrived,
	// for the Document to take without parsing.
	href, from string
	loaded     bool
	stop       func()
	prepared   *css.PreparedSheet
	// off is whether a script disabled it, adopted whether the page
	// uses one a script made.
	off, adopted bool
	// left is set for the sheet of an element that left the page: scripts
	// still read and change it, and the page no longer uses it.
	left bool
}

func newSheets() sheets {
	return sheets{by: map[*webdom.Node]*sheet{}, ids: map[int]*sheet{}}
}

func (s *sheets) add(owner *webdom.Node) *sheet {
	s.last++
	st := &sheet{id: s.last, owner: owner}
	s.ids[st.id] = st
	if owner != nil {
		s.by[owner] = st
	}
	return st
}

// isStyle reports whether n is a style element, of HTML or of SVG: either
// is a sheet of the whole page.
func isStyle(n *webdom.Node) bool {
	return webdom.IsHTML(n, webdom.Style) || webdom.IsSVG(n, webdom.Style)
}

// styles reports whether n is an element whose text is a stylesheet.
func styles(n *webdom.Node) bool {
	if !isStyle(n) {
		return false
	}
	kind, _ := attribute(n, "type")
	return kind == "" || strings.EqualFold(strings.TrimSpace(kind), "text/css")
}

// links reports whether n is a link to a stylesheet the page uses.
func links(n *webdom.Node) bool {
	if !webdom.IsHTML(n, webdom.Link) {
		return false
	}
	rel, _ := attribute(n, "rel")
	names := strings.Fields(strings.ToLower(rel))
	_, off := attribute(n, "disabled")
	return slices.Contains(names, "stylesheet") && !slices.Contains(names, "alternate") && !off
}

// seedSheets takes the sheets the page was loaded with as those of
// their elements.
func (r *Runtime) seedSheets() {
	for n, styled := range r.tree.Sheets() {
		st := r.sheets.add(n)
		st.has, st.text, st.loaded = styled.Sheet, styled.Text, true
		if webdom.IsHTML(n, webdom.Link) {
			href, _ := attribute(n, "href")
			st.href, st.from = r.resolve(href), styled.Sheet.From()
		}
	}
	r.sheets.stale = true
}

// repaged reports whether the page changed since the sheets followed it. A
// page at rest is not walked again for them.
func (r *Runtime) repaged() bool {
	s := &r.sheets

	return s.stale || s.edited || s.read != r.readNow()
}

func (r *Runtime) readNow() readFrom {
	return readFrom{
		changes:    r.tree.Changes(),
		references: r.references(),
	}
}

// syncSheets reads the page's style elements and links again, and has
// the Document's sheets follow them: one added for an element that
// entered the page, removed for one that left, read again for a text
// that changed, fetched for an address, all in the page's order.
func (r *Runtime) syncSheets() {
	s := &r.sheets
	s.stale, s.edited = false, false
	s.read = r.readNow()
	var found []*webdom.Node
	walk(r.tree.Root(), func(n *webdom.Node) bool {
		if styles(n) || links(n) {
			found = append(found, n)
		}
		return true
	})
	var next *ui.Sheet
	if len(s.made) > 0 {
		next = s.made[0].has
	}
	wanted := make([]*ui.Sheet, 0, len(found))
	for _, n := range slices.Backward(found) {
		st := s.by[n]
		if st == nil {
			st = s.add(n)
		}
		if isStyle(n) {
			r.restyle(st, next)
		} else {
			r.relink(st, next)
		}
		if st.has != nil {
			next = st.has
			wanted = append(wanted, st.has)
		}
	}
	for n, st := range s.by {
		if !slices.Contains(found, n) {
			r.drop(st)
		}
	}
	slices.Reverse(wanted)
	r.reorder(wanted)
}

// restyle has a style element's sheet say what the element holds.
func (r *Runtime) restyle(st *sheet, next *ui.Sheet) {
	text := textOf(st.owner)
	media, _ := attribute(st.owner, "media")
	switch {
	case st.has == nil:
		st.has = css.InsertSheet(r.doc, next, text, ui.From(r.references()), css.InMedia(media))
		st.has.SetDisabled(st.off)
		st.text = text
		st.version++
	case text != st.text:
		css.Replace(st.has, text)
		st.text = text
		st.version++
	}
	css.SetMedia(st.has, media)
}

// relink has a link's sheet be the one at its address: fetched when
// the address is new, the one before kept until it came.
func (r *Runtime) relink(st *sheet, next *ui.Sheet) {
	n := st.owner
	href, _ := attribute(n, "href")
	address := r.resolve(href)
	if strings.TrimSpace(href) == "" || address == "" {
		r.unlink(st)
		return
	}
	media, _ := attribute(n, "media")
	if address != st.href {
		r.unlinking(st)
		st.href, st.loaded = address, false
		r.sheets.loading++
		q := Request{Method: methodGet, Address: address, Sheet: true}.by(n)
		st.stop = r.requestSheet(q, media, func(answer Response, prepared *css.PreparedSheet) {
			if r.sheets.by[n] != st || st.href != address || st.stop == nil {
				return
			}
			st.stop = nil
			r.sheets.loading--
			if answer.Err != nil || answer.Status < 200 || answer.Status > 299 {
				r.say("warn", "A stylesheet was not loaded: "+failure(answer), address)
				r.fire(n, "error", nil)
				return
			}
			if st.has != nil {
				st.has.Remove()
				st.has = nil
			}
			st.text, st.from, st.loaded, st.prepared = answer.Text, answer.Address, true, prepared
			r.syncSheets()
			r.fire(n, "load", nil)
		})
	}
	if st.loaded && st.has == nil {
		st.has = r.insertLinked(next, st, media)
		st.has.SetDisabled(st.off)
		st.version++
	}
	if st.has != nil {
		css.SetMedia(st.has, media)
	}
}

// insertLinked gives the Document a link's sheet before next: the one
// parsed as it arrived, or its text read now when the link was taken
// over from the page as loaded.
func (r *Runtime) insertLinked(next *ui.Sheet, st *sheet, media string) *ui.Sheet {
	if st.prepared != nil {
		prepared := st.prepared
		st.prepared = nil
		return css.InsertPrepared(r.doc, next, prepared)
	}
	return css.InsertSheet(r.doc, next, st.text, ui.From(st.from), css.InMedia(media))
}

// unlink leaves a link with no sheet, and nothing on its way.
func (r *Runtime) unlink(st *sheet) {
	r.unlinking(st)
	if st.has != nil {
		st.has.Remove()
		st.has = nil
	}
	st.href, st.loaded = "", false
}

// unlinking forgets the request of a link's sheet on its way.
func (r *Runtime) unlinking(st *sheet) {
	if st.stop != nil {
		st.stop()
		st.stop = nil
		r.sheets.loading--
		r.waiting = append(r.waiting, r.proceed)
	}
}

// drop parts the sheet of an element that left the page from it: the
// page no longer uses its rules, which scripts holding it still read and
// change, as a browser keeps them; a link's sheet on its way is
// forgotten.
func (r *Runtime) drop(st *sheet) {
	kept := st.has
	r.unlinking(st)
	delete(r.sheets.by, st.owner)
	if kept == nil {
		delete(r.sheets.ids, st.id)
		return
	}
	st.has = css.AddSheet(r.doc, css.Text(kept), ui.From(kept.From()), css.InMedia(css.MediaText(kept)))
	st.has.SetDisabled(true)
	kept.Remove()
	st.owner = nil
	st.left = true
}

// reorder puts the Document's sheets of the page's elements in the
// order wanted, when an element moved among them: each is added again
// with its rules as they stand.
func (r *Runtime) reorder(wanted []*ui.Sheet) {
	var has []*ui.Sheet
	for _, s := range r.doc.StyleSheets() {
		if slices.Contains(wanted, s) {
			has = append(has, s)
		}
	}
	if slices.Equal(has, wanted) {
		return
	}
	var before *ui.Sheet
	if len(r.sheets.made) > 0 {
		before = r.sheets.made[0].has
	}
	for _, has := range slices.Backward(wanted) {
		st := r.sheetOf(has)
		st.has = r.again(has, before)
		before = st.has
	}
}

func (r *Runtime) sheetOf(has *ui.Sheet) *sheet {
	for _, st := range r.sheets.ids {
		if st.has == has {
			return st
		}
	}
	return nil
}

// again is the sheet old added again before another, with its rules,
// its media and whether it is disabled.
func (r *Runtime) again(old, before *ui.Sheet) *ui.Sheet {
	fresh := css.InsertSheet(r.doc, before, css.Text(old), ui.From(old.From()), css.InMedia(css.MediaText(old)))
	fresh.SetDisabled(old.Disabled())
	old.Remove()
	return fresh
}

// fresh has the sheets follow the page before a script reads them,
// when it changed the page since they last did.
func (r *Runtime) fresh() {
	if r.sheets.stale {
		r.syncSheets()
	}
	r.writeFonts()
}

// mutates are the operations that can change which sheets the page
// has, or what they say.
//
//nolint:gochecknoglobals // a constant set
var mutates = map[string]bool{
	"insert": true, opRemove: true, "setText": true, "setHTML": true, "setAttr": true, "removeAttr": true,
}

// restyles are the operations that can change a computed style besides
// those that change the page: the rules of a sheet, its media, the
// sheets adopted and the custom properties registered.
//
//nolint:gochecknoglobals // a constant set
var restyles = map[string]bool{
	"insertRule": true, "deleteRule": true, "setRule": true, "replaceSheet": true, "disableSheet": true,
	"setSheetMedia": true, "adoptSheets": true, "registerProperty": true,
}

// asked notes the operation a script asked for: the sheets are read
// again before a script reads them after one that changed the page,
// and a computed style's names after one that may have changed them.
func (s *sheets) asked(name string) {
	changes := mutates[name]
	s.stale = s.stale || changes
	s.edited = s.edited || restyles[name]
	if changes || restyles[name] {
		s.changes++
	}
}

// styleChanges is how many times a computed style may have changed,
// for a script to know when the names it kept are stale.
func (r *Runtime) styleChanges(*ui.Node, arguments) (any, error) {
	return r.sheets.changes, nil
}

// sheetOps are the operations scripts read and change stylesheets by.
func (r *Runtime) sheetOps() {
	named := func(do func(st *sheet, a arguments) (any, error)) op {
		return func(a arguments) (any, error) {
			r.fresh()
			st := r.sheets.ids[int(a.number(0))]
			if st == nil || st.has == nil {
				return nil, errors.New("InvalidStateError: the stylesheet is no longer the page's")
			}
			return do(st, a)
		}
	}
	for name, do := range map[string]op{
		"sheet":            r.of(r.sheetOfNode),
		"readsSelector":    named(r.readsSelector),
		"scopeLimits":      scopeLimits,
		"namespaceOf":      namespaceDeclared,
		"sheets":           r.sheetList,
		"sheetState":       r.sheetState,
		"sheetRules":       named(func(st *sheet, _ arguments) (any, error) { return st.has.Rules(), nil }),
		"insertRule":       named(r.insertRule),
		"deleteRule":       named(r.deleteRule),
		"setRule":          named(r.setRule),
		"replaceSheet":     named(r.replaceSheet),
		"disableSheet":     named(r.disableSheet),
		"setSheetMedia":    named(r.setSheetMedia),
		"newSheet":         r.newSheet,
		"adoptSheets":      r.adoptSheets,
		"shownSrc":         r.on(shownSrc),
		"computed":         r.on(r.computed),
		"computedUnlaid":   r.on(r.computedUnlaid),
		"scriptValue":      r.on(r.scriptValue),
		"computedStyle":    r.on(r.computedStyle),
		"styleChanges":     r.on(r.styleChanges),
		"supports":         supports,
		"supportsWhen":     supportsWhen,
		"declare":          declare,
		"longhandsOf":      longhandsOf,
		"shorthandOf":      shorthandOf,
		"registerProperty": r.registerProperty,
	} {
		r.ops[name] = do
	}
}

// shownSrc is the address of the picture an img shows, the one ui chose
// among those of its srcset and its picture's sources.
func shownSrc(n *ui.Node, _ arguments) (any, error) {
	src, _ := ui.PictureOf(n)
	return src, nil
}

// sheetOfNode is the sheet of a style element or a link in the page:
// its number and its version, null for none.
func (r *Runtime) sheetOfNode(n *webdom.Node, _ arguments) (any, error) {
	r.fresh()
	if st := r.sheets.by[n]; st != nil && st.has != nil {
		return []int{st.id, st.version}, nil
	}
	return nothing()
}

// sheetList are the numbers of the sheets of the page's elements, in
// the page's order.
func (r *Runtime) sheetList(arguments) (any, error) {
	r.fresh()
	ids := []int{}
	for _, has := range r.doc.StyleSheets() {
		if st := r.sheetOf(has); st != nil && st.owner != nil {
			ids = append(ids, st.id)
		}
	}
	return ids, nil
}

// sheetState is what scripts read of a sheet beside its rules: its
// version, its owner's number, whether it is disabled, its media and
// its address; null for one the page has no more.
func (r *Runtime) sheetState(a arguments) (any, error) {
	r.fresh()
	st := r.sheets.ids[int(a.number(0))]
	if st == nil || st.has == nil {
		return nothing()
	}
	href := ""
	if st.owner != nil && webdom.IsHTML(st.owner, webdom.Link) {
		href = st.href
	}
	return []any{st.version, r.ref(st.owner), st.has.Disabled(), css.MediaText(st.has), href}, nil
}

// insertRule puts a rule a script gives in the sheet, and answers the
// rule as ui writes it: its selectors as CSSOM's selectorText has them.
func (r *Runtime) insertRule(st *sheet, a arguments) (any, error) {
	at := int(a.number(2))
	if err := css.InsertRule(st.has, at, ended(a.text(1))); err != nil {
		return nil, errors.New("SyntaxError: Failed to parse the rule '" + a.text(1) + "'.")
	}
	if refused := mayStand(st.has, at); refused != nil {
		return nil, errors.Join(refused, st.has.DeleteRule(at))
	}

	return st.has.Rule(at), nil
}

func (r *Runtime) deleteRule(st *sheet, a arguments) (any, error) {
	at := int(a.number(1))
	if refused := mayLeave(st.has, at); refused != nil {
		return nil, refused
	}
	if err := st.has.DeleteRule(at); err != nil {
		return nil, errors.New("IndexSizeError: " + err.Error())
	}
	return nothing()
}

// readsSelector answers whether a text is a selector for a rule of the
// sheet, by what its @namespace rules declare: of one that stands in a style
// rule where the script says so, whose selector may begin with a combinator.
func (r *Runtime) readsSelector(st *sheet, a arguments) (any, error) {
	if leavesTheSelector(a.text(1)) {
		return false, nil
	}

	// Every element and every part of one takes a colour. ui leaves out a selector of a part that it
	// has none of, as a ::-webkit- name of Chrome's own, and drops a list for one that is none: * is
	// left where all the others may stand.
	rule := a.text(1) + " , * { color: red }"
	if nested := a.flag(2); nested {
		rule = "a { " + rule + " }"
	}

	read, _ := css.Parse("", namespacesOf(st.has)+rule, css.Browser())

	// The one round it is read too, and holds no declaration.
	for _, one := range read.Rules {
		if len(one.Declarations()) > 0 {
			return true, nil
		}
	}

	return false, nil
}

// setRule gives a rule of the sheet another text, as a script that
// changed its selector or its style does, and answers the rule as ui
// writes it.
func (r *Runtime) setRule(st *sheet, a arguments) (any, error) {
	at := int(a.number(1))
	if err := css.InsertRule(st.has, at, a.text(2)); err != nil {
		return nil, errors.New("SyntaxError: Failed to parse the rule '" + a.text(2) + "'.")
	}
	if err := st.has.DeleteRule(at + 1); err != nil {
		return nil, errors.New("IndexSizeError: " + err.Error())
	}
	return st.has.Rule(at), nil
}

func (r *Runtime) replaceSheet(st *sheet, a arguments) (any, error) {
	css.Replace(st.has, a.text(1))
	st.version++
	return st.version, nil
}

func (r *Runtime) disableSheet(st *sheet, a arguments) (any, error) {
	st.off = a.flag(1)
	st.has.SetDisabled(st.off || st.left || st.owner == nil && !st.adopted)
	return nothing()
}

func (r *Runtime) setSheetMedia(st *sheet, a arguments) (any, error) {
	css.SetMedia(st.has, a.text(1))
	return nothing()
}

// newSheet is a sheet a script made: the page uses it once adopted.
func (r *Runtime) newSheet(a arguments) (any, error) {
	st := r.sheets.add(nil)
	st.has = css.AddSheet(r.doc, "", ui.From(r.references()), css.InMedia(a.text(0)))
	st.off = a.flag(1)
	st.has.SetDisabled(true)
	r.sheets.made = append(r.sheets.made, st)
	return st.id, nil
}

// adoptSheets has the page use the sheets scripts made that are named,
// in that order, after those of its elements.
func (r *Runtime) adoptSheets(a arguments) (any, error) {
	ids, _ := a[0].([]any)
	var adopted []*sheet
	for _, id := range ids {
		number, _ := id.(float64)
		if st := r.sheets.ids[int(number)]; st != nil && st.owner == nil && !st.left && !slices.Contains(adopted, st) {
			adopted = append(adopted, st)
		}
	}
	var order []*sheet
	for _, st := range r.sheets.made {
		st.adopted = slices.Contains(adopted, st)
		if st.adopted {
			order = append(order, st)
		}
	}
	if !slices.Equal(order, adopted) {
		for _, st := range adopted {
			st.has = r.again(st.has, nil)
			r.sheets.made = append(slices.DeleteFunc(r.sheets.made, func(o *sheet) bool { return o == st }), st)
		}
	}
	for _, st := range r.sheets.made {
		st.has.SetDisabled(st.off || !st.adopted)
	}
	return nothing()
}

// computed is one property of an element's computed style as scripts
// read it, or of its pseudo-element named without colons, null for an
// element ui has not styled or a name it does not compute. A custom
// property of a styled element that has no value, as an invalid one, is
// empty.
func (r *Runtime) computed(n *ui.Node, a arguments) (any, error) {
	r.fresh()
	r.reflow(n)
	name := a.text(1)
	if value, ok := r.computedPseudo(n, a.text(2), name); ok {
		return value, nil
	}
	value, ok := css.ComputedValue(r.doc, n, name)
	if !ok && strings.HasPrefix(name, "--") && r.styled(n) {
		return "", nil
	}
	if !ok {
		return nothing()
	}
	if side := r.sideOf(n, name); side != "" {
		if used, laid := r.used(n, side); laid {
			return used, nil
		}
	}
	return resolved(name, value, r.fontSizes(n, name)), nil
}

// styled reports whether ui has styled n: it then has a display.
func (r *Runtime) styled(n *ui.Node) bool {
	_, ok := css.ComputedValue(r.doc, n, "display")

	return ok
}

// computedUnlaid is one property of an element's computed style before
// layout resolves it, as Typed OM's computedStyleMap reads it: a
// transform's functions, an inset's auto; null where ui computes none.
func (r *Runtime) computedUnlaid(n *ui.Node, a arguments) (any, error) {
	r.fresh()
	name := a.text(1)
	value, ok := css.ComputedValueBeforeLayout(r.doc, n, name)
	if !ok {
		return nothing()
	}

	return resolved(name, value, r.fontSizes(n, name)), nil
}

// scriptValue gives n the declaration a script's typed OM set past its
// property's range, name and the text light wrote in the attribute, beside
// that text: ember keeps a corner radius below zero as set, where it holds
// the attribute's calc() to 0, as Chrome does (its decision 0309).
func (r *Runtime) scriptValue(n *ui.Node, a arguments) (any, error) {
	name, text := a.text(1), a.text(2)
	decls, warns := css.ParseInline(name+": "+text, css.Browser(), css.Scripted())
	if len(decls) != 1 || len(warns) != 0 {
		return nothing()
	}

	ui.SetStyled(n, decls[0])

	return nothing()
}

// computedPseudo is one property of the computed style of the
// pseudo-element getComputedStyle names, "" for one it names wrong, and
// false for none or where ui computes none of it: a shorthand, a custom
// property, a highlight, which a script reads on n itself.
func (r *Runtime) computedPseudo(n *ui.Node, pseudo, name string) (string, bool) {
	if pseudo == "" {
		return "", false
	}
	named, ok := pseudoNamed(pseudo)
	if !ok {
		return "", true
	}
	value, ok := css.ComputedPseudoValue(r.doc, n, named, name)
	if !ok {
		return "", false
	}
	fonts := r.fontSizes(n, "")
	return resolved(name, value, fonts), true
}

// pseudoNamed is the pseudo-element text names, without its colons: two,
// or one for the old four; a highlight takes its name in parentheses.
// False for text naming none.
func pseudoNamed(text string) (string, bool) {
	text = strings.ToLower(text)
	legacy := strings.TrimPrefix(text, ":")
	if pseudoElements()[legacy] && legacy != text && !strings.HasPrefix(legacy, ":") {
		return legacy, true
	}
	name, ok := strings.CutPrefix(text, "::")
	if !ok {
		return "", false
	}
	if _, known := pseudoElements()[name]; known {
		return name, true
	}
	inner, ok := strings.CutPrefix(name, "highlight(")
	inner, closed := strings.CutSuffix(inner, ")")
	if ok && closed && inner != "" && strings.IndexFunc(inner, notNameRune) < 0 {
		return name, true
	}
	return "", false
}

// notNameRune reports whether c may not be in a CSS name.
func notNameRune(c rune) bool {
	return c != '-' && c != '_' && c < 0x80 && !unicode.IsLetter(c) && !unicode.IsDigit(c)
}

// reflow has ui style and lay the page out at once, as a browser does
// when a script reads a size: ui keeps the boxes when nothing changed
// since the last layout, and lays out what a script made, moved or
// restyled since.
func (r *Runtime) reflow(n *ui.Node) {
	if r.connected(n) {
		r.layout()
	}
}

// layOutAround lays out the documents of the page's origin it is shown in,
// from the outermost: a script may have just resized its iframe, and so its
// viewport. What a document of another origin did shows at the next frame.
func (r *Runtime) layOutAround() {
	outer := r.host.Kin.around(r)
	if outer == nil {
		return
	}

	outer.fresh()
	outer.layout()
}

// view is the size of the page's viewport.
func (r *Runtime) view() geom.Vec2 {
	var size geom.Vec2
	if r.host.Viewport != nil {
		size.X, size.Y = r.host.Viewport()
	}

	return size
}

// layout has ui style and lay the page out in its viewport, in the px
// of the page as ui does before it draws: its zoom is in neither. The
// fonts and the pictures are the last frame's, so a script measures the
// page as it shows; a sheet an @import names is taken once it came, since
// a browser runs no script before it.
func (r *Runtime) layout() {
	r.writeFonts()
	r.layOutAround()

	size := r.view()
	if r.doc.SheetsLoading() > 0 {
		r.doc.Layout(size)
		return
	}
	r.doc.Measure(size)
}

// The names of the two sides of a box.
const (
	widthName  = "width"
	heightName = "height"
)

// sideOf is the side of n's box that the property name sizes, "" for
// none: an inline size is the width of a box whose text is horizontal,
// and the height of one whose text is vertical.
func (r *Runtime) sideOf(n *ui.Node, name string) string {
	switch name {
	case widthName, heightName:
		return name
	case "inline-size", "block-size":
	default:
		return ""
	}

	mode, _ := css.ComputedValue(r.doc, n, "writing-mode")
	horizontal := mode == "" || mode == "horizontal-tb"
	if horizontal == (name == "inline-size") {
		return widthName
	}

	return heightName
}

// used is the width or the height of an element as it is laid out, in
// px: its content's, or its border box's when that is what it sizes.
func (r *Runtime) used(n *ui.Node, name string) (string, bool) {
	boxes, laid := r.doc.BoxesOf(n)
	if !laid {
		return "", false
	}
	of := boxes.Content
	if sizing, _ := css.ComputedValue(r.doc, n, "box-sizing"); sizing == "border-box" {
		of = boxes.Border
	}
	size := of.W
	if name == heightName {
		size = of.H
	}
	return strconv.FormatFloat(float64(size/r.doc.Zoom()), 'f', -1, 32) + "px", true
}

// computedStyle is every property of an element's computed style, a
// name and a value each, null for an element ui has not styled.
func (r *Runtime) computedStyle(n *ui.Node, _ arguments) (any, error) {
	r.fresh()
	r.reflow(n)
	all := css.ComputedStyle(r.doc, n)
	if len(all) == 0 {
		return nothing()
	}
	out := make([][2]string, len(all))
	own, inherited := r.fontSizes(n, ""), r.fontSizes(n, "font-size")
	for i, p := range all {
		fonts := own
		if p.Name == "font-size" {
			fonts = inherited
		}
		out[i] = [2]string{p.Name, resolved(p.Name, p.Value, fonts)}
	}
	return out, nil
}

// fontSizes are what em and rem stand for in n's property name: the
// font size of n, of its parent for font-size itself, and of the root.
func (r *Runtime) fontSizes(n *ui.Node, name string) fontSizes {
	px := func(n *ui.Node) float64 {
		if n == nil {
			return 0
		}
		size, _ := css.ComputedValue(r.doc, n, "font-size")
		v, _ := strconv.ParseFloat(strings.TrimSuffix(size, "px"), 64)
		return v
	}
	of := n
	if name == "font-size" {
		of = n.Parent()
	}

	return fontSizes{
		em:  func() float64 { return px(of) },
		rem: func() float64 { return px(r.doc.HTML()) },
	}
}

var hexToken = regexp.MustCompile(`#[0-9a-fA-F]+`)

// resolved is a computed value as a browser's getComputedStyle writes
// it: its math functions worked out and each colour given in
// hexadecimal as rgb() or rgba(), but a custom property's, which stays
// as written.
func resolved(name, value string, fonts fontSizes) string {
	if strings.HasPrefix(name, "--") {
		return value
	}
	value = worked(name, value, fonts)

	return rgbColours(value)
}

// rgbColours is value with each hex colour in it, alone, in a list, in a
// shorthand or in a function, written as rgb() or rgba(): a # in a url()
// or a string is no colour, and stays.
func rgbColours(value string) string {
	var out strings.Builder
	last := 0
	for _, at := range hexToken.FindAllStringIndex(value, -1) {
		start, end := at[0], at[1]
		if !isHexColour(value, start, end) {
			continue
		}
		out.WriteString(value[last:start])
		out.WriteString(rgbOf(value[start+1 : end]))
		last = end
	}
	out.WriteString(value[last:])

	return out.String()
}

// isHexColour reports value[start:end], a # and hex digits, a colour of
// its own: three, four, six or eight digits, between the value's start
// or end, a space, a comma, a slash or a parenthesis, and not a url()'s.
func isHexColour(value string, start, end int) bool {
	digits := end - start - 1
	if digits != 3 && digits != 4 && digits != 6 && digits != 8 {
		return false
	}
	if start > 0 && !strings.ContainsRune(" \t\n,/(", rune(value[start-1])) {
		return false
	}
	if end < len(value) && !strings.ContainsRune(" \t\n,/)", rune(value[end])) {
		return false
	}
	before := strings.ToLower(value[:start])

	return !strings.HasSuffix(before, "url(")
}

// rgbOf writes the hex digits of a colour as rgb(), or rgba() when they
// give an alpha below 255.
func rgbOf(digits string) string {
	if len(digits) <= 4 {
		var wide strings.Builder
		for _, c := range digits {
			wide.WriteRune(c)
			wide.WriteRune(c)
		}
		digits = wide.String()
	}
	channel := func(at int) int {
		n, _ := strconv.ParseUint(digits[at:at+2], 16, 8)
		return int(n)
	}
	rgb := strconv.Itoa(channel(0)) + ", " + strconv.Itoa(channel(2)) + ", " + strconv.Itoa(channel(4))
	if len(digits) == 6 || channel(6) == 255 {
		return "rgb(" + rgb + ")"
	}
	alpha := float64(channel(6)) / 255

	return "rgba(" + rgb + ", " + strconv.FormatFloat(alpha, 'g', 3, 64) + ")"
}

// registerProperty answers CSS.registerProperty(definition) with the
// definition's name, syntax, inherits and initial value: a name already
// registered is an InvalidModificationError, a definition ui refuses a
// SyntaxError.
func (r *Runtime) registerProperty(a arguments) (any, error) {
	def := css.PropertyDefinition{
		Name:     a.text(0),
		Syntax:   a.text(1),
		Inherits: a.flag(2),
		Initial:  a.text(3),
	}

	taken := slices.ContainsFunc(css.RegisteredProperties(r.doc), func(d css.PropertyDefinition) bool {
		return d.Name == def.Name
	})
	if taken {
		return nil, errors.New("InvalidModificationError: " + def.Name + " is already registered")
	}
	if err := css.RegisterProperty(r.doc, def); err != nil {
		return nil, errors.New("SyntaxError: " + err.Error())
	}

	return nothing()
}

// supports answers CSS.supports(property, value): whether ui keeps the
// declaration of a sheet written for browsers.
func supports(a arguments) (any, error) {
	_, ok := declaration(a.text(0), a.text(1))

	return ok, nil
}

// declaration is the property declared with the value, as a style
// attribute declares it; false when the property does not take it.
func declaration(property, value string) (css.Declaration, bool) {
	decls, warns := css.ParseInline(property+": "+value, css.Browser())
	if len(decls) != 1 || len(warns) != 0 || decls[0].Important() {
		return css.Declaration{}, false
	}

	return decls[0], true
}

// declare is a declaration as el.style keeps it: its value serialized
// and the longhands it sets, each a name and its value; null when the
// property does not take the value.
func declare(a arguments) (any, error) {
	declared, ok := declaration(a.text(0), a.text(1))
	if !ok {
		return nothing()
	}
	longhands := []any{}
	for _, longhand := range css.DeclaredLonghands(declared) {
		pair := []any{longhand.Name, longhand.Value}
		longhands = append(longhands, pair)
	}

	return []any{css.SpecifiedOf(declared), longhands}, nil
}

// longhandsOf are the longhands a shorthand sets; null for a longhand.
func longhandsOf(a arguments) (any, error) {
	names := css.LonghandsOf(a.text(0))
	if names == nil {
		return nothing()
	}
	out := make([]any, 0, len(names))
	for _, name := range names {
		out = append(out, name)
	}

	return out, nil
}

// shorthandOf is a shorthand written from its longhands' values, in
// longhandsOf's order; "" where they make none.
func shorthandOf(a arguments) (any, error) {
	given, _ := a[1].([]any)
	values := make([]string, 0, len(given))
	for _, v := range given {
		text, _ := v.(string)
		values = append(values, text)
	}

	return css.ShorthandOf(a.text(0), values), nil
}

// supportsWhen answers CSS.supports(condition), as an @supports rule
// of a sheet written for browsers would: the condition as written, or
// else in parentheses, as a declaration is written alone.
func supportsWhen(a arguments) (any, error) {
	condition := strings.TrimSpace(a.text(0))
	if supportsHolds(condition) {
		return true, nil
	}

	return supportsHolds("(" + condition + ")"), nil
}

// supportsHolds is whether an @supports rule of the condition applies.
func supportsHolds(condition string) bool {
	if !strings.Contains(condition, "(") {
		return false
	}
	sheet, _ := css.Parse("", "@supports "+condition+" { a { color: red } }", css.Browser())

	return len(sheet.Rules) == 1
}
