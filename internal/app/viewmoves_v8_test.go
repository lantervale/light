//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // reaches the screen's window

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"

	"github.com/lantervale/light/internal/dom"
)

const hearingPage = `<!DOCTYPE html><style>html, body { margin: 0 }</style><div style="height: 5000px"></div>
	<script>
		var heard = [];
		addEventListener("scroll", () => heard.push("scrolled to " + scrollY));
		addEventListener("resize", () => heard.push("resized to " + innerWidth));
	</script>`

// rests runs a frame, as the system brings one for its input, then those
// the window asks for, and no other, until it asks for none at once.
func (s *shown) rests() {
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
	s.rests()
	rt := s.session().scripts.rt
	if got := s.hears(rt); got != `""` {
		t.Errorf("a page that did not move heard %s", got)
	}

	view, _ := s.doc.BoxOf(s.host)
	s.in.SetMouse(view.Center())
	s.rests()
	s.in.AddPreciseWheel(geom.V2(0, 2))
	s.rests()
	if got := s.hears(rt); !strings.HasPrefix(got, `"scrolled to `) || strings.Contains(got, "resized") {
		t.Errorf("after a wheel the page heard %s", got)
	}

	s.win.SetSize(geom.V2(700, 600))
	s.rests()
	if got := s.hears(rt); got != `"resized to 700"` {
		t.Errorf("after its window was resized the page heard %s", got)
	}

	s.toggleTools()
	s.rests()
	if got := s.hears(rt); !strings.Contains(got, "resized to 700") {
		t.Errorf("with the tools open below it the page heard %s", got)
	}
}

func TestAFrameHearsItsOwnViewMove(t *testing.T) {
	for _, held := range []string{`src="/inner"`, `srcdoc="` + strings.ReplaceAll(hearingPage, `"`, "&quot;") + `"`} {
		t.Run(held[:6], func(t *testing.T) { frameHears(t, held) })
	}
}

// innerScripts waits for the scripts of the page's frame, and gives them
// at rest.
func (s *shown) innerScripts() *dom.Runtime {
	s.t.Helper()
	var found *dom.Runtime
	ran := s.framesUntil(func() bool {
		for _, set := range s.session().frames {
			for _, f := range set.all {
				if f.run != nil {
					found = f.run.rt
				}
			}
		}
		return found != nil
	})
	if !ran {
		s.t.Fatal("the frame's scripts never ran")
	}
	s.rests()

	return found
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
	inner := s.innerScripts()
	if got := s.hears(inner); got != `""` {
		t.Errorf("a frame that did not move heard %s", got)
	}

	page := s.session().scripts.rt
	if _, err := page.Evaluate(`f.contentWindow.scrollTo(0, 40); f.width = 250`); err != nil {
		t.Fatal(err)
	}
	s.rests()
	if got := s.hears(inner); got != `"scrolled to 40,resized to 250"` {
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
	s.rests()

	s.frame()
	if !s.win.FrameKept() {
		t.Error("a frame where nothing moved is drawn afresh")
	}
	if now, _ := s.win.TakeFrameRequest(); now {
		t.Error("a page that rests asks for another frame")
	}
}

func TestAPageThatAsksHearsItsViewMoveOnceAnswered(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", hearingPage)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.rests()
	rt := s.session().scripts.rt
	s.has(`alert("wait")`)
	s.rests()

	s.win.SetSize(geom.V2(700, 600))
	s.rests()
	page := s.shownPage().Doc
	page.SetScroll(page.HTML(), geom.V2(0, 50))
	s.rests()

	s.press(input.KeyEnter)
	s.rests()
	if got := s.hears(rt); got != `"resized to 700,scrolled to 50"` {
		t.Errorf("once its question was answered the page heard %s", got)
	}
}

func TestAFrameThatIsNotSeenLetsItsWindowRest(t *testing.T) {
	for how, script := range map[string]string{
		"hidden":  `f.contentWindow.scrollTo(0, 40); f.style.display = "none"`,
		"removed": `f.contentWindow.scrollTo(0, 40); f.remove()`,
	} {
		t.Run(how, func(t *testing.T) {
			srv, _ := answers(t, map[string]answer{
				"/": typed("text/html", `<!DOCTYPE html><iframe id="f" src="/inner" width="350" height="200">
					</iframe><script></script>`),
				"/inner": typed("text/html", hearingPage),
			})
			s := show(t)
			s.visit(srv.URL + "/")
			inner := s.innerScripts()

			if _, err := s.session().scripts.rt.Evaluate(script); err != nil {
				t.Fatal(err)
			}
			s.rests()
			if how == "hidden" {
				if got := s.hears(inner); got != `"scrolled to 40"` {
					t.Errorf("a frame scrolled, then hidden, heard %s", got)
				}
			}
		})
	}
}

const scrollingBox = `<!DOCTYPE html><style>html, body { margin: 0 }</style>
	<div id="box" style="overflow: auto; height: 300px"><div style="height: 5000px"></div></div>
	<script>
		var heard = [];
		for (const type of ["scroll", "scrollend"]) {
			document.addEventListener(type, (e) => heard.push(type + " of " + e.target.id), true);
		}
	</script>`

// endedOnce reports whether a page of scrollingBox heard its box scroll,
// then once, last, come to rest.
func endedOnce(heard string) bool {
	return strings.HasPrefix(heard, `"scroll of box,`) &&
		strings.HasSuffix(heard, `,scrollend of box"`) &&
		strings.Count(heard, "scrollend") == 1
}

func TestAPageHearsABoxScrollAndComeToRestInTheFramesItsWindowAsksFor(t *testing.T) {
	for how, turn := range map[string]func(*input.State){
		"a notch of the wheel": func(in *input.State) { in.AddWheel(geom.V2(0, 1)) },
		"a trackpad":           func(in *input.State) { in.AddPreciseWheel(geom.V2(0, 2)) },
	} {
		t.Run(how, func(t *testing.T) {
			srv, _ := answers(t, map[string]answer{"/": typed("text/html", scrollingBox)})
			s := show(t)
			s.visit(srv.URL + "/")
			s.rests()
			rt := s.session().scripts.rt

			view, _ := s.doc.BoxOf(s.host)
			s.in.SetMouse(geom.V2(view.X+50, view.Y+50))
			s.rests()
			turn(s.in)
			s.rests()
			if got := s.hears(rt); !endedOnce(got) {
				t.Errorf("the page heard %s, want scrolls of the box, then one end", got)
			}

			s.rests()
			if got := s.hears(rt); got != `""` {
				t.Errorf("at rest the page heard %s", got)
			}
		})
	}
}

const onceEnded = `
	const done = arguments[0];
	const look = () => {
		if (!heard.includes("scrollend of box")) return requestAnimationFrame(look);
		done([box.scrollTop, heard[0], heard.at(-1)].join());
	};
	look();`

func TestABoxScrolledOverWebDriverIsHeard(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", scrollingBox)})
	d := drive(t)
	d.begin("{}")
	d.open(srv.URL + "/")

	d.ok("POST", "/{s}/actions", `{"actions":[{"type":"wheel","id":"wheel","actions":[
		{"type":"scroll","x":20,"y":20,"deltaX":0,"deltaY":130}]}]}`)
	script := string(mustJSON(t, onceEnded))
	got := d.ok("POST", "/{s}/execute/async", `{"args":[],"script":`+script+`}`)
	if want := `"130,scroll of box,scrollend of box"`; got != want {
		t.Errorf("the page says %s, want %s", got, want)
	}
}
