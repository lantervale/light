//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

// popovers is a page of popovers that keeps what their events told in
// seen: the type, the popover's id, the old and new states, and whether
// the event could be cancelled.
const popovers = `<div id="auto" popover>auto</div>
	<div id="manual" popover="manual">manual</div>
	<div id="plain">plain</div>
	<script>var seen = [];
		for (const popover of document.querySelectorAll("[popover]")) {
			for (const type of ["beforetoggle", "toggle"]) {
				popover.addEventListener(type, (e) => {
					seen.push([e.type, popover.id, e.oldState, e.newState, e.cancelable].join(" "));
				});
			}
		}
	</script>`

// TestShowPopoverAndHidePopoverOpenAndCloseItInUI shows a popover and
// hides it in one task: two beforetoggle events, and one toggle from the
// first state to the last, as HTML coalesces them.
func TestShowPopoverAndHidePopoverOpenAndCloseItInUI(t *testing.T) {
	s := run(t, popovers)
	script := `(() => {
		const p = document.getElementById("manual");
		const said = [];
		p.showPopover();
		said.push(p.matches(":popover-open"));
		p.showPopover();
		p.hidePopover();
		said.push(p.matches(":popover-open"));
		p.hidePopover();
		said.push(seen.join("|"));
		return said.join(" / ");
	})()`
	want := "true / false / beforetoggle manual closed open true|beforetoggle manual open closed false"
	if got := s.eval(script); got != want {
		t.Errorf("show, show again, hide, hide again: %s, want %s", got, want)
	}
	s.frames("toggle", func() bool {
		return s.eval(`seen.slice(2).join("|")`) == "toggle manual closed closed false"
	})
	s.quiet()
}

func TestAPopoverOpensInUIWhileTheScriptShowsIt(t *testing.T) {
	s := run(t, popovers)
	s.eval(`document.getElementById("manual").showPopover()`)
	s.rt.Frame()
	if !s.page.Doc.PopoverOpen(s.byID("manual")) {
		t.Error("ui has the popover closed")
	}
	s.eval(`document.getElementById("manual").hidePopover()`)
	s.rt.Frame()
	if s.page.Doc.PopoverOpen(s.byID("manual")) {
		t.Error("ui has the popover open")
	}
}

func TestABeforetoggleCancelledKeepsThePopoverHidden(t *testing.T) {
	s := run(t, popovers)
	script := `(() => {
		const p = document.getElementById("auto");
		p.addEventListener("beforetoggle", (e) => e.preventDefault(), { once: true });
		p.showPopover();
		return p.matches(":popover-open");
	})()`
	if got := s.eval(script); got != "false" {
		t.Errorf("shown after its beforetoggle was cancelled: %s", got)
	}
}

func TestTogglePopoverSaysWhereItLeavesThePopover(t *testing.T) {
	s := run(t, popovers)
	script := `(() => {
		const p = document.getElementById("manual");
		const said = [];
		said.push(p.togglePopover());
		said.push(p.togglePopover());
		said.push(p.togglePopover(false));
		said.push(p.togglePopover(true));
		said.push(p.togglePopover({ force: true }));
		return said.join(" ");
	})()`
	if got := s.eval(script); got != "true false false true true" {
		t.Errorf("toggle, toggle, force off, force on, force on: %s", got)
	}
}

func TestShowPopoverThrowsForWhatCannotBeShown(t *testing.T) {
	s := run(t, popovers)
	script := `(() => {
		const said = [];
		const tryShow = (element) => {
			try {
				element.showPopover();
				said.push("shown");
			} catch (e) {
				said.push(e.name);
			}
		};
		tryShow(document.getElementById("plain"));
		const loose = document.createElement("div");
		loose.popover = "auto";
		tryShow(loose);
		return said.join(" ");
	})()`
	if got := s.eval(script); got != "NotSupportedError InvalidStateError" {
		t.Errorf("no popover attribute, not in the document: %s", got)
	}
}

// nested is a page of auto popovers, inner inside outer, and an invalid
// one, telling their beforetoggle events in seen.
const nested = `<div id="outer" popover>outer<div id="inner" popover>inner</div></div>
	<div id="odd" popover="bogus">odd</div>
	<dialog id="d">dialog</dialog>
	<script>var seen = [];
		for (const popover of document.querySelectorAll("[popover]")) {
			popover.addEventListener("beforetoggle", (e) => seen.push(e.newState + " " + popover.id));
		}
	</script>`

func TestAnInvalidPopoverValueIsManual(t *testing.T) {
	s := run(t, nested)
	script := `(() => {
		const odd = document.getElementById("odd");
		odd.showPopover();
		document.getElementById("outer").showPopover();
		return odd.matches(":popover-open");
	})()`
	if got := s.eval(script); got != "true" {
		t.Errorf("a bogus popover, shown, then an auto one: open %s, want true (manual)", got)
	}
}

func TestHidingAPopoverHidesTheOnesOpenedInItFirst(t *testing.T) {
	s := run(t, nested)
	script := `(() => {
		const outer = document.getElementById("outer"), inner = document.getElementById("inner");
		outer.showPopover();
		inner.showPopover();
		outer.hidePopover();
		return [seen.join(","), inner.matches(":popover-open")].join(" / ");
	})()`
	want := "open outer,open inner,closed inner,closed outer / false"
	if got := s.eval(script); got != want {
		t.Errorf("events: %s, want %s", got, want)
	}
}

func TestOpeningAPopoverInsideOneClosingThrows(t *testing.T) {
	s := run(t, nested)
	script := `(() => {
		const outer = document.getElementById("outer"), inner = document.getElementById("inner");
		let thrown = "none";
		outer.showPopover();
		outer.addEventListener("beforetoggle", () => {
			try {
				inner.showPopover();
			} catch (e) {
				thrown = e.name;
			}
		});
		outer.hidePopover();
		return [thrown, outer.matches(":popover-open"), inner.matches(":popover-open")].join(" ");
	})()`
	if got := s.eval(script); got != "InvalidStateError false false" {
		t.Errorf("show inside a closing ancestor: %s, want InvalidStateError false false", got)
	}
}

func TestAPopoverClosesAsItsTypeChangesOrItLeavesThePage(t *testing.T) {
	s := run(t, nested)
	script := `(() => {
		const outer = document.getElementById("outer"), odd = document.getElementById("odd");
		outer.showPopover();
		outer.popover = "manual";
		const retyped = outer.matches(":popover-open");
		odd.showPopover();
		seen.length = 0;
		odd.remove();
		return [retyped, odd.matches(":popover-open"), seen.join(",")].join(" / ");
	})()`
	if got := s.eval(script); got != "false / false / " {
		t.Errorf("retyped open, removed open, events on removal: %s, want false / false / (none)", got)
	}
}

func TestShowModalClosesTheOpenAutoPopovers(t *testing.T) {
	s := run(t, nested)
	script := `(() => {
		const outer = document.getElementById("outer");
		outer.showPopover();
		seen.length = 0;
		document.getElementById("d").showModal();
		return [outer.matches(":popover-open"), seen.join(",")].join(" / ");
	})()`
	if got := s.eval(script); got != "false / closed outer" {
		t.Errorf("open after showModal, events: %s, want false / closed outer", got)
	}
}

func TestAnAutoPopoverInsideAHintKeepsItOpen(t *testing.T) {
	s := run(t, `<div id="hint" popover="hint">hint<div id="auto" popover>auto</div></div>`)
	script := `(() => {
		const hint = document.getElementById("hint"), auto = document.getElementById("auto");
		hint.showPopover();
		auto.showPopover();
		return [hint.matches(":popover-open"), auto.matches(":popover-open")].join(" ");
	})()`
	if got := s.eval(script); got != "true true" {
		t.Errorf("hint and the auto inside it: %s, want true true", got)
	}
}

func TestAModalDialogInsideAPopoverKeepsItOpen(t *testing.T) {
	s := run(t, `<div id="outer" popover>outer<dialog id="d">dialog</dialog></div>
		<div id="other" popover>other</div>`)
	script := `(() => {
		const outer = document.getElementById("outer");
		outer.showPopover();
		document.getElementById("d").showModal();
		return outer.matches(":popover-open");
	})()`
	if got := s.eval(script); got != "true" {
		t.Errorf("the popover a modal dialog opens in: open %s, want true", got)
	}
}
