//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

func TestAScriptFindsTheFirstElementOfAnIDAsThePageChanges(t *testing.T) {
	s := run(t, `<div id="box"><p id="x" class="one"></p><p id="x" class="two"></p></div>`)
	const found = `(document.getElementById("x")?.className ?? "none") + " " +
		(typeof x === "undefined" ? "none" : x.className)`
	for _, step := range []struct{ script, want string }{
		{`0`, "one one"},
		{`box.append(document.querySelector(".one"))`, "two two"},
		{`box.prepend(document.querySelector(".one"))`, "one one"},
		{`document.querySelector(".one").remove()`, "two two"},
		{`box.insertAdjacentHTML("afterbegin", '<b><i id="x" class="three"></i></b>')`, "three three"},
		{`document.querySelector(".three").id = "y"`, "two two"},
		{`document.querySelector(".three").setAttribute("id", "x")`, "three three"},
		{`box.innerHTML = ""`, "none none"},
		{`window.out = document.createElement("p"); out.id = "x"; out.className = "out"`, "none none"},
		{`box.attachShadow({ mode: "open" }).append(out)`, "none none"},
		{`document.body.append(out)`, "out out"},
	} {
		s.eval(step.script)
		if got := s.eval(found); got != step.want {
			t.Errorf("after %s, x is %q, want %q", step.script, got, step.want)
		}
	}
}

func TestADocumentAScriptMadeAnswersForItsOwnIDs(t *testing.T) {
	s := run(t, `<p id="x" class="page"></p>`)
	got := s.eval(`(() => {
		const made = new DOMParser().parseFromString('<p id="x" class="made"></p><p id="only"></p>', "text/html");
		return [made.getElementById("x").className, document.getElementById("x").className,
			document.getElementById("only"), made.getElementById("")].join();
	})()`)
	if got != "made,page,," {
		t.Errorf("the documents answer %q", got)
	}
}

func TestAnUndefinedNameIsAFrameOrAnElementOfThatID(t *testing.T) {
	s, _ := framedPage(t, `<iframe id="f" name="kid" srcdoc="x"></iframe>
		<p id="kid" class="shadowed"></p>
		<form id="byid" name="byname"></form>
		<p id="Array"></p>`, dom.Host{})
	for expression, want := range map[string]string{
		"kid === document.getElementById('f').contentWindow": "true",
		"document.getElementById('kid').className":           "shadowed",
		"byid.tagName":             "FORM",
		"typeof byname":            "undefined",
		"typeof Array":             "function",
		"window.missing":           "undefined",
		"'missing' in window":      "false",
		"'byid' in window":         "true",
		"window[''] === undefined": "true",
	} {
		if got := s.eval(expression); got != want {
			t.Errorf("%s is %q, want %q", expression, got, want)
		}
	}
}
