//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const scriptFocusPage = `<!DOCTYPE html>
<style>
	.list { overflow: auto; width: 100px; height: 40px }
	.tall { height: 300px }
</style>
<input id="first">
<div id="given"></div>
<script>
	const at = (id) => document.getElementById(id);
	const tall = "<div class=tall>text</div>";
	const takes = (markup) => {
		at("given").innerHTML = markup;
		at("first").focus();
		at("x").focus();
		return document.activeElement === at("x");
	};
</script>`

// TestAScriptGivesTheFocusToWhatTakesIt asks of each element what Chrome 158 answers.
func TestAScriptGivesTheFocusToWhatTakesIt(t *testing.T) {
	s := run(t, scriptFocusPage)

	for markup, want := range map[string]string{
		"<div id=x class=list>${tall}</div>":                            "true",
		"<div id=x class=list><button>b</button>${tall}</div>":          "true",
		"<div id=x class=list tabindex=-1>${tall}</div>":                "true",
		"<div id=x class=list>text</div>":                               "false",
		"<div id=x class=list style='overflow: hidden'>${tall}</div>":   "false",
		"<div id=x class=list style='overflow-y: hidden'>${tall}</div>": "false",
		"<p id=x>text</p>": "false",
		"<details open><summary id=x>s</summary></details>":                     "true",
		"<details open><summary>s</summary><summary id=x>t</summary></details>": "false",
		"<div><summary id=x>s</summary></div>":                                  "false",
		"<iframe id=x srcdoc=text></iframe>":                                    "true",
		"<dialog id=x open>text</dialog>":                                       "true",
		"<button id=x disabled>b</button>":                                      "false",
		"<fieldset disabled><button id=x>b</button></fieldset>":                 "false",
		"<div id=x role=menuitem>text</div>":                                    "false",
		"<div id=x role=listbox>text</div>":                                     "false",
		"<a id=x>text</a>":                                                      "false",
		"<a id=x href=/>text</a>":                                               "true",
	} {
		assert.Equal(t, want, s.eval("takes(`"+markup+"`)"), markup)
	}
}

func TestAFocusThatWasRefusedDoesNotComeLater(t *testing.T) {
	s := run(t, scriptFocusPage)
	s.eval(`at("given").innerHTML = "<div id=x class=list>text</div>"; at("first").focus(); at("x").focus()`)

	s.eval(`at("x").innerHTML = tall; at("x").scrollHeight`)

	assert.Equal(t, "first", s.eval(`document.activeElement.id`))
}

func TestADialogGivesTheFocusToTheFirstThatTakesIt(t *testing.T) {
	const (
		list   = "<div id=list class=list>${tall}</div>"
		button = "<button id=button>b</button>"
	)
	for content, want := range map[string]string{
		list + button:        "list",
		button + list:        "button",
		"<p>text</p>" + list: "list",
		"<div id=fits class=list>text</div>" + button: "button",
		"<button disabled>b</button>" + list:          "list",
		"<p>text</p>":                                 "",
	} {
		s := run(t, scriptFocusPage)
		s.eval("at('given').innerHTML = `<dialog id=d>" + content + "</dialog>`")

		s.eval(`at("d").showModal()`)

		assert.Equal(t, want, s.eval(`document.activeElement.id`), content)
	}
}

// TestALongDialogOpensInTheTimeOfItsLayout opens one of terms, its button at the end. A style asked
// of each of its elements took fifteen times its layout.
func TestALongDialogOpensInTheTimeOfItsLayout(t *testing.T) {
	const terms = "'<p><span>word</span> <b>b</b></p>'.repeat(3000)"
	timed := func(open string) float64 {
		s := run(t, scriptFocusPage)
		s.eval("at('given').innerHTML = `<dialog id=d>${" + terms + "}<button id=button>b</button></dialog>`")

		took := s.eval(`(() => {
			const began = performance.now();
			` + open + `;
			at("d").scrollHeight;
			return performance.now() - began;
		})()`)
		ms, err := strconv.ParseFloat(took, 64)
		require.NoError(t, err)

		return ms
	}

	layout := timed(`at("d").setAttribute("open", "")`)
	opened := timed(`at("d").showModal()`)

	t.Logf("its layout %.0f ms, opened %.0f ms", layout, opened)
	assert.Less(t, opened, 5*layout+20)
}

// TestARefusedFocusLeavesTheOneThereIs and the next are as Chrome 158.
func TestARefusedFocusLeavesTheOneThereIs(t *testing.T) {
	s := run(t, scriptFocusPage)
	s.eval(`at("first").focus()`)

	s.eval(`document.body.focus(); at("given").focus()`)

	assert.Equal(t, "first", s.eval(`document.activeElement.id`))
}

func TestAClosedDialogKeepsNoFocus(t *testing.T) {
	opens := func(t *testing.T) *scripted {
		t.Helper()
		s := run(t, scriptFocusPage)
		s.eval("at('given').innerHTML = `<button id=before>b</button><dialog id=d><input id=in></dialog>`")

		return s
	}

	t.Run("none had it before", func(t *testing.T) {
		s := opens(t)
		s.eval(`at("d").showModal(); at("d").close()`)

		assert.Equal(t, "BODY", s.eval(`document.activeElement.nodeName`))
	})
	for name, lost := range map[string]string{
		"the one before is disabled": `at("before").disabled = true`,
		"the one before is gone":     `at("before").remove()`,
	} {
		t.Run(name, func(t *testing.T) {
			s := opens(t)
			s.eval(`at("before").focus(); at("d").showModal(); ` + lost + `; at("d").close()`)

			assert.Equal(t, "BODY", s.eval(`document.activeElement.nodeName`))
		})
	}
}
