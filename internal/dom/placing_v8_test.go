//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestAnInsertionRefusedMovesNothingAndOneAcceptedLeavesTheOldParent(t *testing.T) {
	s := run(t, `<div id="outer"><div id="inner"></div></div><div id="beside"></div>`)
	script := `(() => {
		let thrown = "none";
		try { inner.appendChild(outer); } catch (e) { thrown = e.name; }
		const said = [thrown, outer.parentNode === document.body, inner.parentNode === outer];
		beside.appendChild(inner);
		said.push(inner.parentNode === beside, outer.childNodes.length);
		return said.join();
	})()`
	if got := s.eval(script); got != "HierarchyRequestError,true,true,true,0" {
		t.Errorf("an insertion refused, then a move: %s", got)
	}
	s.quiet()
}
