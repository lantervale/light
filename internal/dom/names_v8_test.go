//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestADocumentAnswersByNameAndForSomeByID(t *testing.T) {
	const markup = `<form name="f" class="form"></form><img name="logo" id="pic" class="img"><img id="bare">
		<object id="film" class="object"></object><p id="para" name="text"></p>`
	s := run(t, markup)
	const read = `["f", "logo", "pic", "film", "bare", "para", "text", "documentMode", ""]
		.map((name) => page[name]?.className ?? "none").join()`
	const want = "form,img,img,object,none,none,none,none,none"

	if got := s.eval(`(() => { const page = document; return ` + read + ` })()`); got != want {
		t.Errorf("the page answers %q, want %q", got, want)
	}
	const parsed = `new DOMParser().parseFromString(` + "`" + markup + "`" + `, "text/html")`
	made := `(() => { const page = ` + parsed + `; return ` + read + ` })()`
	if got := s.eval(made); got != want {
		t.Errorf("a document a script made answers %q, want %q", got, want)
	}
}

func TestAnUnknownNameOfTheDocumentIsFoundOnceItIsAdded(t *testing.T) {
	s := run(t, `<div id="box"></div>`)
	got := s.eval(`(() => {
		const before = typeof document.later;
		box.innerHTML = '<form name="later"></form>';
		const added = document.later === box.firstChild;
		box.innerHTML = "";
		return [before, added, typeof document.later].join();
	})()`)
	if got != "undefined,true,undefined" {
		t.Errorf("document.later is %q", got)
	}
}
