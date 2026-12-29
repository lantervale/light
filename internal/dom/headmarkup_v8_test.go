//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestMarkupPutInAHeadIsAllThere has what does not belong in a head put there by a script. The answers
// are Chrome 159's.
func TestMarkupPutInAHeadIsAllThere(t *testing.T) {
	for script, want := range map[string]string{
		`head.insertAdjacentHTML("beforeend", "<b>x</b> y")`:             "<title>t</title><b>x</b> y",
		`head.insertAdjacentHTML("afterbegin", "<title>u</title><p>")`:   "<title>u</title><p></p><title>t</title>",
		`head.insertAdjacentHTML("beforeend", "<head><i></i></head>")`:   "<title>t</title><i></i>",
		`head.innerHTML = " <style>a{}</style><meta><!--c--><td>c</td>"`: " <style>a{}</style><meta><!--c-->c",
		`head.innerHTML = "<body><p>x"`:                                  "<p>x</p>",
	} {
		s := run(t, "")

		got := s.eval(`(() => {
			const made = new DOMParser().parseFromString("<title>t</title>", "text/html"), head = made.head;
			` + script + `;
			return head.innerHTML;
		})()`)

		assert.Equal(t, want, got, script)
	}
}

// TestNoMarkupIsPutBesideTheRoot has the errors of Chrome 159, and what is left of the document.
func TestNoMarkupIsPutBesideTheRoot(t *testing.T) {
	const refused = "NoModificationAllowedError"
	for script, want := range map[string]string{
		`root.insertAdjacentHTML("beforebegin", "<b></b>")`:                       refused,
		`root.insertAdjacentHTML("afterend", "<b></b>")`:                          refused,
		`root.outerHTML = "<b></b>"`:                                              refused,
		`made.createElement("p").insertAdjacentHTML("afterend", "<b></b>")`:       refused,
		`made.createElement("p").outerHTML = "<b></b>"`:                           "nothing",
		`made.createElement("p").insertAdjacentHTML("afterbegin", "<b></b>")`:     "nothing",
		`made.createElement("p").insertAdjacentHTML("somewhere else", "<b></b>")`: "SyntaxError",
	} {
		s := run(t, "")

		got := s.eval(`(() => {
			const made = new DOMParser().parseFromString("", "text/html"), root = made.documentElement;
			let thrown = "nothing";
			try { ` + script + ` } catch (error) { thrown = error.name }
			return made.childNodes.length === 1 && made.firstChild === root ? thrown : "another root";
		})()`)

		assert.Equal(t, want, got, script)
	}
}
