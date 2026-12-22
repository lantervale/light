//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // sets the zoom of the shown tab

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// wideIn is what the scripts of a document measure of its body, once
// they changed the page, and what its view is wide.
const wideIn = `document.body.append("more"), document.body.offsetWidth + " of " + innerWidth`

func TestScriptsMeasureAZoomedPageAsItIsDrawn(t *testing.T) {
	const inner = `<!DOCTYPE html><style>body { margin: 0 }</style>inner<script></script>`
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<!DOCTYPE html><style>body { margin: 0 } iframe { border: 0 }</style>
			<iframe src="/middle" width="300" height="200"></iframe><script></script>`),
		"/middle": typed("text/html", `<!DOCTYPE html><style>body { margin: 0 } iframe { border: 0 }</style>
			<iframe src="/inner" width="150" height="100"></iframe><script></script>`),
		"/inner": typed("text/html", inner),
	})
	s := show(t)
	s.visit(srv.URL + "/")
	s.zoom(1)
	for s.zoomOf(s.session()) < 200 {
		s.zoom(1)
	}
	s.frame()

	framed := func(path string) *dom.Runtime {
		var found *dom.Runtime
		s.framesUntil(func() bool {
			for _, set := range s.session().frames {
				for _, f := range set.all {
					if f.run != nil && f.page.Address == srv.URL+path {
						found = f.run.rt
					}
				}
			}
			return found != nil
		})
		if found == nil {
			t.Fatalf("the scripts of %s never ran", path)
		}
		return found
	}
	for _, c := range []struct {
		name string
		rt   *dom.Runtime
		want string
	}{
		{"the page", s.session().scripts.rt, `"512 of 512"`},
		{"a frame", framed("/middle"), `"300 of 300"`},
		{"a frame of a frame", framed("/inner"), `"150 of 150"`},
	} {
		got, err := c.rt.Evaluate(wideIn)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("at 200 %%, %s measures %s, want %s", c.name, got, c.want)
		}
	}
}
