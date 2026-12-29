//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/webdom"
)

const replacedPage = `<!DOCTYPE html><html lang="en" class="old"><head><style>
body.wide { padding-left: 40px; }
.fresh p { padding-left: 7px; }
</style></head><body class="wide" title="first" data-old><p id="gone">Old</p><script>
const first = document.body, heard = [];
const other = (markup) => {
  const made = document.createElement("body");
  made.innerHTML = markup;
  return made;
};
const shown = (id) => {
  const box = document.getElementById(id).getBoundingClientRect();
  return box.width > 0 && box.height > 0;
};
</script></body></html>`

func TestABodyAScriptPutsInPlaceOfTheOldIsShown(t *testing.T) {
	for name, replace := range map[string]string{
		"replaceWith":           `document.body.replaceWith(made)`,
		"replaceChild":          `document.documentElement.replaceChild(made, document.body)`,
		"document.body":         `document.body = made`,
		"taken out, then put":   `document.body.remove(); document.documentElement.append(made)`,
		"put, then the old out": `document.body.before(made); first.remove()`,
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, replacedPage)

			s.eval(`(() => { const made = other('<p id="new">New</p>'); made.id = "b"; ` + replace + `; return 1; })()`)
			s.layout()

			body := s.page.Doc.Body()
			assert.Equal(t, "New", body.Text())
			assert.Equal(t, "b", body.ID())
			class, _ := body.Attr("class")
			assert.Empty(t, class, "the old one's class went with it")
			attributes := slices.Collect(webdom.AttributesOf(body))
			assert.Len(t, attributes, 1, "and its attributes, but the new one's id")
			assert.Equal(t, "true 0px", s.eval(`shown("new") + " " + getComputedStyle(document.body).paddingLeft`))
		})
	}
}

func TestABodyPutBackIsShownAsItWas(t *testing.T) {
	s := run(t, replacedPage)

	s.eval(`document.body.replaceWith(other("<p>New</p>")); first.append("more"); document.body.replaceWith(first)`)
	s.layout()

	assert.Contains(t, s.page.Doc.Body().Text(), "Old")
	assert.Contains(t, s.page.Doc.Body().Text(), "more")
	said := s.eval(`[shown("gone"), getComputedStyle(first).paddingLeft, first.title].join(" ")`)
	assert.Equal(t, "true 40px first", said)
}

func TestAPageWithoutItsBodyShowsNothing(t *testing.T) {
	s := run(t, replacedPage)

	s.eval(`document.body.remove()`)
	s.layout()

	assert.Empty(t, s.page.Doc.Body().Text())
	assert.Equal(t, "null", s.eval(`String(document.body)`))
}

func TestTheBodyOfADocumentIsABody(t *testing.T) {
	s := run(t, replacedPage)

	got := s.eval(`(() => {
		const thrown = (given) => { try { document.body = given; return "none"; } catch (e) { return e.name; } };
		const refused = [null, "text", document.createElement("div"), document.createTextNode("a")].map(thrown);
		document.body = first;
		const same = document.body === first;
		first.remove();
		document.body = other("<p>New</p>");
		return [...refused, same, document.documentElement.lastChild.textContent].join(" ");
	})()`)

	assert.Equal(t, "HierarchyRequestError TypeError HierarchyRequestError TypeError true New", got)
}

func TestAnHTMLElementPutInPlaceOfTheOldIsShown(t *testing.T) {
	s := run(t, replacedPage)

	s.eval(`(() => {
		const made = document.createElement("html");
		made.className = "fresh";
		made.append(document.createElement("head"), other('<p id="new">New</p>'));
		document.documentElement.replaceWith(made);
		return 1;
	})()`)
	s.layout()

	assert.Equal(t, "New", s.page.Doc.Body().Text())
	class, _ := s.page.Doc.HTML().Attr("class")
	assert.Equal(t, "fresh", class)
	_, lang := s.page.Doc.HTML().Attr("lang")
	assert.False(t, lang, "the old one's lang went with it")
	assert.Equal(t, "true", s.eval(`shown("new")`))
}

func TestANewBodyHearsWhatHappensInIt(t *testing.T) {
	s := run(t, replacedPage)

	s.eval(`(() => {
		const made = other('<button id="new">Press</button>');
		made.addEventListener("click", (e) => heard.push("click " + e.target.id));
		first.addEventListener("click", () => heard.push("old"));
		document.body.replaceWith(made);
		document.getElementById("new").click();
		return 1;
	})()`)

	assert.Equal(t, "click new", s.eval(`heard.join(",")`))
}

func TestARowGoesBeforeTheOneAScriptNames(t *testing.T) {
	const rows = `const table = document.body.appendChild(document.createElement("table"));
		const row = (id) => {
			const made = document.createElement("tr");
			made.id = id;
			made.innerHTML = "<td>" + id + "</td>";
			return made;
		};
		const top = (n) => n.getBoundingClientRect().top;
		const down = () => [...table.querySelectorAll("tr, caption")].sort((a, b) => top(a) - top(b))
			.map((n) => n.id).join(" ");`

	for _, c := range []struct{ name, change, want string }{
		{"first", `table.append(row("a")); table.prepend(row("b"))`, "b a"},
		{"in the middle", `table.append(row("a"), row("c")); table.insertBefore(row("b"), table.lastChild)`, "a b c"},
		{"last", `table.append(row("a")); table.append(row("b"))`, "a b"},
		{"moved up", `table.append(row("a"), row("b"), row("c")); table.prepend(table.lastChild)`, "c a b"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, `<!DOCTYPE html><body>`)

			got := s.eval(`(() => { ` + rows + c.change + `; return down(); })()`)

			assert.Equal(t, c.want, got)
		})
	}
}
