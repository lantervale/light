//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the page is kept busy, and the window drawn meanwhile

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/input"

	"github.com/lantervale/light/internal/dom"
)

// TestEscClosesOneAtATimeOnABusyPage has Esc pressed while a script runs: the page closes what it
// closes on a calm one, once it is free, and light nothing meanwhile.
func TestEscClosesOneAtATimeOnABusyPage(t *testing.T) {
	const body = `<title>Esc</title><div id="outer" popover>outer<div id="inner" popover>inner</div></div>
		<dialog id="dialog">dialog<div id="within" popover>within</div></dialog>
		<div id="stays" popover="manual">stays</div><p id="end">end</p>
		<script>
			const open = () => [outer, inner, dialog, within, stays]
				.filter((e) => e.open || e.matches(":popover-open")).map((e) => e.id).join();
			let spun = 0;
			const spin = (ms) => setTimeout(() => {
				for (const until = Date.now() + ms; Date.now() < until;);
				spun++;
			}, 0);
		</script>`
	const patience = 40 * time.Millisecond

	for opens, want := range map[string][2]string{
		`outer.showPopover(); inner.showPopover()`:                      {"outer", ""},
		`dialog.showModal(); within.showPopover()`:                      {"dialog", ""},
		`stays.showPopover(); outer.showPopover()`:                      {"stays", "stays"},
		`outer.append(dialog); outer.showPopover(); dialog.showModal()`: {"outer", ""},
	} {
		for _, busy := range []string{"0", "150"} {
			t.Run(opens+", busy "+busy, func(t *testing.T) {
				_, transport := framingOf(t, map[string]answer{"site.test/": page(body)})
				s := showWith(t, Options{Transport: transport, Downloads: t.TempDir(), Patient: true, Patience: dom.Patience{
					After:  patience,
					Notice: time.Minute,
					Again:  time.Minute,
				}})
				framesFor := func(lasting time.Duration) {
					for end := time.Now().Add(lasting); time.Now().Before(end); {
						s.frame()
					}
				}
				spun := func(times int) bool {
					ended, err := s.session().scripts.rt.Evaluate("String(spun)")

					return err == nil && strings.Trim(ended, `"`) == strconv.Itoa(times)
				}
				s.visit("https://site.test/")
				s.running("")
				s.clickAt(s.inPage("end"))
				s.does("", opens)
				framesFor(patience)

				for nth, left := range want {
					s.does("", `spin(`+busy+`)`)
					framesFor(patience)
					s.press(input.KeyEscape)
					s.until("free again", func() bool { return spun(nth + 1) })
					framesFor(300 * time.Millisecond)

					assert.Equal(t, left, s.within("", `open()`))
				}
			})
		}
	}
}
