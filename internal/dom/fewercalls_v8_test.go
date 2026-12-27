//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

//nolint:lll // a script is one line of its table
func TestANodeSaysItsDocumentAsItGoesFromOneToAnother(t *testing.T) {
	s := run(t, `<div id="box"><p id="para"><b>bold</b></p></div>
		<script>
			const other = document.implementation.createHTMLDocument("other");
			const moved = document.getElementById("para");
			const bold = moved.firstChild;
			const owners = () => [moved, bold].map((node) => node.ownerDocument === document ? "page" : node.ownerDocument === other ? "other" : "none").join();
		</script>`)
	for _, c := range []struct{ name, script, want string }{
		{"where it was made", `owners()`, "page,page"},
		{"put in the other's body", `other.body.append(moved); owners()`, "other,other"},
		{"put back", `box.append(moved); owners()`, "page,page"},
		{"adopted", `other.adoptNode(moved); owners()`, "other,other"},
		{"adopted back, in no place", `document.adoptNode(moved); owners()`, "page,page"},
		{"put in the other itself", `other.documentElement.remove(); other.append(moved); owners()`, "other,other"},
		{"put back through a fragment", `(() => { const part = document.createDocumentFragment(); part.append(moved); const within = owners(); box.append(part); return within + " " + owners(); })()`, "page,page page,page"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}

func TestAnElementOfThePageIsUpgradedOnceAScriptMadeADocument(t *testing.T) {
	s := run(t, `<div id="box"></div>
		<script>
			customElements.define("own-thing", class extends HTMLElement { connectedCallback() { this.told = "yes"; } });
			const other = document.implementation.createHTMLDocument("other");
			const toldOf = (at) => String(at.querySelector("own-thing").told);
		</script>`)
	for _, c := range []struct{ name, script, want string }{
		{"in the page", "box.innerHTML = `<own-thing></own-thing>`; toldOf(document)", "yes"},
		{"in the other document", "other.body.innerHTML = `<own-thing></own-thing>`; toldOf(other)", "undefined"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}

//nolint:lll // a script is one line of its table
func TestWhatHoldsANodeIsAskedAgainOnceThePageChanged(t *testing.T) {
	s := run(t, `<div id="a"><div id="b"><i id="under">x</i></div></div><div id="c"></div>
		<script>
			const deep = document.getElementById("under");
			const holders = () => [document.body, a, b, deep, c, document].map((node) => Number(node.contains(deep))).join("");
		</script>`)
	for _, c := range []struct{ name, script, want string }{
		{"where it is", `holders()`, "111101"},
		{"twice", `holders() + holders()`, "111101111101"},
		{"moved", `holders(); c.append(b); holders()`, "101111"},
		{"moved with its own", `holders(); a.append(deep); holders()`, "110101"},
		{"taken out", `holders(); deep.remove(); holders()`, "000100"},
		{"in a tree that is nowhere", `(() => { const top = document.createElement("div"); top.append(deep); return String(top.contains(deep)) + top.contains(deep) + top.contains(top) + deep.contains(top) + deep.contains(top); })()`, "truetruetruefalsefalse"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
	s.quiet()
}
