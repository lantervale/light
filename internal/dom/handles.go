package dom

import (
	"errors"
	"fmt"

	emberhtml "github.com/lantervale/ember/html"
	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/webdom"
)

// The names of elements, attributes and events light treats apart.
const (
	input   = "input"
	button  = "button"
	selects = "select"
	style   = "style"
	checked = "checked"
	submit  = "submit"
	opened  = "open"
)

// numbers are the numbers scripts know nodes by.
// The documents of a kin share theirs, so a node has one number for all of
// them.
type numbers struct {
	nodes map[int]*webdom.Node
	last  int
}

func newNumbers() *numbers {
	return &numbers{nodes: map[int]*webdom.Node{}}
}

// handles are the nodes of a page as its scripts know them.
type handles struct {
	*numbers
	// lingering are the documents scripts made and let go of that stay for a
	// node of theirs a script holds (forgetLingering).
	lingering map[*webdom.Node]bool
	// apart are the trees out of the page at the last sweep, by their top,
	// each with the number of a node of it (held, mateOf).
	apart map[*webdom.Node]int
	made  int
	// weighed is how many nodes there were as r last told its engine of them (weigh).
	weighed int
}

func newHandles(shared *numbers) handles {
	if shared == nil {
		shared = newNumbers()
	}
	return handles{numbers: shared, lingering: map[*webdom.Node]bool{}}
}

// ref is the number of n, 0 for none: a new one the first time, of a
// node r then keeps.
func (r *Runtime) ref(n *webdom.Node) int {
	if n == nil {
		return 0
	}
	if id := r.number(n); id != 0 {
		return id
	}
	r.last++
	id := r.last
	if webdom.KindOf(n) == webdom.KindText {
		id = -id
	}
	r.nodes[id] = n
	r.note(n, func(k *nodeRecord) { k.number, k.keeper = id, r })
	return id
}

func (r *Runtime) refs(nodes []*webdom.Node) []int {
	out := make([]int, len(nodes))
	for i, n := range nodes {
		out[i] = r.ref(n)
	}
	return out
}

// number is the number of n, 0 for a node no script holds.
func (h *handles) number(n *webdom.Node) int {
	if known := recordOn(n); known != nil {
		return known.number
	}
	return 0
}

// release forgets the number of a node no script holds any more.
func (r *Runtime) release(id int) {
	if n, known := r.nodes[id]; known {
		delete(r.nodes, id)
		r.note(n, func(k *nodeRecord) { k.number = 0 })
	}
}

var errNoNode = errors.New("light: a script named a node the page does not have")

// arguments are what a script gave an operation.
type arguments []any

func (a arguments) text(i int) string {
	if i >= len(a) {
		return ""
	}
	switch v := a[i].(type) {
	case string:
		return v
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

func (a arguments) number(i int) float64 {
	if i >= len(a) {
		return 0
	}
	n, _ := a[i].(float64)
	return n
}

func (a arguments) flag(i int) bool {
	if i >= len(a) {
		return false
	}
	on, _ := a[i].(bool)
	return on
}

// node is the node a script named by its number.
func (r *Runtime) node(a arguments, i int) (*webdom.Node, error) {
	n := r.nodes[int(a.number(i))]
	if n == nil {
		return nil, errNoNode
	}
	return n, nil
}

// op is one operation scripts ask of light.
type op func(a arguments) (any, error)

// of is an operation on the node of the tree its first argument names.
func (r *Runtime) of(do func(n *webdom.Node, a arguments) (any, error)) op {
	return func(a arguments) (any, error) {
		n, err := r.node(a, 0)
		if err != nil {
			return nil, err
		}
		if kept := r.keeper(n); kept != r {
			return kept.askedByKin(r.asked, a)
		}
		return do(n, a)
	}
}

// on is an operation on the node its first argument names, as ui shows it: for one
// that never shows, an element that is nowhere, which has no box, no value and no state.
func (r *Runtime) on(do func(n *ui.Node, a arguments) (any, error)) op {
	return r.of(func(n *webdom.Node, a arguments) (any, error) { return do(r.shown(n), a) })
}

// shown is n where the page shows it, and an element that is nowhere for every node of
// a document a script made: those never show, so nothing of them is fetched.
func (r *Runtime) shown(n *webdom.Node) *ui.Node {
	if r.home(n) != nil {
		return emberhtml.Div()
	}
	if u := r.tree.Make(n); u != nil {
		return u
	}
	if u := r.tree.Node(n); u != nil {
		return u
	}
	return emberhtml.Div()
}

// nodeOf is u, or for what ui draws itself the nearest ancestor that is of the page,
// nil for none.
func (r *Runtime) nodeOf(u *ui.Node) *webdom.Node {
	for ; u != nil; u = u.Parent() {
		if isOfThePage(u) && !r.standsIn(u) {
			return u
		}
	}

	return nil
}

// standsIn reports whether u is the html or the body that ui has of its own for a page
// without one: they are in no page.
func (r *Runtime) standsIn(u *ui.Node) bool {
	return webdom.Parent(u) == nil && (u == r.doc.HTML() || u == r.doc.Body())
}

// isOfThePage reports whether u is among what its parent holds, as those are not that ui
// draws itself, the handles of a selection.
func isOfThePage(u *ui.Node) bool {
	parent := webdom.Parent(u)

	return parent == nil || webdom.FirstChild(parent) == u || webdom.PreviousSibling(u) != nil
}

// refOf is the number of the node u shows, 0 for none.
func (r *Runtime) refOf(u *ui.Node) int { return r.ref(r.nodeOf(u)) }

// nothing is what an operation with nothing to say answers: null.
func nothing() (any, error) {
	return nil, nil //nolint:nilnil // null is an answer
}
