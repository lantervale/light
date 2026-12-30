package dom

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// The names scripts know the nodes that are no element by.
const (
	fragmentTag = "#document-fragment"
	textTag     = "#text"
	commentTag  = "#comment"
	doctypeTag  = "#doctype"
	documentTag = "#document"
	cdataTag    = "#cdata-section"
)

// Scripts read and change the nodes the page is shown from (web.Tree): every
// element, text and comment of them, drawn or not.

// element is the first child of n that is the element of HTML of that name, any
// for "", nil for none.
func element(n *webdom.Node, name string) *webdom.Node {
	if n == nil {
		return nil
	}
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if ofHTML(c) && (name == "" || webdom.TagName(c) == name) {
			return c
		}
	}
	return nil
}

// top is the page's html element, nil for a page left without one.
func (r *Runtime) top() *webdom.Node { return element(r.tree.Root(), "") }

func (r *Runtime) head() *webdom.Node { return element(r.top(), webdom.Head) }

func (r *Runtime) body() *webdom.Node { return element(r.top(), webdom.Body) }

// kids are the children of n, its elements only when asked.
func kids(n *webdom.Node, elements bool) []*webdom.Node {
	var out []*webdom.Node
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if !elements || webdom.KindOf(c) == webdom.KindElement {
			out = append(out, c)
		}
	}
	return out
}

// walk visits the nodes under root in document order, root left out,
// until visit says to stop.
func walk(root *webdom.Node, visit func(*webdom.Node) bool) bool {
	for c := webdom.FirstChild(root); c != nil; c = webdom.NextSibling(c) {
		if !visit(c) || !walk(c, visit) {
			return false
		}
	}
	return true
}

// within reports whether n is root or under it.
func within(root, n *webdom.Node) bool {
	for ; n != nil; n = webdom.Parent(n) {
		if n == root {
			return true
		}
	}
	return false
}

// inside reports whether u is root or under it.
func inside(root, u *ui.Node) bool {
	for ; u != nil; u = u.Parent() {
		if u == root {
			return true
		}
	}
	return false
}

// connected reports whether what u shows is in the page.
func (r *Runtime) connected(u *ui.Node) bool {
	n := u
	return n != nil && r.tree.Connected(n)
}

// tagOf is the name the page gave u's element.
func (r *Runtime) tagOf(u *ui.Node) string { return webdom.TagName(u) }

// nameOf is the name scripts know n by: an element's tag, after its
// namespace when it is not HTML's ("svg:path"), in braces when it is
// neither SVG's nor MathML's ("{urn:x}item", "{}item" for none), and
// after a colon for one of HTML whose own name has one (":a:b"). A
// processing instruction's is its target after a question mark, and a
// document a script made says whether createDocument made it, which
// makes it an XMLDocument.
func (r *Runtime) nameOf(n *webdom.Node) string {
	switch webdom.KindOf(n) { //nolint:exhaustive // the tree has no other
	case webdom.KindText:
		return textTag
	case webdom.KindCDATA:
		return cdataTag
	case webdom.KindComment:
		return commentTag
	case webdom.KindInstruction:
		return "?" + webdom.TagName(n)
	case webdom.KindDoctype:
		return doctypeTag
	case webdom.KindDocument:
		switch d := r.documentOf(n); {
		case n == r.tree.Root():
			return documentTag
		case d != nil && d.created:
			return documentTag + ":xml"
		case d != nil:
			return documentTag + ":html"
		}
		return fragmentTag
	}
	name := webdom.TagName(n)
	switch space := webdom.NamespaceOf(n); space {
	case webdom.NamespaceHTML:
		if strings.Contains(name, ":") {
			return ":" + name
		}
		return name
	case webdom.NamespaceSVG, webdom.NamespaceMathML:
		return spaceName(n) + ":" + name
	default:
		return "{" + space + "}" + name
	}
}

func (r *Runtime) document(arguments) (any, error) {
	return []int{r.ref(r.top()), r.ref(r.head()), r.ref(r.body())}, nil
}

// top level are the children of the document: the doctype, the html
// element and the comments around them.
func (r *Runtime) topLevel(arguments) (any, error) { return r.refs(kids(r.tree.Root(), false)), nil }

// tag is the name scripts make the object of n by, after a space when n
// is of a document a script made. Before it stands "~12 " when the node of
// that number is a mate of n's.
func (r *Runtime) tag(n *webdom.Node, _ arguments) (any, error) {
	name := r.nameOf(n)
	if r.ownerOf(n) != nil {
		name = " " + name
	}
	if mate := r.mateOf(n); mate != 0 {
		name = "~" + strconv.Itoa(mate) + " " + name
	}

	return name, nil
}

// mateOf is the number of a node whose object holds those of the tree n is
// in, one out of the page as the last sweep found it; 0 for none.
func (r *Runtime) mateOf(n *webdom.Node) int {
	if len(r.apart) == 0 {
		return 0
	}

	return r.apart[r.outermost(n)]
}

// parent is the number of n's parent, 0 for none, and "document" for a
// child of the document.
func (r *Runtime) parent(n *webdom.Node, _ arguments) (any, error) {
	if webdom.Parent(n) != nil && webdom.Parent(n) == r.tree.Root() {
		return r.pageOr(nil, "document"), nil
	}
	return r.ref(webdom.Parent(n)), nil
}

func (r *Runtime) children(n *webdom.Node, a arguments) (any, error) {
	return r.refs(kids(n, a.flag(1))), nil
}

// child is the first child of n, or its last when asked for -1.
func (r *Runtime) child(n *webdom.Node, a arguments) (any, error) {
	c, step := webdom.FirstChild(n), webdom.NextSibling
	if a.number(1) < 0 {
		c, step = webdom.LastChild(n), webdom.PreviousSibling
	}
	for ; c != nil; c = step(c) {
		if !a.flag(2) || webdom.KindOf(c) == webdom.KindElement {
			return r.ref(c), nil
		}
	}
	return 0, nil
}

// holdsAny reports whether n has a child, and elementCount says how many of them are elements.
// Neither numbers one: a number no script has an object for is never let go of, nor is the tree
// it is in.
func (r *Runtime) holdsAny(n *webdom.Node, _ arguments) (any, error) {
	return webdom.FirstChild(n) != nil, nil
}

func (r *Runtime) elementCount(n *webdom.Node, _ arguments) (any, error) {
	return len(kids(n, true)), nil
}

// sibling is the node after n among its parent's, before it for -1.
func (r *Runtime) sibling(n *webdom.Node, a arguments) (any, error) {
	step := webdom.NextSibling
	if a.number(1) < 0 {
		step = webdom.PreviousSibling
	}
	for c := step(n); c != nil; c = step(c) {
		if !a.flag(2) || webdom.KindOf(c) == webdom.KindElement {
			return r.ref(c), nil
		}
	}
	return 0, nil
}

// isConnected reports whether n is in a document: the page, or one a
// script made.
func (r *Runtime) isConnected(n *webdom.Node, _ arguments) (any, error) {
	return r.tree.Connected(n) || r.documentOf(lineage(n)[0]) != nil, nil
}

func (r *Runtime) contains(n *webdom.Node, a arguments) (any, error) {
	other, err := r.node(a, 1)
	if err != nil {
		return false, nil //nolint:nilerr // a node light does not know is in nothing
	}
	return within(n, other), nil
}

// above is the last number given to a node, then the numbers scripts know
// n and the nodes above it by.
func (r *Runtime) above(n *webdom.Node, _ arguments) (any, error) {
	known := []int{r.last}
	for ; n != nil; n = webdom.Parent(n) {
		if id := r.number(n); id != 0 {
			known = append(known, id)
		}
	}

	return known, nil
}

// placing is, for a node a script is to put in another, whether it
// holds that other and whether it has a parent: what an insertion asks
// before it moves anything, in one call.
func (r *Runtime) placing(n *webdom.Node, a arguments) (any, error) {
	into, _ := r.node(a, 1) // nil for a node light does not know, which is in nothing
	holds := false
	for up := into; up != nil && !holds; up = r.outOf(up) {
		holds = up == n
	}
	placed := webdom.Parent(n) != nil

	return []any{holds, placed}, nil
}

// outOf is the node n is in, for what a template holds the template: a node put
// in what it holds itself would be in no tree at all.
func (r *Runtime) outOf(n *webdom.Node) *webdom.Node {
	if parent := webdom.Parent(n); parent != nil {
		return parent
	}

	return r.keeper(n).tree.TemplateOf(n)
}

// The bits compareDocumentPosition answers with.
const (
	disconnected = 1
	preceding    = 2
	following    = 4
	containing   = 8
	containedBy  = 16
	// apart is what two nodes of different trees are: which is first
	// is the engine's to say, the same way each time.
	apart = disconnected | 32
)

// compare says where the second node is from the first.
func (r *Runtime) compare(n *webdom.Node, a arguments) (any, error) {
	other, err := r.node(a, 1)
	if err != nil {
		return apart | preceding, nil //nolint:nilerr // a node light does not know is nowhere
	}
	switch {
	case within(other, n):
		return containing | preceding, nil
	case within(n, other):
		return containedBy | following, nil
	}
	mine, theirs := lineage(n), lineage(other)
	if mine[0] != theirs[0] {
		if r.number(n) < r.number(other) {
			return apart | following, nil
		}
		return apart | preceding, nil
	}
	at := 0
	for mine[at] == theirs[at] {
		at++
	}
	for c := webdom.NextSibling(mine[at]); c != nil; c = webdom.NextSibling(c) {
		if c == theirs[at] {
			return following, nil
		}
	}
	return preceding, nil
}

// lineage is n and what it is in, from the outermost.
func lineage(n *webdom.Node) []*webdom.Node {
	var up []*webdom.Node
	for ; n != nil; n = webdom.Parent(n) {
		up = append(up, n)
	}
	for i, j := 0, len(up)-1; i < j; i, j = i+1, j-1 {
		up[i], up[j] = up[j], up[i]
	}
	return up
}

// spaceName is what the page's own script calls the namespace of n: "" for
// HTML's, "svg", "math", "-" for none, and another's address.
func spaceName(n *webdom.Node) string {
	switch space := webdom.NamespaceOf(n); space {
	case webdom.NamespaceHTML:
		return ""
	case webdom.NamespaceSVG:
		return "svg"
	case webdom.NamespaceMathML:
		return "math"
	case "":
		return "-"
	default:
		return space
	}
}

var errTooManyNodes = fmt.Errorf("light: the page's scripts made more than %d nodes", maxNodes)

// create is a new element of a tag, in a namespace when one is named,
// or a fragment.
func (r *Runtime) create(a arguments) (any, error) {
	if r.made++; r.made > maxNodes {
		return nil, errTooManyNodes
	}
	tag := a.text(0)
	if tag == fragmentTag {
		return r.own(webdom.NewOfKind(webdom.KindDocument, "", ""), a, 2), nil
	}
	n := r.tree.Element(tag, a.text(1))
	if isScript(n) {
		r.force(n, true)
	}
	webdom.SetPrefix(n, a.text(3))
	return r.own(n, a, 2), nil
}

// createNamed makes an element as create does, and answers its number
// and its name as tag does, "12 span": what wraps it asks nothing more.
func (r *Runtime) createNamed(a arguments) (any, error) {
	made, err := r.create(a)
	ref, is := made.(int)
	if err != nil || !is {
		return made, err
	}
	return strconv.Itoa(ref) + " " + r.nameOf(r.nodes[ref]), nil
}

func (r *Runtime) createText(a arguments) (any, error) {
	if r.made++; r.made > maxNodes {
		return nil, errTooManyNodes
	}
	return r.own(webdom.NewOfKind(webdom.KindText, "", a.text(0)), a, 1), nil
}

func (r *Runtime) createComment(a arguments) (any, error) {
	if r.made++; r.made > maxNodes {
		return nil, errTooManyNodes
	}
	return r.own(webdom.NewOfKind(webdom.KindComment, "", a.text(0)), a, 1), nil
}

// insert puts the second node in the first before the third, at its
// end for none: a node of another document becomes one of the first's.
// A script that enters the page with it runs. It answers with what of
// it the page script has to see to: the iframes of no document, and
// where the last argument says so the open details with a name; nil for
// none.
func (r *Runtime) insert(parent *webdom.Node, a arguments) (any, error) {
	child, err := r.node(a, 1)
	if err != nil {
		return nil, err
	}
	before := r.nodes[int(a.number(2))]
	switch {
	case before != nil && webdom.Parent(before) != parent:
		//nolint:staticcheck // a DOMException's message, as Chrome words it
		return nil, errors.New("NotFoundError: The node before which the new node is to be inserted is not a child " +
			"of this node.")
	case within(child, parent):
		//nolint:revive,staticcheck // a DOMException's message, as Chrome words it
		return nil, errors.New("HierarchyRequestError: The new child element contains the parent.")
	}
	cameApart := r.keeper(child) != r || r.elsewhere(child)
	r.receive(child)
	if to := r.home(parent); to != r.home(child) {
		r.adopt(child, to)
	}
	r.note(child, func(k *nodeRecord) { k.loose = false })
	if moved := a.flag(3); moved {
		r.settle(r.tree.Move(parent, child, before))
		r.prepare(parent)

		return nothing()
	}
	r.settle(r.tree.Insert(parent, child, before))
	if cameApart || r.tree.Connected(parent) {
		r.watchNew(child)
	}
	r.prepare(parent)

	found := r.emptyFrames(child)
	if grouped := a.flag(4); grouped {
		found = append(found, r.openOfAName(child)...)
	}
	if found == nil {
		return nothing()
	}

	return found, nil
}

// openOfAName are the details in n, itself among them, that are open and have a name.
func (r *Runtime) openOfAName(n *webdom.Node) []any {
	var open []any
	visit := func(c *webdom.Node) bool {
		if webdom.IsHTML(c, "details") && has(c, opened) && has(c, "name") {
			open = append(open, r.ref(c))
		}

		return true
	}
	visit(n)
	walk(n, visit)

	return open
}

// settle prepares the scripts among what entered the page.
func (r *Runtime) settle(entered []*webdom.Node) {
	for _, n := range entered {
		r.prepare(n)
		r.watchImagesIn(n)
	}
}

func (r *Runtime) remove(n *webdom.Node, _ arguments) (any, error) {
	r.takeOut(n)
	return nothing()
}

func (r *Runtime) clone(n *webdom.Node, a arguments) (any, error) {
	if r.made++; r.made > maxNodes {
		return nil, errTooManyNodes
	}
	c := r.copyOf(n, a.flag(1))
	if d := r.home(n); d != nil {
		r.adopt(c, d)
	}
	if r.templated(n) {
		r.loosen(c)
	}
	r.watchNew(c)

	return r.ref(c), nil
}

// copyOf is a copy of n, of what it holds too when deep.
func (r *Runtime) copyOf(n *webdom.Node, deep bool) *webdom.Node {
	c := webdom.CopyOf(n)
	if webdom.IsHTML(n, webdom.Template) {
		r.tree.GiveContent(c)
	}
	if about(n).ran {
		r.neverRuns(c)
	}
	r.tickCopy(n, c)
	if about(n).undecided {
		r.note(c, func(k *nodeRecord) { k.undecided = true })
		r.showIndeterminate(c)
	}
	if _, async := attribute(c, "async"); isScript(c) && !async {
		r.force(c, true)
	}
	if !deep {
		return c
	}
	for child := webdom.FirstChild(n); child != nil; child = webdom.NextSibling(child) {
		webdom.Append(c, r.copyOf(child, true))
	}
	if from, to := r.tree.Content(n), r.tree.Content(c); from != nil && to != nil {
		for child := webdom.FirstChild(from); child != nil; child = webdom.NextSibling(child) {
			webdom.Append(to, r.copyOf(child, true))
		}
	}
	return c
}

// content is what a template holds, as a fragment.
func (r *Runtime) content(n *webdom.Node, _ arguments) (any, error) {
	return r.ref(r.tree.Content(n)), nil
}

// textOf is the text of n: its own, or that of the text nodes under it.
func textOf(n *webdom.Node) string {
	switch {
	case worded(n):
		return webdom.Text(n)
	case webdom.KindOf(n) == webdom.KindDoctype:
		return webdom.TagName(n)
	case onlyText(n) != nil:
		return webdom.Text(onlyText(n))
	}
	var text strings.Builder
	walk(n, func(c *webdom.Node) bool {
		if webdom.IsText(c) {
			text.WriteString(webdom.Text(c))
		}
		return true
	})
	return text.String()
}

// worded reports whether n has a text of its own: a text, a comment, or one of
// their kin, a CDATA section or a processing instruction.
func worded(n *webdom.Node) bool {
	switch webdom.KindOf(n) { //nolint:exhaustive // the others have none
	case webdom.KindText, webdom.KindCDATA, webdom.KindComment, webdom.KindInstruction:
		return true
	}
	return false
}

// onlyText is the text n holds and nothing beside it, nil when it holds
// anything else, or nothing.
func onlyText(n *webdom.Node) *webdom.Node {
	first := webdom.FirstChild(n)
	if first == nil || first != webdom.LastChild(n) || !webdom.IsText(first) {
		return nil
	}
	return first
}

func (r *Runtime) text(n *webdom.Node, _ arguments) (any, error) { return textOf(n), nil }

func (r *Runtime) setText(n *webdom.Node, a arguments) (any, error) {
	text, only := a.text(1), onlyText(n)
	switch {
	case worded(n):
		r.tree.SetData(n, text)
	case text != "" && only != nil && r.number(only) == 0:
		r.tree.SetData(only, text)
	default:
		r.empty(n)
		if text != "" {
			r.tree.Insert(n, webdom.NewOfKind(webdom.KindText, "", text), nil)
		}
	}
	r.prepare(n)
	return nothing()
}

// empty takes out what n holds, and lets go of what no script holds.
func (r *Runtime) empty(n *webdom.Node) {
	for c := webdom.LastChild(n); c != nil; c = webdom.LastChild(n) {
		r.takeOut(c)
		r.forget(c)
	}
}

func (r *Runtime) setHTML(n *webdom.Node, a arguments) (any, error) {
	into := n
	if content := r.tree.Content(n); content != nil {
		into = content
	}
	made, err := r.markupIn(a.text(1), n)
	if err != nil {
		return nil, err
	}
	r.empty(into)
	for _, c := range made {
		r.tree.Insert(into, c, nil)
		r.watchImagesIn(c)
	}
	r.prepare(n)
	return nothing()
}

// fragment is markup read as the children of an element of a tag, or
// as what the node a script names holds.
func (r *Runtime) fragment(a arguments) (any, error) {
	if within := r.nodes[int(a.number(2))]; within != nil {
		made, err := r.markupIn(a.text(0), within)
		return r.refs(made), err
	}
	return r.refs(r.markup(a.text(0), webdom.Within{Name: a.text(1)})), nil
}

// markup is markup read as the children of an element. Its scripts never
// run, as a browser has it.
func (r *Runtime) markup(text string, within webdom.Within) []*webdom.Node {
	made := r.tree.Fragment(text, within)
	never := func(c *webdom.Node) bool {
		if isScript(c) {
			r.neverRuns(c)
		}
		return true
	}
	for _, n := range made {
		never(n)
		walk(n, never)
	}
	return made
}

// read is a selector read once.
func (r *Runtime) read(selector string) (selectors, error) {
	if parsed, known := r.selectors[selector]; known {
		return parsed, nil
	}
	parsed, err := parseSelectors(selector)
	if err != nil {
		return nil, errors.New("SyntaxError: " + err.Error())
	}
	if len(r.selectors) >= maxSelectors {
		clear(r.selectors)
	}
	r.selectors[selector] = parsed
	return parsed, nil
}

// maxSelectors is how many selectors are kept read.
const maxSelectors = 512

func (r *Runtime) matcher(scope *webdom.Node) matcher {
	return matcher{
		chosen: r.chosenOptions(),
		checked: func(n *webdom.Node) bool {
			if u := r.tree.Node(n); u != nil {
				return r.doc.Checked(u)
			}
			_, on := r.tree.Attr(n, checked)
			return on
		},
		focused: func(n *webdom.Node) bool {
			u := r.tree.Node(n)
			return u != nil && r.doc.Focused(u)
		},
		value: func(n *webdom.Node) string {
			if u := r.tree.Node(n); u != nil && r.takesText(u) {
				return r.doc.Value(u)
			}
			value, _ := r.tree.Attr(n, "value")
			return value
		},
		said:     r.validity,
		target:   r.targeted,
		document: func(n *webdom.Node) bool { return n == r.tree.Root() || r.documentOf(n) != nil },
		xml:      r.xmlOf,
		scope:    scope,
		shown: func(n *webdom.Node, pseudo string) bool {
			if pseudo == modal {
				return slices.Contains(r.modals, n)
			}
			u := r.tree.Node(n)
			if u == nil {
				return false
			}
			if pseudo == r.pointing.pseudo {
				return slices.Contains(r.pointing.nodes, u)
			}
			return shownSelectors()[pseudo].Matches(u)
		},
	}
}

// shownSelectors are ember's selectors of the pseudo-classes it keeps,
// by name.
//
//nolint:gochecknoglobals // read once
var shownSelectors = sync.OnceValue(func() map[string]css.Selector {
	all := map[string]css.Selector{}
	for _, pseudo := range append([]string{opened, "user-valid", "user-invalid"}, shownStates...) {
		parsed, err := css.ParseSelectors(":" + pseudo)
		if err != nil || len(parsed) != 1 {
			panic("ember reads no :" + pseudo)
		}
		all[pseudo] = parsed[0]
	}
	return all
})

// query finds the elements under a node that match a selector, in the
// whole page for no node: the first, all of them, or of all those a script
// may have an object for, and then it numbers none.
func (r *Runtime) query(a arguments) (any, error) {
	root := firstElement(r.tree.Root())
	whole := a.number(0) == 0
	if !whole {
		var err error
		if root, err = r.node(a, 0); err != nil {
			return nil, err
		}
		if kept := r.keeper(root); kept != r {
			return kept.askedByKin(r.asked, a)
		}
	}
	parsed, err := r.read(a.text(1))
	if err != nil {
		return nil, err
	}
	all := a.flag(2)
	var found []*webdom.Node
	if root == nil {
		return r.found(found, all), nil
	}
	m := r.matcher(root)
	if whole && parsed.matches(root, m) {
		found = append(found, root)
	}
	if all || len(found) == 0 {
		walk(root, func(n *webdom.Node) bool {
			if webdom.KindOf(n) == webdom.KindElement && parsed.matches(n, m) {
				found = append(found, n)
			}
			return all || len(found) == 0
		})
	}
	if a.flag(3) {
		return r.numbered(found), nil
	}
	return r.found(found, all), nil
}

// numbered are the numbers of those of nodes that have one.
func (r *Runtime) numbered(nodes []*webdom.Node) []int {
	known := []int{}
	for _, n := range nodes {
		if id := r.number(n); id != 0 {
			known = append(known, id)
		}
	}

	return known
}

// unnumber takes back numbers that light's own script asked for and made no object for.
func (r *Runtime) unnumber(a arguments) (any, error) {
	ids, _ := a[0].([]any)
	for _, id := range ids {
		if number, is := id.(float64); is {
			r.release(int(number))
		}
	}

	return nothing()
}

// found is what a query found: all of it, or the first, 0 for none.
func (r *Runtime) found(found []*webdom.Node, all bool) any {
	switch {
	case all:
		return r.refs(found)
	case len(found) == 0:
		return 0
	}
	return r.ref(found[0])
}

func (r *Runtime) matches(n *webdom.Node, a arguments) (any, error) {
	parsed, err := r.read(a.text(1))
	if err != nil {
		return nil, err
	}
	return parsed.matches(n, r.matcher(n)), nil
}

func (r *Runtime) closest(n *webdom.Node, a arguments) (any, error) {
	parsed, err := r.read(a.text(1))
	if err != nil {
		return nil, err
	}
	m := r.matcher(n)
	for at := n; at != nil; at = webdom.Parent(at) {
		if parsed.matches(at, m) {
			return r.ref(at), nil
		}
	}
	return 0, nil
}

// formOf is the form a field that is in none by its form attribute is of.
func (r *Runtime) formOf(n *webdom.Node, _ arguments) (any, error) {
	return r.ref(dom.FormOf(n)), nil
}

// strayFields reports whether the page has such fields.
func (r *Runtime) strayFields(arguments) (any, error) { return r.tree.Strays(), nil }

func (r *Runtime) byID(a arguments) (any, error) {
	return r.ref(r.tree.ByID(a.text(0))), nil
}

func (r *Runtime) byName(a arguments) (any, error) {
	return r.ref(r.tree.ByName(a.text(0))), nil
}

// base is the address the page's references are read from, nil when it
// is the page's own.
func (r *Runtime) base(arguments) (any, error) {
	at := r.page.Rebased()
	if at == nil {
		return nothing()
	}
	return at.String(), nil
}

// references is the address the page's references are read from.
func (r *Runtime) references() string {
	if at := r.page.Rebased(); at != nil {
		return at.String()
	}
	return r.page.Address
}

// global is what a script's bare name is, in one call: the frame of the
// page of that name, as -1 - its window, else the element of that id,
// 0 for none. The windows are the frame's goroutine's: they are asked
// only for a name the page gives an iframe, since a script may read a
// bare name thousands of times.
func (r *Runtime) global(a arguments) (any, error) {
	name := a.text(0)
	if !r.tree.HasFrame(name) {
		return r.byID(a)
	}

	window := r.windows().Named(OwnWindow, name)
	if window == NoWindow {
		return r.byID(a)
	}
	return -1 - window, nil
}

// held are the numbers of the nodes out of the page, those of a tree
// together and in order, and of those in it. What a template holds is of the tree the
// template is in.
func (r *Runtime) held(arguments) (any, error) {
	detached, attached := map[*webdom.Node][]int{}, []int{}
	for id, n := range r.nodes {
		if r.keeper(n) != r {
			continue
		}
		if top := r.outermost(n); top == r.tree.Root() {
			attached = append(attached, id)
		} else {
			detached[top] = append(detached[top], id)
		}
	}

	trees := make([][]int, 0, len(detached))
	r.apart = make(map[*webdom.Node]int, len(detached))
	for top, ids := range detached {
		slices.Sort(ids)
		trees = append(trees, ids)
		r.apart[top] = ids[0]
	}

	return []any{trees, attached}, nil
}

// outermost is the last node above n, past the templates it is in.
func (r *Runtime) outermost(n *webdom.Node) *webdom.Node {
	for up := r.outOf(n); up != nil; up = r.outOf(n) {
		n = up
	}

	return n
}

// let forgets the nodes no script holds any more, and with them the
// trees out of the page that no script holds a node of.
func (r *Runtime) let(a arguments) (any, error) {
	ids, _ := a[0].([]any)
	tops := map[*webdom.Node]*Runtime{}
	for _, id := range ids {
		number, ok := id.(float64)
		n := r.nodes[int(number)]
		if !ok || n == nil {
			continue
		}
		kept := r.keeper(n)
		r.release(int(number))
		if top := lineage(n)[0]; top != kept.tree.Root() {
			tops[top] = kept
		}
	}
	for top, kept := range outsideTemplates(tops) {
		kept.forget(top)
	}
	documents := map[*Runtime]bool{}
	for _, kept := range tops {
		documents[kept] = true
	}
	for kept := range documents {
		kept.forgetLingering()
	}
	return nothing()
}

// outsideTemplates are the trees of tops that are out of the page, by the
// document that keeps them: what a template holds is of the tree the template is
// in, and stays with it.
func outsideTemplates(tops map[*webdom.Node]*Runtime) map[*webdom.Node]*Runtime {
	outside := map[*webdom.Node]*Runtime{}
	for top, kept := range tops {
		for template := kept.tree.TemplateOf(top); template != nil; template = kept.tree.TemplateOf(top) {
			top = lineage(template)[0]
		}
		if top != kept.tree.Root() {
			outside[top] = kept
		}
	}

	return outside
}

// forget lets go of a tree that is out of the page, unless a script
// holds a node of it: what light hung on its nodes, and whether its
// scripts ran. A document a script made stays as long as a node of it is
// held, wherever that node is: it can be asked for its document.
func (r *Runtime) forget(top *webdom.Node) {
	free := func(n *webdom.Node) bool { return r.number(n) == 0 }
	if !free(top) || !walk(top, free) {
		return
	}
	if made := r.documentOf(top); made != nil && made.nodes > r.ownWithin(top) {
		made.lingered = made.nodes
		r.lingering[top] = true
		return
	}
	drop := func(n *webdom.Node) bool {
		drop(n)
		if content := r.tree.Content(n); content != nil {
			r.forget(content)
		}
		r.tree.Forget(n)
		return true
	}
	drop(top)
	walk(top, drop)
}

// ownWithin counts the nodes of a document that are in it, and that no script
// holds: what its templates hold may be held though the document is not.
func (r *Runtime) ownWithin(document *webdom.Node) int {
	count := 0
	r.each(document, func(n *webdom.Node) {
		if known := about(n); known.owner == document && known.number == 0 {
			count++
		}
	})

	return count
}

// forgetLingering forgets the documents that stayed for a node of theirs alone,
// once fewer nodes are of them than then.
func (r *Runtime) forgetLingering() {
	for document := range r.lingering {
		made := r.documentOf(document)
		if made != nil && made.nodes == made.lingered {
			continue
		}

		delete(r.lingering, document)
		if made != nil {
			r.forget(document)
		}
	}
}
