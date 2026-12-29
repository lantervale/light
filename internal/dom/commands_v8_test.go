//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// TestAButtonGivesItsCommand clicks the button, and has what its target hears and becomes. The
// answers are Chrome 158's.
func TestAButtonGivesItsCommand(t *testing.T) {
	const (
		popover = `<div id="t" popover></div>`
		dialog  = `<dialog id="t"></dialog>`
		opened  = `<dialog id="t" open></dialog>`
		plain   = `<div id="t"></div>`
	)
	const ask = `(() => {
		const button = document.querySelector("button"), target = document.getElementById("t"), said = [];
		target.addEventListener("command", (e) => {
			said.push([e.command, e.source.id, e.bubbles, e.cancelable, e.composed, e.isTrusted].join(" "));
			if (target.dataset.refuses) e.preventDefault();
		});
		addEventListener("submit", (e) => { e.preventDefault(); said.push("submit"); });
		button.click();
		if (target.matches(":popover-open")) said.push("shown");
		if (target.open) said.push(target.matches(":modal") ? "modal" : "open");
		if (target.returnValue) said.push("says " + target.returnValue);
		return said.join(", ");
	})()`
	button := func(command, more string) string {
		return `<button id="b" commandfor="t" command="` + command + `" ` + more + `></button>`
	}
	const told = " b false true true true"

	for name, c := range map[string]struct{ page, want string }{
		"a popover shows":             {button("show-popover", "") + popover, "show-popover" + told + ", shown"},
		"in any case":                 {button("Toggle-Popover", "") + popover, "toggle-popover" + told + ", shown"},
		"one that is hidden hides":    {button("hide-popover", "") + popover, "hide-popover" + told},
		"a popover knows no dialog's": {button("show-modal", "") + popover, ""},
		"a dialog opens":              {button("show-modal", "") + dialog, "show-modal" + told + ", modal"},
		"a dialog closes":             {button("close", `value="v"`) + opened, "close" + told + ", says v"},
		"a dialog is asked to close":  {button("request-close", `value="v"`) + opened, "request-close" + told + ", says v"},
		"a dialog hears a popover's":  {button("show-popover", "") + dialog, "show-popover" + told},
		"any element hears that":      {button("show-popover", "") + plain, "show-popover" + told},
		"but no dialog's":             {button("close", "") + plain, ""},
		"a command of the page's own": {button("--mine", "") + plain, "--mine" + told},
		"one that nobody knows":       {button("mine", "") + popover, ""},
		"one that is refused": {
			button("show-popover", "") + `<div id="t" popover data-refuses="1"></div>`,
			"show-popover" + told,
		},
		"a disabled button": {button("show-popover", "disabled") + popover, ""},
		"a popover's target where the command is unknown": {
			button("mine", `popovertarget="t"`) + popover,
			"shown",
		},
		"in a form, of no type": {"<form>" + button("show-popover", "") + "</form>" + popover, ""},
		"in a form, a plain button": {
			"<form>" + button("show-popover", `type="button"`) + "</form>" + popover,
			"show-popover" + told + ", shown",
		},
		"in a form, one that sends it": {"<form>" + button("show-popover", `type="submit"`) + "</form>" + popover, "submit"},
	} {
		t.Run(name, func(t *testing.T) {
			s := &scripted{t: t}
			s.start(c.page, dom.Host{Budget: waitAtMost})
			if got := s.eval(ask); got != c.want {
				t.Errorf("it is\n     %s\nwant %s", got, c.want)
			}
			s.quiet()
		})
	}
}

// TestAButtonsCommandIsRead has what a script reads of it.
func TestAButtonsCommandIsRead(t *testing.T) {
	const page = `<button id="b"></button><div id="t" popover></div>`

	for script, want := range map[string]string{
		`b.command`:                                                 "",
		`b.command = "Show-Modal"; b.command`:                       "show-modal",
		`b.command = "--Mine"; b.command`:                           "--Mine",
		`b.command = "mine"; b.command + b.getAttribute("command")`: "mine",
		`b.commandForElement = t; String(b.commandForElement === t) + b.getAttribute("commandfor")`: "true",
		`b.commandForElement = t; b.commandForElement = null; b.hasAttribute("commandfor")`:         "false",
		`b.setAttribute("commandfor", "t"); b.commandForElement.id`:                                 "t",
		`try { b.commandForElement = "t" } catch (e) { e.name }`:                                    "TypeError",
		`new CommandEvent("command", { command: "--x", source: b }).source.id`:                      "b",
		`try { new CommandEvent("command", { source: "b" }) } catch (e) { e.name }`:                 "TypeError",
	} {
		s := &scripted{t: t}
		s.start(page, dom.Host{Budget: waitAtMost})
		if got := s.eval(script); got != want {
			t.Errorf("%s\n     %s\nwant %s", script, got, want)
		}
		s.quiet()
	}
}
