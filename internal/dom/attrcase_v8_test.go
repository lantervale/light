//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestAttrFindsAnAttributeInCapitalsByTheKindOfItsElement(t *testing.T) {
	const mathML = `"http://www.w3.org/1998/Math/MathML"`
	const xhtml = `"http://www.w3.org/1999/xhtml"`

	s := run(t, `<style>.x::before { content: attr(RESULT, "none"); }</style><body>
		<script>
			function shown(element) {
				element.setAttribute("class", "x");
				element.setAttributeNS("", "RESULT", "found");
				document.body.appendChild(element);

				return getComputedStyle(element, "::before").content;
			}

			function madeAsXML(namespace, name) {
				const made = document.implementation.createDocument(null, "root");

				return made.createElementNS(namespace, name);
			}
		</script>`)

	for _, c := range []struct{ name, script, want string }{
		{"an HTML element", `shown(document.createElement("p"))`, `"none"`},
		{"a MathML element", `shown(document.createElementNS(` + mathML + `, "math"))`, `"found"`},
		{"an HTML element of an XML document put in an HTML page", `shown(madeAsXML(` + xhtml + `, "p"))`, `"none"`},
		{"a MathML element of an XML document put in an HTML page", `shown(madeAsXML(` + mathML + `, "math"))`, `"found"`},
		{"an element of no namespace", `shown(document.createElementNS(null, "thing"))`, `"found"`},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s shows %s, not %s", c.name, got, c.want)
		}
	}
	s.quiet()
}
