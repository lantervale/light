//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

func TestEnterInAFieldSendsAsTheFirstSubmitButtonHasIt(t *testing.T) {
	const second = `<button id="second">Second</button>`
	for name, c := range map[string]struct{ holds, want string }{
		"the first button": {
			holds: `<button id="first">First</button>` + second,
			want:  "click first,submit first",
		},
		"the first disabled": {
			holds: `<button id="first" disabled>First</button>` + second,
			want:  "",
		},
		"the only one disabled": {
			holds: `<input type="submit" id="first" disabled>`,
			want:  "",
		},
		"in a disabled fieldset": {
			holds: `<fieldset disabled><button id="first">First</button></fieldset>` + second,
			want:  "",
		},
		"in such a fieldset's legend": {
			holds: `<fieldset disabled><legend>` + second + `</legend></fieldset>`,
			want:  "click second,submit second",
		},
		"a disabled one that sends not": {
			holds: `<button type="button" disabled>No</button>` + second,
			want:  "click second,submit second",
		},
		"no button and one field": {
			holds: `<input type="checkbox">`,
			want:  "submit none",
		},
		"no button and a field of a type HTML does not know": {
			holds: `<input type="phone" name="other">`,
			want:  "",
		},
		"no button and two fields": {
			holds: `<input name="other">`,
			want:  "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<form id="form" action="/to"><input id="who">`+c.holds+`</form><script>
				const heard = [];
				addEventListener("click", (e) => heard.push("click " + e.target.id));
				addEventListener("submit", (e) => {
					heard.push("submit " + (e.submitter ? e.submitter.id : "none"));
					e.preventDefault();
				});
			</script>`)
			s.page.Tree.Heard(s.byID("who"), "submit", dom.Keys{})
			s.rt.Frame()

			if got := s.eval(`heard.join()`); got != c.want {
				t.Errorf("the page heard %q, want %q", got, c.want)
			}
		})
	}
}
