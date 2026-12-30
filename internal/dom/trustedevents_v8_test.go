//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/light/internal/dom"
)

// TestTheEventsOfLightAreTrusted has a page hear what light tells it of: each is trusted, as in
// Chrome 158, and what the page sends itself is not.
func TestTheEventsOfLightAreTrusted(t *testing.T) {
	const page = `<!DOCTYPE html><script>
		const seen = {};
		const hear = (target, ...types) => {
			for (const type of types) target.addEventListener(type, (e) => { seen[type] = e.isTrusted; });
		};
		hear(document, "readystatechange", "DOMContentLoaded");
		hear(window, "load", "pageshow", "hashchange");
	</script><body><dialog id="d"></dialog><div id="p" popover></div><button id="b">b</button>`
	for name, c := range map[string]struct{ script, hears string }{
		"the document's": {``, "readystatechange DOMContentLoaded load pageshow"},
		"an address's":   {`location.hash = "a"`, "hashchange"},
		"a dialog's": {
			`hear(d, "beforetoggle", "toggle", "cancel", "close"); d.showModal(); d.requestClose()`,
			"beforetoggle toggle cancel close",
		},
		"a popover's": {`hear(p, "beforetoggle", "toggle"); p.showPopover()`, "beforetoggle toggle"},
		"an answer's": {
			`const x = new XMLHttpRequest(); hear(x, "readystatechange", "loadstart", "load", "loadend");
				delete seen.readystatechange; x.open("GET", "/answer"); x.send()`,
			"readystatechange loadstart load loadend",
		},
		"an answer's that failed": {
			`const x = new XMLHttpRequest(); hear(x, "error"); x.open("GET", "/none"); x.send()`,
			"error",
		},
		"one's called off": {
			`const x = new XMLHttpRequest(); hear(x, "abort"); x.open("GET", "/answer"); x.send(); x.abort()`,
			"abort",
		},
		"an animation's": {`const a = p.animate([], 1); hear(a, "finish"); a.finish()`, "finish"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, page)
			s.answers["https://site.test/answer"] = dom.Response{Status: 200, Body: []byte("answered")}
			s.answers["https://site.test/none"] = dom.Response{Err: errors.New("no way there")}

			s.eval(`(() => {` + c.script + `})(); 0`)

			all := `"` + c.hears + `".split(" ").every((type) => type in seen)`
			s.frames("the events", func() bool { return s.eval(all) == "true" })
			assert.Empty(t, s.eval(`"`+c.hears+`".split(" ").filter((type) => !seen[type]).join()`), "not trusted")
		})
	}
}

func TestAnErrorThatNothingCaughtIsTrusted(t *testing.T) {
	s := run(t, `<script>let heard = "";
		addEventListener("error", (e) => { heard += e.isTrusted; e.preventDefault(); });
		setTimeout(() => { throw new Error("mine"); }, 0);</script>`)

	s.frames("the error", func() bool { return s.eval(`heard`) != "" })
	assert.Equal(t, "true", s.eval(`heard`))
}

// TestWhatAScriptSendsIsNotTrusted: nor is an event of light's that it sends once more.
func TestWhatAScriptSendsIsNotTrusted(t *testing.T) {
	s := run(t, `<body><button id="b">b</button><dialog id="d"></dialog>`)

	got := s.eval(`(() => {
		const said = [];
		b.addEventListener("click", (e) => said.push(e.isTrusted));
		b.addEventListener("beforetoggle", (e) => said.push(e.isTrusted));
		let kept;
		d.addEventListener("beforetoggle", (e) => { kept = e; });
		b.click();
		b.dispatchEvent(new Event("click"));
		d.show();
		b.dispatchEvent(kept);
		return [...said, kept.isTrusted].join();
	})()`)

	assert.Equal(t, "false,false,false,false", got)
}
