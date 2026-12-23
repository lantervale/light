//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the pointer is moved in the screen's window and heard in its page

import (
	"testing"

	"github.com/lantervale/ember/geom"
)

const moving = `<div id="box" style="height: 200px">box</div><script>var seen = [];
	for (const type of ["pointermove", "mousemove"]) {
		document.addEventListener(type, (e) => {
			seen.push(type + " " + (e.target.id || e.target.localName) + " " + e.movementX);
		});
	}</script>`

func TestAPageHearsOneMoveAFrame(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", moving)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
	box := s.inPage("box")
	s.in.SetMouse(box)
	s.frame()
	s.pointerHeard()
	before := s.picked

	s.in.SetMouse(box.Add(geom.V2(3, 0)))
	s.in.SetMouse(box.Add(geom.V2(8, 0)))
	s.frame()
	s.frame()
	if got := s.pointerHeard(); got != `"pointermove box 8,mousemove box 8"` {
		t.Errorf("of two moves in a frame, then none, the page heard %s", got)
	}
	if got := s.picked - before; got != 1 {
		t.Errorf("a move had the page looked up %d times", got)
	}
}

func TestADragOffThePageIsHeardByThePage(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", moving)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
	box, header := s.inPage("box"), geom.V2(400, 5)

	s.pressAt(box)
	s.pointerHeard()
	s.in.SetMouse(geom.V2(box.X+10, header.Y))
	s.frame()
	if got := s.pointerHeard(); got != `"pointermove html 10,mousemove html 10"` {
		t.Errorf("dragged over the header, the page heard %s", got)
	}

	s.release()
	s.in.SetMouse(header)
	s.frame()
	if got := s.pointerHeard(); got != `""` {
		t.Errorf("with the button up over the header, the page heard %s", got)
	}
}
