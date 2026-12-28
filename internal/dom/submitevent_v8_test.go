//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const refusing = `<form id="f"><button id="go">Go</button></form><script>
	const go = document.getElementById("go");
	const refused = (make) => { try { make(); return "taken"; } catch (error) { return error.name; } };
</script>`

func TestAnEventIsMadeWithItsType(t *testing.T) {
	s := run(t, refusing)
	for _, name := range []string{"Event", "CustomEvent", "UIEvent", "MouseEvent", "KeyboardEvent", "FocusEvent",
		"InputEvent", "SubmitEvent", "PopStateEvent", "HashChangeEvent", "ToggleEvent", "MessageEvent"} {
		got := s.eval(`[refused(() => new ` + name + `()), new ` + name + `(undefined).type].join()`)

		assert.Equal(t, "TypeError,undefined", got, name)
	}
}

func TestASubmitEventsSubmitterIsAnElement(t *testing.T) {
	s := run(t, refusing)
	for script, want := range map[string]string{
		`refused(() => new SubmitEvent("x", { submitter: "go" }))`:                                "TypeError",
		`refused(() => new SubmitEvent("x", { submitter: document }))`:                            "TypeError",
		`new SubmitEvent("x", { submitter: go }).submitter === go`:                                "true",
		`["submitter", "other"].map((k) => new SubmitEvent("x", { [k]: null }).submitter).join()`: ",",
	} {
		assert.Equal(t, want, s.eval(script), script)
	}
}

// As in Chrome, though its event may say it is composed.
func TestASubmitStaysInItsShadowTree(t *testing.T) {
	s := run(t, refusing)

	assert.Equal(t, "root,root", s.eval(`
		const heard = [];
		const root = document.body.appendChild(document.createElement("div")).attachShadow({ mode: "open" });
		root.innerHTML = '<form><button>Go</button></form>';
		root.addEventListener("submit", (event) => { heard.push("root"); event.preventDefault(); });
		document.addEventListener("submit", () => heard.push("document"));
		root.querySelector("button").click();
		root.querySelector("form").requestSubmit();
		heard.join()`))
}
