//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the pointer is moved in the screen's window and heard in its page

import (
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
)

// A card with a frame in it is left when the pointer leaves the card,
// not when it goes into the frame, whose document hears it come.
func TestAPageHearsThePointerIntoItsFrameAsOverTheFramesElement(t *testing.T) {
	const page = `<body style="margin: 0"><div id="card" style="height: 150px; width: 400px">
		<iframe id="f" src="FRAME" width="200" height="100" style="border: 0"></iframe></div><script>var seen = [];
		for (const type of ["mouseenter", "mouseleave"]) for (const n of [card, f]) n.addEventListener(type, (e) =>
			seen.push(type + " " + e.target.id));</script>`
	const inside = `<body style="margin: 0"><div id="in" style="height: 100px">in</div><script>
		for (const type of ["mouseenter", "mouseleave"]) document.getElementById("in").addEventListener(type, (e) =>
			parent.seen.push(type + " in"));</script>`
	for _, c := range []struct{ name, frame, into, out string }{
		{"a frame with scripts", "/in", `"mouseenter f,mouseenter in"`, `"mouseleave card,mouseleave f,mouseleave in"`},
		{"a frame without", "/plain", `"mouseenter f"`, `"mouseleave card,mouseleave f"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv, _ := answers(t, map[string]answer{
				"/":      typed("text/html", strings.Replace(page, "FRAME", c.frame, 1)),
				"/in":    typed("text/html", inside),
				"/plain": typed("text/html", `<p>plain</p>`),
			})
			s := show(t)
			s.visit(srv.URL + "/")
			s.until("the frame is there", func() bool {
				return s.session().scripts != nil && s.pageSays(`f.contentDocument.body.children.length > 0`) == "true"
			})
			frame := s.inPage("f")

			s.moveTo(frame.Add(geom.V2(150, 0)))
			if got := s.pointerHeard(); got != `"mouseenter card"` {
				t.Fatalf("over the card, the page heard %s", got)
			}
			s.moveTo(frame)
			if got := s.pointerHeard(); got != c.into {
				t.Errorf("into the frame, they heard %s, want %s", got, c.into)
			}
			s.moveTo(geom.V2(400, 5))
			if got := s.pageSays(`seen.splice(0).sort().join()`); got != c.out {
				t.Errorf("off the page, they heard %s, want %s", got, c.out)
			}
		})
	}
}

const hoveredBox = `<body style="margin: 0"><div id="box" style="height: 100px">box</div><script>var seen = [];
	for (const type of ["mouseenter", "mouseleave", "mousemove", "mouseup"]) document.addEventListener(type, (e) => {
		const at = type === "mouseleave" ? " " + e.clientX + "," + e.clientY : "";
		if (e.target === box || type === "mouseup") seen.push(type + at);
	}, true);</script>`

func TestAPageHearsThePointerLeaveTheWindowAndComeBack(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", hoveredBox)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
	box := s.inPage("box")
	place := s.pageSays(`box.offsetWidth / 2 + "," + box.offsetHeight / 2`)

	s.moveTo(box)
	if got := s.pointerHeard(); got != `"mouseenter,mousemove"` {
		t.Fatalf("over the box, the page heard %s", got)
	}

	s.pointerInside(false)
	if got, want := s.pointerHeard(), `"mouseleave `+strings.Trim(place, `"`)+`"`; got != want {
		t.Errorf("out of the window, the page heard %s, want %s", got, want)
	}

	s.pointerInside(true)
	if got := s.pointerHeard(); got != `"mouseenter"` {
		t.Errorf("back where it was, the page heard %s", got)
	}
}

func TestAPageHearsADragOutOfTheWindowUntilTheButtonIsUp(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", hoveredBox)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
	s.moveTo(s.inPage("box"))
	s.pressAt(s.inPage("box"))
	s.pageSays(`seen.length = 0; document.addEventListener("mousemove", (e) => seen.push("dragged " + (e.clientX < 0)))`)

	s.in.SetMouse(geom.V2(-40, 200))
	s.pointerInside(false)
	heard := s.pageSays(`seen.splice(0).map((one) => one.replace(/ [-0-9.,]+$/, "")).join()`)
	if heard != `"mouseleave,dragged true"` {
		t.Errorf("dragged out of the window, the page heard %s", heard)
	}

	s.in.SetMouseButton(input.MouseLeft, false)
	s.pointerInside(false)
	if got := s.pointerHeard(); got != `"mouseup"` {
		t.Errorf("let go outside, the page heard %s", got)
	}
}

func (s *shown) pointerInside(inside bool) {
	s.in.SetPointerInside(inside)
	s.frame()
	s.frame()
}

func (s *shown) moveTo(at geom.Vec2) {
	s.in.SetMouse(at)
	s.frame()
	s.frame()
}

func TestAPageHearsWhatAScrollBringsUnderThePointerOnceItIsOver(t *testing.T) {
	const page = `<body style="margin: 0"><script>var seen = [];
		for (let i = 0; i < 200; i++) {
			const row = document.createElement("div");
			row.style.height = "20px";
			for (const type of ["mouseenter", "mouseleave"]) row.addEventListener(type, () => seen.push(type));
			document.body.append(row);
		}</script>`
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", page)})
	for how, turn := range map[string]func(*input.State){
		"a wheel":    func(in *input.State) { in.AddWheel(geom.V2(0, 10)) },
		"a trackpad": func(in *input.State) { in.AddPreciseWheel(geom.V2(0, 30)) },
	} {
		t.Run(how, func(t *testing.T) {
			s := show(t)
			s.visit(srv.URL + "/")
			s.rests()
			view, _ := s.doc.BoxOf(s.host)
			s.in.SetMouse(geom.V2(view.X+50, view.Y+50))
			s.rests()
			s.pointerHeard()

			turn(s.in)
			s.rests()

			if at := s.pageSays(`scrollY > 100`); at != "true" {
				t.Fatal("the page did not scroll past a few rows")
			}
			if got := s.pointerHeard(); got != `"mouseleave,mouseenter"` {
				t.Errorf("over a scroll the page heard %s, want one row left and one entered", got)
			}
		})
	}
}

func TestAPageHearsWhatComesUnderAStillPointer(t *testing.T) {
	const page = `<body style="margin: 0"><div id="box" style="height: 100px">box</div><script>var seen = [];
		for (const type of ["mouseenter", "mouseleave"]) box.addEventListener(type, () => seen.push(type));</script>`
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", page)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
	s.moveTo(s.inPage("box"))
	s.pointerHeard()

	for _, c := range []struct{ name, script, want string }{
		{"the box goes from under it", `box.style.marginTop = "300px"`, `"mouseleave"`},
		{"the box comes back under it", `box.style.marginTop = "0"`, `"mouseenter"`},
		{"the page is longer", `document.body.style.height = "5000px"`, `""`},
		{"the page scrolls the box away", `scrollTo(0, 400)`, `"mouseleave"`},
		{"the page scrolls it back", `scrollTo(0, 0)`, `"mouseenter"`},
		{"the box is taken out", `var kept = box; box.remove()`, `""`},
		{"it is put back", `document.body.prepend(kept)`, `"mouseenter"`},
	} {
		s.pageSays(c.script)
		s.frame()
		s.frame()
		if got := s.pointerHeard(); got != c.want {
			t.Errorf("%s: the page heard %s, want %s", c.name, got, c.want)
		}
	}
}
