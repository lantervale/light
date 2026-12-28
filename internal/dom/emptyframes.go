package dom

import (
	"golang.org/x/net/html/atom"

	"github.com/lantervale/ember/ui"
	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/frames"
)

// emptyFrames are the iframes in n, which a script just put in the page,
// that name no document, nil for none. The page script tells them they
// loaded before the script goes on, as a browser does, so one that then
// sends a form to the frame, and listens, hears of the answer alone.
func (r *Runtime) emptyFrames(n *webdom.Node) any {
	if webdom.KindOf(n) != webdom.KindElement || !r.tree.Connected(n) || r.keeper(n) != r {
		return nil
	}

	var empty []any
	visit := func(c *webdom.Node) bool {
		if !namesNoDocument(c) {
			return true
		}
		shown := r.shown(c)
		if shown == nil {
			return true
		}
		if r.loadedEmpty == nil {
			r.loadedEmpty = map[*ui.Node]bool{}
		}
		r.loadedEmpty[shown] = true
		empty = append(empty, r.ref(c))
		return true
	}
	visit(n)
	walk(n, visit)

	if empty == nil {
		return nil
	}
	return empty
}

func namesNoDocument(n *webdom.Node) bool {
	if webdom.KindOf(n) != webdom.KindElement || webdom.AtomOf(n) != atom.Iframe {
		return false
	}
	src, _ := attribute(n, "src")
	_, inline := attribute(n, "srcdoc")

	return frames.Shown(src, inline) == frames.Blank
}

// ToldEmpty reports whether the page already heard the iframe frame
// load with no document in it, and forgets it.
func (r *Runtime) ToldEmpty(frame *ui.Node) bool {
	told := r.loadedEmpty[frame]
	delete(r.loadedEmpty, frame)

	return told
}
