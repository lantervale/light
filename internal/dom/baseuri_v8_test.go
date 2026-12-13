//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The document's base URL follows its first base element with an href as
// the script changes it, in the same task: inserted, its href changed
// (read against the document's address, not the base before), removed.
func TestTheBaseURLFollowsTheBaseElementInTheSameTask(t *testing.T) {
	s := run(t, `<!DOCTYPE html><body><p id="p">p</p>`)
	got := s.eval(`(() => { const seen = [document.baseURI];
		const b = document.createElement("base"); b.href = "https://other.test/a/"; document.head.appendChild(b);
		seen.push(document.baseURI, document.getElementById("p").baseURI);
		b.setAttribute("href", "/b/"); seen.push(document.baseURI);
		const first = document.createElement("base"); first.href = "https://first.test/"; document.head.prepend(first);
		seen.push(document.baseURI);
		first.removeAttribute("href"); seen.push(document.baseURI);
		b.remove(); first.remove(); seen.push(document.baseURI);
		return seen.join(" ") })()`)
	assert.Equal(t, "https://site.test/dir/page.html?q=1#top https://other.test/a/ https://other.test/a/ "+
		"https://site.test/b/ https://first.test/ https://site.test/b/ https://site.test/dir/page.html?q=1#top", got)
}

// Reading the base URL leaves the page's own querySelector alone: a page
// that wraps or replaces it sees no call from light, and the base URL
// stays right.
func TestTheBaseURLAsksNothingOfThePagesQuerySelector(t *testing.T) {
	s := run(t, `<!DOCTYPE html><head><base href="https://other.test/a/"></head><body>`)
	got := s.eval(`(() => { let calls = 0; const own = Document.prototype.querySelector;
		Document.prototype.querySelector = function (...args) { calls++; return own.apply(this, args) };
		document.querySelector = () => null;
		const read = [document.baseURI, document.body.baseURI, new URL("x", document.baseURI).href];
		return read.concat(calls).join(" ") })()`)
	assert.Equal(t, "https://other.test/a/ https://other.test/a/ https://other.test/a/x 0", got)
}
