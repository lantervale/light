//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import "testing"

func TestAFormSentAsThePageIsReadShowsInTheFrameItNames(t *testing.T) {
	const form = `<form action="/answer" target="aim"><input name="user" value="ada"><button>Send</button></form>
		<iframe id="one" name="aim"></iframe>
		<script>document.querySelector("button").click();</script>`
	for _, c := range []struct{ name, top, id string }{
		{"in the page", form, "one"},
		{"in a frame", `<iframe id="outer" src="/inner"></iframe>`, "one"},
	} {
		_, transport := framingOf(t, map[string]answer{
			"site.test/":       page(c.top),
			"site.test/inner":  page(form),
			"site.test/answer": page(`<p>answered</p>`),
		})
		s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
		s.visit("https://site.test/")

		s.until(c.name+", the frame showed the answer", func() bool {
			f := s.frameNamed(c.id)
			return f != nil && f.load == nil && f.page != nil && f.page.Address == "https://site.test/answer?user=ada"
		})
		if tabs := len(s.browser.Tabs); tabs != 1 {
			t.Errorf("%s: the form opened a tab: there are %d", c.name, tabs)
		}
	}
}
