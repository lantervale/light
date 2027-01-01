//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// framesOfEachKind makes a frame of each kind that has no address of its own, and one that has: a script in
// each that runs adds its word to the title of the page.
const framesOfEachKind = `<title>ran</title><body><iframe src="/framed"></iframe><script nonce="N">
	const made = (act) => {
		const frame = document.createElement("iframe");
		act(frame);
		document.body.append(frame);
		return frame;
	};
	made((frame) => { frame.srcdoc = "<script>parent.document.title += ' written'<\/script>"; });
	const blank = made(() => {}).contentDocument;
	const script = blank.createElement("script");
	script.text = "parent.document.title += ' blank'";
	blank.body.append(script);
	const held = new Blob(["<script>parent.document.title += ' blob'<\/script>"], { type: "text/html" });
	made((frame) => { frame.src = URL.createObjectURL(held); });
</script>`

// TestAFrameWithoutAnAddressIsUnderThePolicyOfItsPage has what runs in Chrome 159.
func TestAFrameWithoutAnAddressIsUnderThePolicyOfItsPage(t *testing.T) {
	for policy, want := range map[string]string{
		"script-src 'nonce-N'":                 "framed",
		"script-src 'nonce-N' 'unsafe-inline'": "framed",
		"img-src *":                            "blank blob framed written",
	} {
		t.Run(policy, func(t *testing.T) {
			_, transport := framingOf(t, map[string]answer{
				"site.test/":       with(page(framesOfEachKind), "Content-Security-Policy", policy),
				"site.test/framed": page(`<script>parent.document.title += ' framed'</script>`),
			})
			s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
			s.visit("https://site.test/")
			s.running("")
			s.becomes("", `document.readyState`, "complete")
			ran := func() string {
				words := strings.Fields(s.within("", `document.title`))[1:]
				slices.Sort(words)

				return strings.Join(words, " ")
			}

			s.until("the frames "+want+" ran", func() bool { return ran() == want })
			for range 10 {
				s.frame()
			}

			assert.Equal(t, want, ran())
		})
	}
}
