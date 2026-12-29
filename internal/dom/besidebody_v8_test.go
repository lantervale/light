//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

// TestMarkupIsPutBesideTheBody adds to the root itself, which gets what is written and no second
// head or body. The answers are Chrome 158's.
func TestMarkupIsPutBesideTheBody(t *testing.T) {
	for script, want := range map[string]string{
		`document.documentElement.insertAdjacentHTML("beforeend", "<b>hi</b>")`:    "HEAD,BODY,B",
		`document.documentElement.insertAdjacentHTML("afterbegin", "<i>hi</i>")`:   "I,HEAD,BODY",
		`document.head.insertAdjacentHTML("beforebegin", "<u>hi</u>")`:             "U,HEAD,BODY",
		`document.body.insertAdjacentHTML("beforebegin", "<s>hi</s>")`:             "HEAD,S,BODY",
		`document.body.insertAdjacentHTML("afterend", "<s>hi</s> and more")`:       "HEAD,BODY,S,#text",
		`document.body.insertAdjacentHTML("afterbegin", "<s>hi</s>")`:              "HEAD,BODY",
		`document.body.insertAdjacentHTML("afterend", "<tr><td>a cell</td></tr>")`: "HEAD,BODY,#text",
	} {
		s := &scripted{t: t}
		s.start(`<!DOCTYPE html><html><head></head><body></body></html>`, dom.Host{Budget: waitAtMost})
		s.eval(`(() => { ` + script + `; return ""; })()`)

		got := s.eval(`Array.from(document.documentElement.childNodes, (n) => n.nodeName).join()`)
		if got != want {
			t.Errorf("%s\n     %s\nwant %s", script, got, want)
		}
		s.quiet()
	}
}
