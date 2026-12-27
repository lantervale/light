//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import "testing"

func TestAFocusLeavesThePageWhereItIsWhenAsked(t *testing.T) {
	for _, c := range []struct{ name, style, options, want string }{
		{"asked", "", `{ preventScroll: true }`, "far 0 0 0"},
		{"asked, where scrolls glide", "html, #list { scroll-behavior: smooth }", `{ preventScroll: true }`, "far 0 0 0"},
		{"not asked", "", ``, "far moved moved 1"},
		{"asked not to", "", `{ preventScroll: false }`, "far moved moved 1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, transport := framingOf(t, map[string]answer{
				"site.test/": page(`<title>Top</title><style>` + c.style + `</style><div style="height: 3000px"></div>
					<div id="list" style="height: 100px; overflow: auto"><div style="height: 900px"></div><input id="far"></div>
					<script>let heard = 0; addEventListener("scroll", () => { heard = 1 });
					const moved = (at) => (at > 0 ? "moved" : 0);</script>`),
			})
			s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
			s.visit("https://site.test/")
			s.running("")

			s.does("", `document.getElementById("far").focus(`+c.options+`)`)
			for range 30 {
				s.frame()
			}

			got := s.within("", `[document.activeElement.id, moved(scrollY),
				moved(document.getElementById("list").scrollTop), heard].join(" ")`)
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
