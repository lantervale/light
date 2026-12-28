//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"slices"
	"testing"

	"github.com/lantervale/light/internal/dom"
)

func TestAnElementIsAGlobalByItsIdForAsLongAsItIsThere(t *testing.T) {
	s := run(t, `<div id="container"></div><div id="other"></div>`)
	script := `(() => {
		const said = [container.id, typeof nothing, "other" in window];
		other.remove();
		said.push(window.other === undefined, typeof other);
		const made = document.createElement("p");
		made.id = "late";
		document.body.append(made);
		said.push(late === made);
		return said.join();
	})()`
	if got := s.eval(script); got != "container,undefined,true,true,undefined,true" {
		t.Errorf("the elements as globals: %s", got)
	}
	s.quiet()
}

func TestAGlobalNameIsTheFrameOfThatNameBeforeTheElementOfThatID(t *testing.T) {
	s, _ := framedPage(t, `<iframe id="f" name="kid" srcdoc="x"></iframe><p id="kid"></p><p id="only"></p><p id="0"></p>`,
		dom.Host{})
	script := `(() => [kid === frames[0], kid === document.getElementById("f").contentWindow, only.id,
		window[0] === frames[0], typeof nowhere, "kid" in window, "only" in window].join())()`
	if got := s.eval(script); got != "true,true,only,true,undefined,true,true" {
		t.Errorf("the frame and the elements as globals: %s", got)
	}
	s.quiet()
}

func TestOnlyTheNameOfAFrameIsAskedOfTheBrowser(t *testing.T) {
	s, windows := framedPage(t, `<iframe name="kid" srcdoc="x"></iframe><p id="only"></p>`, dom.Host{})
	windows.asked = nil

	s.eval(`(() => {
		for (let i = 0; i < 100; i++) only.append(document.createElement("span"));
		return [typeof nowhere, "missing" in window].join();
	})()`)
	if len(windows.asked) != 0 {
		t.Errorf("an element's name and an unknown one asked the browser for %q", windows.asked)
	}

	s.eval(`String(kid === frames[0])`)
	if !slices.Contains(windows.asked, "kid") {
		t.Errorf("a frame's name asked the browser for %q", windows.asked)
	}
	s.quiet()
}

func TestAGlobalNameFollowsTheFramesAScriptChanges(t *testing.T) {
	s, _ := framedPage(t, `<iframe id="f" srcdoc="x"></iframe><p id="kid"></p>`, dom.Host{})
	script := `(() => {
		const f = document.getElementById("f"), p = document.getElementById("kid");
		const says = () => kid === p ? "element" : kid === f.contentWindow ? "frame" : "neither";
		const said = [says()];
		f.name = "kid";
		said.push(says());
		f.setAttribute("name", "other");
		said.push(says());
		f.setAttribute("name", "kid");
		said.push(says());
		f.removeAttribute("name");
		said.push(says());
		f.name = "kid";
		f.remove();
		said.push(says());
		document.body.append(f);
		said.push(says());
		return said.join();
	})()`
	if got := s.eval(script); got != "element,frame,element,frame,element,element,frame" {
		t.Errorf("the name of a frame and of an element, as the frame changes: %s", got)
	}
	s.quiet()
}

func TestANodeRemovedLeavesItsParentAndOneWithoutParentStaysSo(t *testing.T) {
	s := run(t, `<div id="container"><p></p><p></p><b></b></div>`)
	script := `(() => {
		const said = [];
		const b = container.lastChild;
		b.remove();
		said.push(b.parentNode === null, container.children.length, container.lastChild.tagName);
		b.remove();
		const made = document.createElement("i");
		made.remove();
		said.push(b.parentNode === null, made.parentNode === null, container.children.length);
		return said.join();
	})()`
	if got := s.eval(script); got != "true,2,P,true,true,2" {
		t.Errorf("the removals: %s", got)
	}
	s.quiet()
}
