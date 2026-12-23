//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the button is pressed in the screen's window and heard in its page

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/input"
)

const hearing = `<script>var seen = [];
	for (const type of ["pointerdown", "mousedown", "pointerup", "mouseup", "click"]) {
		document.addEventListener(type, (e) => seen.push(type + " " + (e.target.id || e.target.localName)));
	}</script>`

// pressAt moves the pointer to at and presses the left button there.
func (s *shown) pressAt(at geom.Vec2) {
	s.in.SetMouse(at)
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, true)
	s.frame()
}

func (s *shown) pointerHeard() string {
	return s.pageSays(`seen.splice(0).join()`)
}

func TestAPageHearsThePressWhileTheButtonIsHeld(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<button id="b">b</button>`+hearing)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })

	s.pressAt(s.inPage("b"))
	if got := s.pointerHeard(); got != `"pointerdown b,mousedown b"` {
		t.Errorf("with the button held the page heard %s", got)
	}

	s.release()
	if got := s.pointerHeard(); got != `"pointerup b,mouseup b,click b"` {
		t.Errorf("with the button let go the page heard %s", got)
	}
}

func TestAPressAndItsReleaseInOneFrameAreAClick(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<button id="b">b</button>`+hearing)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })

	s.in.SetMouse(s.inPage("b"))
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, true)
	s.in.SetMouseButton(input.MouseLeft, false)
	s.frame()
	s.frame()
	if got := s.pointerHeard(); got != `"pointerdown b,mousedown b,pointerup b,mouseup b,click b"` {
		t.Errorf("the page heard %s", got)
	}
}

func TestAPageHearsTheReleaseOfItsPressOffThePage(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<button id="b">b</button>`+hearing)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
	s.pageSays(`document.addEventListener("mouseup", (e) => seen.push(e.clientY < 0))`)

	s.pressAt(s.inPage("b"))
	s.pointerHeard()
	s.in.SetMouse(geom.V2(400, 5))
	s.frame()
	s.release()
	if got := s.pointerHeard(); got != `"pointerup html,mouseup html,true"` {
		t.Errorf("let go over the header, the page heard %s", got)
	}

	s.pressAt(geom.V2(400, 5))
	s.in.SetMouse(s.inPage("b"))
	s.frame()
	s.release()
	if got := s.pointerHeard(); got != `""` {
		t.Errorf("of a press in the header, the page heard %s", got)
	}
}

// A press in a frame let go over the page around it is the frame's to
// hear, at its place from the frame's corner; the page hears nothing.
func TestAFrameHearsTheReleaseOfItsPressOverThePage(t *testing.T) {
	srv, _ := answers(t, map[string]answer{
		"/": typed("text/html", `<button id="out">out</button><br>
			<iframe id="f" src="/in" width="300" height="200" style="margin-top: 50px"></iframe>`+hearing),
		"/in": typed("text/html", `<body style="margin: 0"><div id="in" style="height: 200px">in</div>`+hearing+`<script>
			document.addEventListener("mouseup", (e) => seen.push(e.clientY < 0));</script>`),
	})
	s := show(t)
	s.visit(srv.URL + "/")
	const inner = `document.getElementById("f").contentWindow.seen`
	s.until("the frame's scripts run", func() bool {
		return s.session().scripts != nil && s.pageSays(`Boolean(`+inner+`)`) == "true"
	})

	s.pressAt(s.inPage("f"))
	s.in.SetMouse(s.inPage("out"))
	s.frame()
	s.release()

	const want = `"pointerdown in,mousedown in,pointerup html,mouseup html,true"`
	if got := s.pageSays(inner + `.join()`); got != want {
		t.Errorf("the frame heard %s, want %s", got, want)
	}
	if got := s.pointerHeard(); got != `""` {
		t.Errorf("the page around it heard %s", got)
	}
}

func TestAPageFindsActiveWhatIsPressedAsItHearsThePress(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<button id="b">b</button><script>
		var active = [];
		const b = document.getElementById("b");
		b.addEventListener("mousedown", () => active.push(b.matches(":active"), document.body.matches(":active")));
	</script>`)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })

	s.pressAt(s.inPage("b"))
	if got := s.pageSays(`active.join()`); got != `"true,true"` {
		t.Errorf("the button and the body were active: %s", got)
	}

	s.release()
	if got := s.pageSays(`b.matches(":active")`); got != "false" {
		t.Errorf("with the button let go, it is active: %s", got)
	}
}
