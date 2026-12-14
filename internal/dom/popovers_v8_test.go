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
