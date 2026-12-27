//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestAnAutocompleteReadsBackInTheWordsOfHTML(t *testing.T) {
	s := run(t, `<script>
		const read = (markup) => {
			const holder = document.createElement("div");
			holder.innerHTML = markup;
			return holder.firstElementChild.autocomplete;
		};
	</script>`)
	for markup, want := range map[string]string{
		`<form>`:                                                               "on",
		`<form autocomplete="foobar">`:                                         "on",
		`<form autocomplete="off">`:                                            "off",
		`<input>`:                                                              "",
		`<input autocomplete=" ON ">`:                                          "on",
		`<input type="hidden" autocomplete="on">`:                              "",
		`<input type="hidden" autocomplete="username">`:                        "username",
		`<input autocomplete="foobar">`:                                        "",
		`<select autocomplete="billing off"></select>`:                         "",
		`<select autocomplete="shipping   COUNTRY"></select>`:                  "shipping country",
		`<textarea autocomplete="home tel"></textarea>`:                        "home tel",
		`<input autocomplete="home country">`:                                  "",
		`<input autocomplete="tel home">`:                                      "",
		`<input autocomplete="section-A section-B name">`:                      "",
		`<input autocomplete="webauthn">`:                                      "webauthn",
		`<input autocomplete="on webauthn">`:                                   "",
		`<input autocomplete="section-Login shipping work tel webauthn">`:      "section-login shipping work tel webauthn",
		`<input autocomplete="more section-login shipping work tel webauthn">`: "",
	} {
		if got := s.eval("read(`" + markup + "`)"); got != want {
			t.Errorf("%s says %q, want %q", markup, got, want)
		}
	}

	written := `(() => { const field = document.createElement("input"); field.autocomplete = " Tel ";
		return [field.getAttribute("autocomplete"), field.autocomplete].join("|") })()`
	if got := s.eval(written); got != " Tel |tel" {
		t.Errorf("a word written by a script reads %q, want it kept as written and read as tel", got)
	}
}
