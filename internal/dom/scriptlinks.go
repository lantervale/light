package dom

import (
	"strings"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/web"
)

// following is what a reader's click on the link a does once the page's
// listeners let it: follow, or for a javascript: address, read then, its
// code. The keys that open a link elsewhere have it run nothing.
func (r *Runtime) following(a *ui.Node, follow func()) func() {
	elsewhere := r.host.Elsewhere != nil && r.host.Elsewhere()

	return func() {
		href, _ := a.Attr("href")
		code, holds := web.CodeIn(href)

		switch {
		case !holds:
			follow()
		case !elsewhere:
			r.runLink(a, code)
		}
	}
}

// runLink runs the code of the link a in the page at the next frame, as
// a browser runs it in a task after the click. What the code gives back
// is dropped. A link aimed at another window runs nothing.
func (r *Runtime) runLink(a *ui.Node, code string) {
	target, _ := a.Attr("target")
	if r.closed || !r.ownTarget(target) {
		return
	}
	r.waiting = append(r.waiting, func() { r.run(code, r.page.Address, nil) })
}

// ownTarget reports whether a link of that target opens in the page's
// own window.
func (r *Runtime) ownTarget(target string) bool {
	switch strings.ToLower(target) {
	case "", "_self":
		return true
	case "_parent":
		return r.windows().Parent(OwnWindow) == OwnWindow
	case "_top":
		return r.windows().Top(OwnWindow) == OwnWindow
	}
	return false
}
