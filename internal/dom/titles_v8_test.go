//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestADocumentOfAScriptIsCalledByItsOwnTitle has the answers of Chrome 159.
func TestADocumentOfAScriptIsCalledByItsOwnTitle(t *testing.T) {
	const svg = `<svg xmlns='http://www.w3.org/2000/svg'>`
	s := run(t, "")
	for _, c := range []struct{ kind, source, want string }{
		{"text/html", "<title> a  b </title>", "a b"},
		{"text/html", "<svg><title>picture</title></svg>", ""},
		{"text/html", "<body><svg><title>picture</title></svg><title>page</title>", "page"},
		{"text/html", "<title></title><title>second</title>", ""},
		{"image/svg+xml", svg + "<g/><title>picture</title></svg>", "picture"},
		{"image/svg+xml", svg + "<g><title>part</title></g></svg>", ""},
	} {
		got := s.eval(`new DOMParser().parseFromString("` + c.source + `", "` + c.kind + `").title`)

		assert.Equal(t, c.want, got, c.source)
	}

	named := s.eval(`(() => {
		const made = new DOMParser().parseFromString("<svg><title>picture</title></svg>", "text/html");
		made.title = "page";
		return made.title + made.querySelector("svg title").textContent;
	})()`)
	assert.Equal(t, "pagepicture", named)
}

// TestAShadowRootIsNeitherCopiedNorAdopted has the answers of Chrome 159.
func TestAShadowRootIsNeitherCopiedNorAdopted(t *testing.T) {
	s := run(t, "")
	s.eval(`(() => {
		window.root = document.createElement("div").attachShadow({ mode: "open" });
		root.innerHTML = "<b></b>";
	})()`)
	for script, want := range map[string]string{
		"root.cloneNode()":                "NotSupportedError",
		"root.cloneNode(true)":            "NotSupportedError",
		"document.importNode(root, true)": "NotSupportedError",
		"document.adoptNode(root)":        "HierarchyRequestError",
	} {
		got := s.eval(`(() => { try { ` + script + `; return "done" } catch (error) { return error.name } })()`)

		assert.Equal(t, want, got, script)
	}

	assert.Equal(t, "B", s.eval(`(() => {
		const range = document.createRange();
		range.selectNodeContents(root);
		return range.cloneContents().firstChild.nodeName;
	})()`), "what it holds is copied as ever")
}
