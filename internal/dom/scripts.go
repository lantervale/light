package dom

import (
	"errors"
	"slices"
	"strings"

	"github.com/lantervale/light/internal/policy"
	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
)

// A script element a script puts in the page, or fills, or gives a src,
// is prepared as the HTML Standard says: one whose text is its own runs
// at once, one with a src once fetched, in the order they were put in
// the page unless it is async, and the page's load waits for them.

// scriptsOf are the dynamic scripts on their way: inOrder those that
// run in the order they were prepared, and waited how many of them and
// of the async ones the page's load waits for.
type scriptsOf struct {
	inOrder []*turn
	waited  int
	// running is the script element whose script runs.
	running *webdom.Node
	// batches counts the insertions under way of more than one node, a
	// fragment's or a move, and pending the script elements to prepare
	// once the outermost ends: a script runs after the whole of what is
	// put in the page with it.
	batches int
	pending []*webdom.Node
}

// errorEvent is what an element hears of a script that did not come, or may not run.
const errorEvent = "error"

// isScript reports whether n is a script element, of HTML or of SVG.
func isScript(n *webdom.Node) bool {
	return n != nil && (webdom.IsHTML(n, webdom.Script) || webdom.IsSVG(n, webdom.Script))
}

// ofHTML reports whether n is an element of HTML.
func ofHTML(n *webdom.Node) bool { return webdom.NamespaceOf(n) == webdom.NamespaceHTML }

// ofSVG reports whether n is an element of SVG.
func ofSVG(n *webdom.Node) bool { return webdom.NamespaceOf(n) == webdom.NamespaceSVG }

// srcOf is the address a script element names: an HTML one's src, an
// SVG one's href.
func srcOf(n *webdom.Node) (string, bool) {
	if ofSVG(n) {
		return attribute(n, "href")
	}
	return attribute(n, "src")
}

// childText is the text of the text nodes n holds, those of its
// children only.
func childText(n *webdom.Node) string {
	var text strings.Builder
	for c := webdom.FirstChild(n); c != nil; c = webdom.NextSibling(c) {
		if webdom.IsText(c) {
			text.WriteString(webdom.Text(c))
		}
	}
	return text.String()
}

// prepare prepares the script element n: nothing for one that ran or
// was about to, one out of the page, one with nothing to run or of a
// type that is no script's.
func (r *Runtime) prepare(n *webdom.Node) {
	if r.closed || !isScript(n) || about(n).ran {
		return
	}
	if r.scripts.batches > 0 {
		if !slices.Contains(r.scripts.pending, n) {
			r.scripts.pending = append(r.scripts.pending, n)
		}
		return
	}
	src, external := srcOf(n)
	text := childText(n)
	if !external && text == "" || !r.tree.Connected(n) {
		return
	}
	kind := web.ScriptKind(n)
	if kind == "" {
		return
	}
	r.neverRuns(n)
	_, fallback := attribute(n, "nomodule")
	if kind == web.ClassicScript && fallback {
		return
	}
	by := r.letBy(n, false)
	_, async := attribute(n, "async")
	ordered := !async && !about(n).forced
	address := ""
	if external {
		if address = r.resolve(src); strings.Trim(src, " \t\n\f\r") == "" || address == "" {
			r.waiting = append(r.waiting, func() { r.fire(n, errorEvent, nil) })
			return
		}
	}
	switch {
	case kind == web.ImportMap && external:
		r.waiting = append(r.waiting, func() { r.fire(n, errorEvent, nil) })
	case !external && r.refuses(text, by):
	case kind == web.ImportMap:
		r.mapImports(text)
	case kind == web.ModuleScript:
		next := r.awaited(ordered)
		r.load(n, r.page.Policy, by, text, address, external, func(e *moduleElement) {
			r.waiting = append(r.waiting, func() {
				r.came(next, func() {
					if r.ours(n) {
						r.execute(e)
					}
				})
			})
		})
	case !external:
		r.asksAs(r.page.Address, by)
		r.run(text, r.page.Address, n)
	case r.refusesAddress(address, r.page.Policy, by):
		r.waiting = append(r.waiting, func() { r.fire(n, errorEvent, nil) })
	default:
		r.fetchAdded(n, address, by, r.awaited(ordered))
	}
}

// fetchAdded asks for the classic script at address, of the element n, and runs it at its turn.
func (r *Runtime) fetchAdded(n *webdom.Node, address string, by policy.Script, next *turn) {
	ran := func(answer Response) bool {
		var refused *policy.RefusedError
		switch {
		case errors.As(answer.Err, &refused):
			r.refused(refused, r.page.Address)
			return false
		case answer.Err != nil || answer.Status < 200 || answer.Status > 299:
			r.say("warn", "A script was not run: "+failure(answer), address)
			return false
		}
		r.asksAs(answer.Address, by)
		r.run(answer.Text, answer.Address, n)

		return true
	}

	asking := Request{Method: methodGet, Address: address, Script: true, Allow: letIn(r.page.Policy, by)}.by(n)
	r.request(asking, func(answer Response) {
		r.came(next, func() {
			if !r.ours(n) {
				return
			}

			heard := errorEvent
			if ran(answer) {
				heard = "load"
			}
			r.fire(n, heard, nil)
		})
	})
}

// neverRuns notes that the script element n ran, or is not to run at all: it
// does not from then on, wherever it is put.
func (r *Runtime) neverRuns(n *webdom.Node) { r.note(n, func(k *nodeRecord) { k.ran = true }) }

// force has the async of the script element n be true while its attribute says
// nothing, as for one a script made, until async is set.
func (r *Runtime) force(n *webdom.Node, on bool) { r.note(n, func(k *nodeRecord) { k.forced = on }) }

// ours reports whether the script element n is still of the page's
// document: one moved to another document once prepared runs in
// neither, nor here once that document closed.
func (r *Runtime) ours(n *webdom.Node) bool {
	kept := about(n).keeper
	return (kept == nil || kept == r) && r.home(n) == nil
}

// awaited is the turn of a dynamic script the load waits for: among
// those that run in order, or on its own.
func (r *Runtime) awaited(ordered bool) *turn {
	next := &turn{}
	r.scripts.waited++
	if ordered {
		r.scripts.inOrder = append(r.scripts.inOrder, next)
	}
	return next
}

// came runs a dynamic script whose turn has come with what it runs:
// an async one at once, one in order once those before it ran.
func (r *Runtime) came(next *turn, run func()) {
	next.ready, next.run = true, run
	ordered := false
	for _, t := range r.scripts.inOrder {
		ordered = ordered || t == next
	}
	if !ordered {
		r.ranDynamic(next)
	}
	for len(r.scripts.inOrder) > 0 && r.scripts.inOrder[0].ready && !r.closed {
		first := r.scripts.inOrder[0]
		r.scripts.inOrder = r.scripts.inOrder[1:]
		r.ranDynamic(first)
	}
	r.proceed()
}

func (r *Runtime) ranDynamic(t *turn) {
	if r.closed {
		return
	}
	t.run()
	r.scripts.waited--
}

// async answers a script element's async, or, set, forgets that it
// was forced.
func (r *Runtime) async(n *webdom.Node, a arguments) (any, error) {
	if a.flag(1) {
		r.force(n, false)
		return nothing()
	}
	_, set := attribute(n, "async")
	return set || about(n).forced, nil
}

// parsedScripts are the script elements the parser prepared: those that are
// scripts and have something to run. The others are as a script made
// them: async, and run once they have something and are scripts.
func (r *Runtime) parsedScripts() map[*webdom.Node]bool {
	prepared := map[*webdom.Node]bool{}
	for _, s := range r.page.Scripts {
		if s.Node == nil {
			continue
		}
		if _, external := srcOf(s.Node); external || childText(s.Node) != "" {
			prepared[s.Node] = true
		}
	}
	walk(r.tree.Root(), func(n *webdom.Node) bool {
		if isScript(n) && !prepared[n] {
			if _, async := attribute(n, "async"); !async {
				r.force(n, true)
			}
		}
		return true
	})
	return prepared
}

// scriptAttr follows an attribute set on a script element: async is no
// longer forced, and a src it had none of has it prepared.
func (r *Runtime) scriptAttr(n *webdom.Node, name string, had bool) {
	switch {
	case !isScript(n):
	case name == "async":
		r.force(n, false)
	case !had && (name == "src" && ofHTML(n) || name == "href" && ofSVG(n)):
		r.prepare(n)
	}
}

// batch begins an insertion of several nodes, given 1, or ends it: given
// 0 the script elements it touched are prepared, given -1, for a move,
// they are not, as moving a node runs no script. Given 2 none is under way any
// more: what a stopped script began is not ended, and its scripts do not run.
func (r *Runtime) batch(a arguments) (any, error) {
	switch a.number(0) {
	case 1:
		r.scripts.batches++
		return nothing()
	case 2:
		r.scripts.batches = 0
		r.scripts.pending = nil
		return nothing()
	case -1:
		r.scripts.batches--
		if r.scripts.batches == 0 {
			r.scripts.pending = nil
		}
		return nothing()
	}
	if r.scripts.batches--; r.scripts.batches > 0 {
		return nothing()
	}
	pending := r.scripts.pending
	r.scripts.pending = nil
	for _, n := range pending {
		r.prepare(n)
	}
	return nothing()
}
