//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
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
