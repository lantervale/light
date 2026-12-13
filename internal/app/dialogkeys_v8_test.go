//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the keys are pressed in the screen's window and read in its page

import (
	"testing"

	"github.com/lantervale/ember/input"
)

func TestEscReachesAPageWhoseDialogIsShownModal(t *testing.T) {
	for _, c := range []struct{ closedBy, want string }{
		{"closerequest", `"keydown Escape,cancel false"`},
		{"none", `"keydown Escape true"`},
	} {
		page := `<button id="b">b</button><dialog id="d" closedby="` + c.closedBy + `"><p>in</p></dialog>
			<script>var seen = [];
			document.addEventListener("keydown", (e) => seen.push("keydown " + e.key));
			d.addEventListener("cancel", () => seen.push("cancel"));</script>`
		srv, _ := answers(t, map[string]answer{"/": typed("text/html", page)})
		s := show(t)
		s.visit(srv.URL + "/")
		s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
		s.clickAt(s.inPage("b"))
		s.pageSays(`d.showModal()`)
		s.frame()
		s.press(input.KeyEscape)
		if got := s.pageSays(`seen.join() + " " + d.open`); got != c.want {
			t.Errorf("closedby %s: Esc with the dialog modal: %s, want %s", c.closedBy, got, c.want)
		}
	}
}

// The keys ui moves the focus or presses by reach the page's keydown
// first, on its focused button, and one the page prevents does nothing
// more: Tab leaves the focus where it was.
func TestTheKeysUINavigatesByReachThePageFirst(t *testing.T) {
	page := `<button id="a">a</button><button id="b">b</button>
		<script>var seen = [];
		document.addEventListener("keydown", (e) => {
			seen.push(e.key + " on " + e.target.id);
			if (e.key === "Tab") e.preventDefault();
		});</script>`
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", page)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
	s.clickAt(s.inPage("a"))
	s.release()
	s.frame()
	s.press(input.KeyDown)
	s.press(input.KeyTab)
	if got := s.pageSays(`seen.join() + " / " + document.activeElement.id`); got != `"ArrowDown on a,Tab on a / a"` {
		t.Errorf("ArrowDown then a prevented Tab on a focused button: %s", got)
	}
}

// A press in a modal dialog closed by any, dragged out and let go over
// the page, does not light-dismiss it: its mousedown is where the button
// went down. A click outside it does.
func TestADragOutOfAModalDialogLeavesItOpenAndAClickOutsideClosesIt(t *testing.T) {
	page := `<button id="outside" style="margin-top: 300px">outside</button>
		<dialog id="d" closedby="any">inside</dialog><script>var d = document.getElementById("d");</script>`
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", page)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.until("the page's scripts run", func() bool { return s.session().scripts != nil })
	outside := s.inPage("outside")
	s.pageSays(`d.showModal()`)
	s.frame()
	s.frame()

	s.in.SetMouse(s.inPage("d"))
	s.frame()
	s.in.SetMouseButton(input.MouseLeft, true)
	s.frame()
	s.in.SetMouse(outside)
	s.frame()
	s.release()
	s.frame()
	if got := s.pageSays(`d.open`); got != "true" {
		t.Fatalf("after a drag out of the dialog, open %s", got)
	}

	s.clickAt(outside)
	if got := s.pageSays(`d.open`); got != "false" {
		t.Errorf("after a click outside the dialog, open %s", got)
	}
}
