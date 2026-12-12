//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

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
