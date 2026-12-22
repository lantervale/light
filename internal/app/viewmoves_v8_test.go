//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // reaches the screen's window

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"

	"github.com/lantervale/light/internal/dom"
)

const hearingPage = `<!DOCTYPE html><style>html, body { margin: 0 }</style><div style="height: 5000px"></div>
	<script>
		var heard = [];
		addEventListener("scroll", () => heard.push("scrolled to " + scrollY));
		addEventListener("resize", () => heard.push("resized to " + innerWidth));
	</script>`

// asked runs a frame, as the system brings one for its input, then those
// the window asks for, and no other, until it asks for none at once.
func (s *shown) asked() {
	s.t.Helper()
	s.frame()
	for range 400 {
		if now, _ := s.win.TakeFrameRequest(); !now {
			return
		}
		s.frame()
	}
	s.t.Fatal("the window asks for a frame every frame")
}

// hears is what the scripts of rt heard since they were last asked, no
// frame run to know it.
func (s *shown) hears(rt *dom.Runtime) string {
	s.t.Helper()
	said, err := rt.Evaluate(`heard.splice(0).join()`)
	if err != nil {
		s.t.Fatal(err)
	}
	return said
}

func TestAPageHearsItsViewMoveInTheFramesItsWindowAsksFor(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", hearingPage)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.asked()
	rt := s.session().scripts.rt
	if got := s.hears(rt); got != `""` {
		t.Errorf("a page that did not move heard %s", got)
	}

	view, _ := s.doc.BoxOf(s.host)
	s.in.SetMouse(view.Center())
	s.asked()
	s.in.AddPreciseWheel(geom.V2(0, 2))
	s.asked()
	if got := s.hears(rt); !strings.HasPrefix(got, `"scrolled to `) || strings.Contains(got, "resized") {
		t.Errorf("after a wheel the page heard %s", got)
	}

	s.win.SetSize(geom.V2(700, 600))
	s.asked()
	if got := s.hears(rt); got != `"resized to 700"` {
		t.Errorf("after its window was resized the page heard %s", got)
	}

	s.toggleTools()
	s.asked()
	if got := s.hears(rt); !strings.Contains(got, "resized to 700") {
		t.Errorf("with the tools open below it the page heard %s", got)
	}
}

func TestAFrameHearsItsOwnViewMove(t *testing.T) {
	for _, held := range []string{`src="/inner"`, `srcdoc="` + strings.ReplaceAll(hearingPage, `"`, "&quot;") + `"`} {
		t.Run(held[:6], func(t *testing.T) { frameHears(t, held) })
	}
}

func frameHears(t *testing.T, held string) {
	t.Helper()
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<!DOCTYPE html><iframe id="f" `+held+` width="350" height="200"></iframe>
			<script>var heard = []; addEventListener("scroll", () => heard.push("page"));
			addEventListener("resize", () => heard.push("page"));</script>`),
		"/inner": typed("text/html", hearingPage),
	})
	s := show(t)
	s.visit(srv.URL + "/")
	inner := func() *dom.Runtime {
		for _, set := range s.session().frames {
			for _, f := range set.all {
				if f.run != nil {
					return f.run.rt
				}
			}
		}
		return nil
	}
	if !s.framesUntil(func() bool { return inner() != nil }) {
		t.Fatal("the frame's scripts never ran")
	}
	s.asked()
	if got := s.hears(inner()); got != `""` {
		t.Errorf("a frame that did not move heard %s", got)
	}

	page := s.session().scripts.rt
	if _, err := page.Evaluate(`f.contentWindow.scrollTo(0, 40); f.width = 250`); err != nil {
		t.Fatal(err)
	}
	s.asked()
	if got := s.hears(inner()); got != `"scrolled to 40,resized to 250"` {
		t.Errorf("the frame heard %s", got)
	}
	if got := s.hears(page); got != `""` {
		t.Errorf("the page around it heard %s", got)
	}
}

func TestAPageThatRestsLeavesItsWindowAsItWas(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", hearingPage)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.asked()

	s.frame()
	if !s.win.FrameKept() {
		t.Error("a frame where nothing moved is drawn afresh")
	}
	if now, _ := s.win.TakeFrameRequest(); now {
		t.Error("a page that rests asks for another frame")
	}
}
