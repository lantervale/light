//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import "testing"

func TestAPageThatRenamesItselfKeepsItsIcon(t *testing.T) {
	for how, script := range map[string]string{
		"pushed":               `setTimeout(() => history.pushState(null, "", "/view"), 300)`,
		"replaced":             `setTimeout(() => history.replaceState(null, "", "/view"), 300)`,
		"before its icon came": `history.pushState(null, "", "/view")`,
		"twice, before and after it": `history.pushState(null, "", "/first");
			setTimeout(() => history.pushState(null, "", "/view"), 300)`,
	} {
		t.Run(how, func(t *testing.T) {
			address := iconed(t, `<p>text</p><script>`+script+`</script>`)
			s := show(t)

			s.visit(address)
			s.until("the page renamed itself", func() bool { return s.browser.Tab().Current() == address+"view" })
			s.until("the tab has the icon", func() bool { return s.icon(address+"view") == faviconOf(address+"view") })
		})
	}
}
