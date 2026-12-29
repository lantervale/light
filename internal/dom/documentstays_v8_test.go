//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// TestADocumentStaysForANodeAScriptHolds lets go of a document a script parsed,
// but for one node taken out of it, as pages do that read markup of their own.
func TestADocumentStaysForANodeAScriptHolds(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<body><script>
		var held = null, gone = null;
		function part() {
			const parsed = new DOMParser().parseFromString("<p class='k'>x</p><template><b>y</b></template>", "text/html");
			held = parsed.querySelector("p");
			held.remove();
			gone = new WeakRef(parsed);
		}
		part();</script>`, dom.Host{Budget: waitAtMost})
	s.frames("the document to be let go", func() bool {
		s.eval(`new Array(1e6).fill(0).length`)
		s.rt.Sweep()

		return s.eval(`String(gone.deref() === undefined)`) == "true"
	})
	s.rt.Sweep()

	got := s.eval(`[held.matches("p.k"), held.innerHTML, held.cloneNode(true).outerHTML].join()`)
	if want := `true,x,<p class="k">x</p>`; got != want {
		t.Errorf("the node held says %q, want %q", got, want)
	}
	got = s.eval(`(() => {
		const again = held.ownerDocument;
		return [again !== document, again.contentType, again.querySelector("template").content.textContent].join();
	})()`)
	if want := "true,text/html,y"; got != want {
		t.Errorf("its document says %q, want %q", got, want)
	}
	s.quiet()
}
