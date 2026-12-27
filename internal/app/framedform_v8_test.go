//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import "testing"

func TestAFormOfAFrameIsReadFromThePageAroundIt(t *testing.T) {
	_, transport := framingOf(t, map[string]answer{
		"site.test/":     page(`<title>Top</title><iframe id="in" src="/form"></iframe><script>window.mark = 1;</script>`),
		"site.test/form": page(`<form><input name="a" value="1"><input type="file" name="doc"></form>`),
	})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.visit("https://site.test/")
	s.running("")
	s.framedText("in")

	s.does("", `window.data = new FormData(document.getElementById("in").contentWindow.document.querySelector("form"));`)
	s.gives("", map[string]string{
		`data.get("a")`:                           "1",
		`Array.from(data.keys()).join()`:          "a,doc",
		`String(data.get("doc") instanceof File)`: "true",
	})
}
