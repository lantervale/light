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

// numbers are the numbers scripts know nodes by: a text node's is
// negative, any other's positive, a CDATA section's among them. The
// documents of a kin share theirs, so a node has one number for all of
// them, and keeps says which of them keeps each numbered node: the one
// whose tree, or whose nodes out of any tree, it is among.
type numbers struct {
	nodes map[int]*webdom.Node
	ids   map[*webdom.Node]int
	last  int
	keeps map[*webdom.Node]*Runtime
}

func newNumbers() *numbers {
	return &numbers{nodes: map[int]*webdom.Node{}, ids: map[*webdom.Node]int{}, keeps: map[*webdom.Node]*Runtime{}}
}

// handles are the nodes of a page as its scripts know them.
type handles struct {
	*numbers
	made int
	// docs are the documents the page's scripts made, and owners the
	// document of each node that is not the page's (documents.go).
	docs   map[*webdom.Node]*made
	owners map[*webdom.Node]*webdom.Node
	// prefixes are the prefixes scripts gave the elements they made.
	prefixes map[*webdom.Node]string
}

func newHandles(shared *numbers) handles {
	if shared == nil {
		shared = newNumbers()
	}
	return handles{numbers: shared, docs: map[*webdom.Node]*made{}, owners: map[*webdom.Node]*webdom.Node{},
		prefixes: map[*webdom.Node]string{}}
}

// ref is the number of n, 0 for none: a new one the first time, of a
// node r then keeps.
func (r *Runtime) ref(n *webdom.Node) int {
	if n == nil {
		return 0
	}
	if id, known := r.ids[n]; known {
		return id
	}
	r.last++
	id := r.last
	if webdom.KindOf(n) == webdom.KindText {
		id = -id
	}
	r.nodes[id], r.ids[n], r.keeps[n] = n, id, r
	return id
}

func (r *Runtime) refs(nodes []*webdom.Node) []int {
	out := make([]int, len(nodes))
	for i, n := range nodes {
		out[i] = r.ref(n)
	}
	return out
}

// release forgets the number of a node no script holds any more.
func (h *handles) release(id int) {
	if n, known := h.nodes[id]; known {
		delete(h.nodes, id)
		delete(h.ids, n)
		delete(h.keeps, n)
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

// on is an operation on what ui has of the node its first argument
// names: its element, and for a node ui shows nothing of one that is
// nowhere, which has no box, no value and no state.
func (r *Runtime) on(do func(n *ui.Node, a arguments) (any, error)) op {
	return r.of(func(n *webdom.Node, a arguments) (any, error) { return do(r.shown(n), a) })
}

// shown is what ui has of n, an element that is nowhere for none, as
// for every node of a document a script made: ui makes nothing of
// those, so nothing of them is fetched.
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

// nodeOf is the node of the tree u shows, its nearest ancestor's that
// shows one for an element ui made itself, nil for none.
func (r *Runtime) nodeOf(u *ui.Node) *webdom.Node {
	for ; u != nil; u = u.Parent() {
		if n := r.tree.Of(u); n != nil {
			return n
		}
	}
	return nil
}

// refOf is the number of the node u shows, 0 for none.
func (r *Runtime) refOf(u *ui.Node) int { return r.ref(r.nodeOf(u)) }

// nothing is what an operation with nothing to say answers: null.
func nothing() (any, error) {
	return nil, nil //nolint:nilnil // null is an answer
}
