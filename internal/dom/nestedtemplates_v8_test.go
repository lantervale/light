//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// TestATemplateKeepsWhatItsNestedTemplatesHold reads a template in what another
// holds and lets it go, as frameworks do before they copy it once more.
func TestATemplateKeepsWhatItsNestedTemplatesHold(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<body><template id="outer"><template><i>x</i><template>y</template></template></template><script>
		const outer = document.getElementById("outer"), apart = outer.cloneNode(true);
		let gone = [];
		function look(template) {
			const nested = template.content.firstChild, inner = nested.content.lastChild;
			gone.push(new WeakRef(nested), new WeakRef(inner));
		}
		look(outer), look(apart);
		const told = (template) => {
			const nested = template.content.firstChild;
			return nested.innerHTML + " " + nested.content.lastChild.content.textContent;
		};</script>`, dom.Host{Budget: waitAtMost})
	s.frames("what the scripts read to be let go", func() bool {
		s.eval(`new Array(1e6).fill(0).length`)
		s.rt.Sweep()

		return s.eval(`String(gone.every((ref) => ref.deref() === undefined))`) == "true"
	})
	s.rt.Sweep()

	want := "<i>x</i><template>y</template> y"
	if got := s.eval(`told(outer)`); got != want {
		t.Errorf("the template of the page holds %q, want %q", got, want)
	}
	if got := s.eval(`told(apart)`); got != want {
		t.Errorf("the one out of the page holds %q, want %q", got, want)
	}
	s.quiet()
}

func TestATemplateIsNotPutInWhatItHolds(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<body><div id="round"><template id="outer"><template></template></template></div><script>
		const outer = document.getElementById("outer"), nested = outer.content.firstChild;
		const refused = (put) => { try { put(); return "let through"; } catch (error) { return error.name; } };
		</script>`, dom.Host{})

	for _, put := range []string{
		`outer.content.append(outer)`,
		`nested.content.append(outer)`,
		`nested.content.append(round)`,
		`outer.content.insertBefore(outer, nested)`,
	} {
		if got := s.eval(`refused(() => ` + put + `)`); got != "HierarchyRequestError" {
			t.Errorf("%s is %s", put, got)
		}
	}
	if got := s.eval(`refused(() => nested.content.append(outer.content))`); got != "HierarchyRequestError" {
		t.Errorf("what a template holds, put in one of its own, is %s", got)
	}
	got := s.eval(`outer.append(outer.content), [outer.firstChild === nested, outer.content.childNodes.length].join()`)
	if got != "true,0" {
		t.Errorf("what it holds put under it is %s", got)
	}
	s.quiet()
}
