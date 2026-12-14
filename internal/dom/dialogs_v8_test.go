//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"fmt"
	"testing"

	"github.com/lantervale/ember/ui/css"

	"github.com/lantervale/light/internal/dom"
)

// dialogs is a page of dialogs, each closedby as its id says, that keeps
// what their events told in seen.
const dialogs = `<button id="outside">outside</button>
	<dialog id="any" closedby="any"></dialog>
	<dialog id="closerequest" closedby="ClOsErEqUeSt"></dialog>
	<dialog id="none" closedby="none"></dialog>
	<dialog id="auto"></dialog>
	<script>var seen = [];
		for (const dialog of document.querySelectorAll("dialog")) {
			for (const type of ["cancel", "close"]) dialog.addEventListener(type, () => seen.push(type + " " + dialog.id));
		}
	</script>`

func TestADialogShownModalMatchesModalUntilItCloses(t *testing.T) {
	s := run(t, dialogs)
	script := `(() => {
		const d = document.getElementById("auto");
		const states = () => [d.open, d.matches(":modal"), d.matches("[open]")].join(" ");
		const said = [];
		d.showModal();
		said.push(states());
		d.close("done");
		said.push(states(), d.returnValue);
		d.show();
		said.push(states());
		d.close();
		said.push(d.returnValue);
		return said.join("|");
	})()`
	if got := s.eval(script); got != "true true true|false false false|done|true false true|done" {
		t.Errorf("showModal, close, show and close: %s", got)
	}
	s.quiet()
}

func TestShowingADialogTheOtherWayThrows(t *testing.T) {
	s := run(t, dialogs)
	script := `(() => {
		const thrown = (run) => { try { run(); return "none"; } catch (e) { return e.name; } };
		const d = document.getElementById("auto");
		const said = [];
		d.show();
		said.push(thrown(() => d.showModal()), thrown(() => d.show()));
		d.close();
		d.showModal();
		said.push(thrown(() => d.show()), thrown(() => d.showModal()));
		d.close();
		said.push(thrown(() => document.createElement("dialog").showModal()));
		return said.join();
	})()`
	if got := s.eval(script); got != "InvalidStateError,none,InvalidStateError,none,InvalidStateError" {
		t.Errorf("show and showModal on an open dialog, showModal out of the page: %s", got)
	}
	s.quiet()
}

func TestADialogTellsOfItsCloseLater(t *testing.T) {
	s := run(t, dialogs)
	script := `(() => {
		const d = document.getElementById("auto");
		d.show();
		d.close();
		return seen.length;
	})()`
	if got := s.eval(script); got != "0" {
		t.Fatalf("close was told %s times within close()", got)
	}
	s.frames("close", func() bool { return s.eval(`seen.join()`) == "close auto" })
}

func TestClosedByReflectsItsKnownValuesAndTheWayTheDialogOpened(t *testing.T) {
	s := run(t, dialogs)
	script := `(() => {
		const by = (id) => document.getElementById(id).closedBy;
		const auto = document.getElementById("auto");
		const said = [by("any"), by("closerequest"), by("none"), by("auto")];
		auto.showModal();
		said.push(by("auto"));
		auto.close();
		auto.show();
		said.push(by("auto"));
		auto.close();
		auto.closedBy = "x";
		said.push(by("auto"), auto.getAttribute("closedby"));
		return said.join();
	})()`
	if got := s.eval(script); got != "any,closerequest,none,none,closerequest,none,none,x" {
		t.Errorf("closedBy: %s", got)
	}
	s.quiet()
}

func TestEscClosesTheNewestDialogACloseRequestCloses(t *testing.T) {
	for _, c := range []struct {
		id, open, want string
	}{
		{"any", "show()", "false"},
		{"any", "open = true", "false"},
		{"closerequest", "show()", "false"},
		{"none", "showModal()", "true"},
		{"auto", "show()", "true"},
		{"auto", "showModal()", "false"},
	} {
		s := run(t, dialogs)
		s.eval(`document.getElementById("` + c.id + `").` + c.open)
		s.rt.Key("Escape", "Escape", dom.Keys{})
		s.rt.Frame()
		if got := s.eval(`document.getElementById("` + c.id + `").open`); got != c.want {
			t.Errorf("#%s opened by %s: open %s after Esc, want %s", c.id, c.open, got, c.want)
		}
	}
}

func TestEscStopsAtTheNewestDialogWhenItsClosedByIsNone(t *testing.T) {
	s := run(t, dialogs)
	s.eval(`document.getElementById("any").show(); document.getElementById("none").show()`)
	s.rt.Key("Escape", "Escape", dom.Keys{})
	s.rt.Frame()
	got := s.eval(`[document.getElementById("any").open, document.getElementById("none").open, seen.join()].join(" ")`)
	if got != "true true " {
		t.Errorf("Esc with a dialog closedby none over one closedby any: %s", got)
	}
}

func TestACancelPreventedKeepsTheDialogOpen(t *testing.T) {
	s := run(t, dialogs)
	s.eval(`(() => {
		const d = document.getElementById("closerequest");
		d.addEventListener("cancel", (e) => e.preventDefault());
		d.showModal();
	})()`)
	s.rt.Key("Escape", "Escape", dom.Keys{})
	s.rt.Frame()
	got := s.eval(`[document.getElementById("closerequest").open, seen.join()].join(" ")`)
	if got != "true cancel closerequest" {
		t.Errorf("Esc on a dialog whose cancel is prevented: %s", got)
	}
}

func TestRequestCloseAsksByCancelThenCloses(t *testing.T) {
	s := run(t, dialogs)
	script := `(() => {
		const d = document.getElementById("none");
		d.returnValue = "kept";
		d.show();
		d.requestClose();
		const first = [d.open, d.returnValue];
		d.show();
		d.requestClose("asked");
		return [...first, d.open, d.returnValue, seen.join()].join(" ");
	})()`
	if got := s.eval(script); got != "false kept false asked cancel none,cancel none" {
		t.Errorf("requestClose on a dialog closedby none: %s", got)
	}
}

func TestAPressOutsideLightDismissesOnlyADialogClosedByAny(t *testing.T) {
	for _, c := range []struct {
		id, clicked, want string
	}{
		{"any", "outside", "false"},
		{"closerequest", "outside", "true"},
		{"auto", "outside", "true"},
		{"open", "outside", "false"},
	} {
		s := run(t, dialogs+`<dialog id="open" closedby="any" open></dialog>`)
		if c.id != "open" {
			s.eval(`document.getElementById("open").open = false`)
			s.eval(`document.getElementById("` + c.id + `").show()`)
		}
		s.rt.Click(s.byID(c.clicked), 1, 1, dom.Keys{})
		if got := s.eval(`document.getElementById("` + c.id + `").open`); got != c.want {
			t.Errorf("#%s after a press on #%s: open %s, want %s", c.id, c.clicked, got, c.want)
		}
	}
}

func TestADialogAScriptOpensIsOpenInUIUntilItCloses(t *testing.T) {
	s := run(t, `<dialog id="d"><p>inside</p></dialog>`)
	for _, c := range []struct {
		script string
		want   bool
	}{
		{`document.getElementById("d").show()`, true},
		{`document.getElementById("d").close()`, false},
		{`document.getElementById("d").open = true`, true},
		{`document.getElementById("d").removeAttribute("open")`, false},
	} {
		s.eval(c.script)
		s.rt.Frame()
		s.layout()
		if got := s.page.Doc.Open(s.byID("d")); got != c.want {
			t.Errorf("after %s, ui has the dialog open %v, want %v", c.script, got, c.want)
		}
	}
	s.quiet()
}

func TestUIShowsADialogTheScriptShowsModalAndClosesIt(t *testing.T) {
	s := run(t, `<dialog id="d"><p>inside</p></dialog>`)
	modal, err := css.ParseSelectors(":modal")
	if err != nil {
		t.Fatal(err)
	}
	ui := func() string {
		s.rt.Frame()
		s.layout()
		n := s.byID("d")
		return fmt.Sprint(s.page.Doc.Open(n), " ", modal[0].Matches(n))
	}
	for _, c := range []struct{ script, want string }{
		{`document.getElementById("d").showModal()`, "true true"},
		{`document.getElementById("d").close()`, "false false"},
		{`document.getElementById("d").show()`, "true false"},
	} {
		s.eval(c.script)
		if got := ui(); got != c.want {
			t.Errorf("after %s, ui has the dialog open and modal: %s, want %s", c.script, got, c.want)
		}
	}
}

// A modal dialog the script closes gives the focus back at once to what
// had it before, though the focus had moved in.
func TestClosingAModalDialogGivesTheFocusBackAtOnce(t *testing.T) {
	s := run(t, `<input id="i"><dialog id="d"><button id="b">b</button></dialog>`)
	frame := s.window()
	s.eval(`document.getElementById("i").focus(); document.getElementById("d").showModal()`)
	s.rt.Frame()
	frame()
	s.eval(`document.getElementById("b").focus()`)
	s.rt.Frame()
	frame()
	if got := s.eval(`document.activeElement.id`); got != "b" {
		t.Fatalf("the focus in the modal dialog: %s", got)
	}
	got := s.eval(`document.getElementById("d").close(); document.activeElement.id`)
	if got != "i" {
		t.Errorf("the focus once the modal dialog closed: %s", got)
	}
}

// TestAModalDialogTakenFromThePageLeavesTheTopLayer takes a modal dialog
// out of the page and puts it back, and another out with its parent's
// content: as HTML's removing steps, each stays open but is modal no more,
// in the script and in ui, and no close event is told.
func TestAModalDialogTakenFromThePageLeavesTheTopLayer(t *testing.T) {
	s := run(t, `<div id="box"><dialog id="inner"></dialog></div><dialog id="d"></dialog>
		<script>var seen = [];
			for (const dialog of document.querySelectorAll("dialog")) {
				dialog.addEventListener("close", () => seen.push(dialog.id));
			}
		</script>`)
	modal, err := css.ParseSelectors(":modal")
	if err != nil {
		t.Fatal(err)
	}
	script := `(() => {
		const d = document.getElementById("d"), inner = document.getElementById("inner");
		const box = document.getElementById("box");
		d.showModal();
		const parent = d.parentNode;
		parent.removeChild(d);
		parent.appendChild(d);
		inner.showModal();
		const kept = inner;
		box.textContent = "";
		box.appendChild(kept);
		return [d.open, d.matches(":modal"), inner.open, inner.matches(":modal")].join(" ");
	})()`
	if got := s.eval(script); got != "true false true false" {
		t.Errorf("open and modal, d and inner: %s, want true false true false", got)
	}
	s.rt.Frame()
	s.layout()
	for _, id := range []string{"d", "inner"} {
		n := s.byID(id)
		if !s.page.Doc.Open(n) || modal[0].Matches(n) {
			t.Errorf("%s in ui: open %v, modal %v; want open, not modal", id, s.page.Doc.Open(n), modal[0].Matches(n))
		}
	}
	for range 3 {
		s.rt.Frame()
	}
	if got := s.eval(`seen.join(" ")`); got != "" {
		t.Errorf("close events: %q, want none", got)
	}
	s.quiet()
}
