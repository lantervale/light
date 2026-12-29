//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestADetailsTellsWhenItOpens has scripts open a details, or make one that is open, in each way
// they can. Chrome 158 told the same of each.
func TestADetailsTellsWhenItOpens(t *testing.T) {
	const page = `<!DOCTYPE html><body><details id="d" open><summary>s</summary></details><script>
		const heard = [], kept = [];
		let told = false;
		d.addEventListener("toggle", () => { told = true; }, { once: true });
		const hear = (details) => {
			details.addEventListener("toggle", (e) => heard.push(e.oldState + ">" + e.newState + " " + e.isTrusted));
			kept.push(details);
			return details;
		};
		const fresh = () => hear(document.createElement("details"));
		const holding = (made, markup) => { made.innerHTML = markup; return made; };
		const open = "<p></p><details open></details>";
	</script>`

	for _, c := range []struct{ name, script, want string }{
		{"its property", `fresh().open = true`, "closed>open true"},
		{"three changes at once", `const n = fresh(); n.open = true; n.open = false; n.open = true`, "closed>open true"},
		{"opened and closed at once", `const n = fresh(); n.open = true; n.open = false`, "closed>closed true"},
		{"another value of its attribute", `hear(d).setAttribute("open", "again")`, ""},
		{"an attribute of a node", `fresh().setAttributeNode(document.createAttribute("open"))`, "closed>open true"},
		{"with no namespace said", `fresh().setAttributeNS(null, "open", "")`, "closed>open true"},
		{"a copy", `hear(d.cloneNode(true))`, "closed>open true"},
		{"markup", `hear(holding(document.createElement("div"), open).lastChild)`, "closed>open true"},
		{"markup in a template", `hear(holding(document.createElement("template"), open).content.lastChild)`,
			"closed>open true"},
		{"markup beside", `d.insertAdjacentHTML("afterend", open); hear(d.nextSibling.nextSibling)`, "closed>open true"},
		{"a parsed document", `hear(new DOMParser().parseFromString(open, "text/html").querySelector("details"))`,
			"closed>open true"},
		{"none for one closed", `hear(holding(document.createElement("div"), "<details></details>").firstChild)`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, page)
			s.frames("what the page itself has open is told", func() bool { return s.eval(`String(told)`) == "true" })

			s.eval(`(() => { ` + c.script + `; setTimeout(() => { window.later = true; }, 0); })()`)

			s.frames("a later task", func() bool { return s.eval(`String(window.later)`) == "true" })
			assert.Equal(t, c.want, s.eval(`heard.join()`))
			s.quiet()
		})
	}
}
