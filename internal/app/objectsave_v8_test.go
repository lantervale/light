//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// savingPage is a page whose button runs script, with two frames of the
// same, one in a sandbox that lets it save and one that does not.
func savingPage(t *testing.T, script string) *shown {
	t.Helper()
	const kept = `<style>* { margin: 0 } button, a { display: block; height: 20px }</style><script>
		const made = (text, type = "text/plain") => URL.createObjectURL(new Blob([text], { type }));
		const saves = (href, download) => {
			const link = Object.assign(document.createElement("a"), { href, download });
			link.click();
		};</script>`
	body := kept + `<button id="do" onclick="` + script + `">save</button><a id="link" download="linked.txt">link</a>
		<script>document.getElementById("link").href = made("linked");</script>`
	_, transport := framingOf(t, map[string]answer{
		"site.test/": page(body + `<iframe id="boxed" sandbox="allow-scripts" src="/in"></iframe>
			<iframe id="open" sandbox="allow-scripts allow-downloads" src="/in"></iframe>`),
		"site.test/in":        page(body),
		"site.test/paper.txt": typed("text/plain", "paper"),
		"site.test/named": {body: "paper", header: map[string]string{
			"Content-Type": "text/plain", "Content-Disposition": `attachment; filename="theirs.txt"`,
		}},
		"site.test/away": {status: http.StatusFound, header: map[string]string{"Location": "https://other.test/"}},
		"other.test/":    page("<p>another site"),
	})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.visit("https://site.test/")
	s.running("", "boxed", "open")
	s.quiet()
	return s
}

// savedFiles are the names and the texts of what was saved.
func (s *shown) savedFiles() map[string]string {
	s.t.Helper()
	s.until("the downloads ended", func() bool { return s.saves.Active() == 0 })
	saved := map[string]string{}
	for _, item := range s.saves.Items() {
		data, err := os.ReadFile(item.Path)
		if err != nil {
			s.t.Fatal(err)
		}
		saved[filepath.Base(item.Path)] = string(data)
	}
	return saved
}

func TestAScriptSavesWhatALinkLeadsToAfterAClick(t *testing.T) {
	for name, c := range map[string]struct {
		script string
		want   map[string]string
	}{
		"what it made": {"saves(made('text'), 'notes.txt')", map[string]string{"notes.txt": "text"}},
		"revoked right after": {
			"const u = made('text'); saves(u, 'notes.txt'); URL.revokeObjectURL(u)",
			map[string]string{"notes.txt": "text"},
		},
		"without a name":      {"saves(made('{}', 'application/json'), '')", map[string]string{"download.json": "{}"}},
		"a name with folders": {"saves(made('text'), '../../notes.txt')", map[string]string{"notes.txt": "text"}},
		"on the web":          {"saves('/paper.txt', 'mine.txt')", map[string]string{"mine.txt": "paper"}},
		"that holds its data": {
			"saves('data:text/plain;base64,dGV4dA==', 'notes.txt')",
			map[string]string{"notes.txt": "text"},
		},
		"named by the server": {"saves('/named', 'mine.txt')", map[string]string{"theirs.txt": "paper"}},
		"revoked before":      {"const u = made('text'); URL.revokeObjectURL(u); saves(u, 'notes.txt')", map[string]string{}},
	} {
		t.Run(name, func(t *testing.T) {
			s := savingPage(t, c.script)

			s.clickAt(s.inPage("do"))
			for range 5 {
				s.frame()
			}

			assert.Equal(t, c.want, s.savedFiles())
			assert.Equal(t, "https://site.test/", s.browser.Tab().Current(), "the page stays")
		})
	}
}

func TestOneClickSavesOneFile(t *testing.T) {
	s := savingPage(t, "for (let i = 0; i < 500; i++) saves(made('text ' + i), i + '.txt')")

	s.clickAt(s.inPage("do"))
	for range 5 {
		s.frame()
	}
	assert.Equal(t, map[string]string{"0.txt": "text 0"}, s.savedFiles())
	assert.Contains(t, s.said(), `The page did not save "1.txt" (blob:https://site.test/`)
	assert.Contains(t, s.said(), "one file for each click or key")

	s.clickAt(s.inPage("do"))
	for range 5 {
		s.frame()
	}
	assert.Equal(t, map[string]string{"0.txt": "text 0", "0 (1).txt": "text 0"}, s.savedFiles(), "each click saves one")
}

func TestALinkToAnotherSiteIsFollowedNotSaved(t *testing.T) {
	for _, address := range []string{"https://other.test/", "/away"} {
		s := savingPage(t, "saves('"+address+"', 'theirs.txt')")

		s.clickAt(s.inPage("do"))
		s.until("the other site came", func() bool { return s.browser.Tab().Current() == "https://other.test/" })

		assert.Empty(t, s.savedFiles(), address)
	}
}

func TestTheReadersClickFollowsALinkThatLeadsToAnotherSite(t *testing.T) {
	s := savingPage(t, "")
	s.within("", `document.getElementById("link").href = "/away"`)
	s.frame()

	s.clickAt(s.inPage("link"))
	s.until("the other site came", func() bool { return s.browser.Tab().Current() == "https://other.test/" })

	assert.Empty(t, s.savedFiles())
}

func TestAFrameFollowsALinkThatLeadsToAnotherSite(t *testing.T) {
	s := savingPage(t, "")
	s.within("", `document.body.prepend(
		Object.assign(document.createElement("iframe"), { id: "plain", src: "/in" }))`)
	s.running("plain")
	s.quiet()
	s.within("plain", `document.getElementById("link").href = "/away"`)
	s.frame()

	plain := s.frameAt("plain")
	s.clickAt(s.inFrame(plain, "link"))
	s.until("the other site came", func() bool { return plain.page.Address == "https://other.test/" })

	assert.Empty(t, s.savedFiles())
	assert.Equal(t, "https://site.test/", s.browser.Tab().Current())
}

func TestOnePressSavesOneFileWhateverItSends(t *testing.T) {
	s := savingPage(t, "saves(made('click'), 'click.txt')")
	s.within("", `["pointerdown", "mousedown", "pointerup", "mouseup"].forEach((type) =>
		addEventListener(type, () => saves(made(type), type + ".txt")))`)

	s.clickAt(s.inPage("do"))
	for range 5 {
		s.frame()
	}

	assert.Equal(t, map[string]string{"pointerdown.txt": "pointerdown"}, s.savedFiles())
}

func TestASandboxWithoutDownloadsIsRefusedWhereverTheLinkLeads(t *testing.T) {
	for _, address := range []string{"/paper.txt", "https://other.test/", "data:,text"} {
		s := savingPage(t, "saves('"+address+"', 'notes.txt')")
		boxed := s.frameAt("boxed")

		s.clickAt(s.inFrame(boxed, "do"))
		for range 5 {
			s.frame()
		}

		assert.Empty(t, s.savedFiles(), address)
		assert.Equal(t, "https://site.test/in", boxed.page.Address, address)
		assert.Contains(t, s.said(), "allow-downloads", address)
	}
}

func TestAPageSavesNothingByItself(t *testing.T) {
	s := savingPage(t, "")

	s.within("", `saves(made("text"), "notes.txt")`)
	s.within("", `saves("/paper.txt", "paper.txt")`)
	for range 5 {
		s.frame()
	}

	assert.Empty(t, s.savedFiles())
	assert.Contains(t, s.said(), `The page did not save "notes.txt" (blob:https://site.test/`)
	assert.Contains(t, s.said(), `The page did not save "paper.txt" (https://site.test/paper.txt)`)
	assert.Contains(t, s.said(), "only in the 5 seconds after a click or a key")
	assert.Equal(t, "https://site.test/", s.browser.Tab().Current())
}

func TestTheReaderSavesWhatAScriptMade(t *testing.T) {
	s := savingPage(t, "")

	s.clickAt(s.inPage("link"))

	assert.Equal(t, map[string]string{"linked.txt": "linked"}, s.savedFiles())
}

func TestAFrameSavesOnlyWhatItsSandboxLetsIt(t *testing.T) {
	s := savingPage(t, "saves(made('text'), 'notes.txt')")

	for _, id := range []string{"do", "link"} {
		s.clickAt(s.inFrame(s.frameAt("boxed"), id))
	}
	assert.Empty(t, s.savedFiles())
	assert.Contains(t, s.said(), "allow-downloads")

	for _, id := range []string{"do", "link"} {
		s.clickAt(s.inFrame(s.frameAt("open"), id))
	}
	assert.Equal(t, map[string]string{"notes.txt": "text", "linked.txt": "linked"}, s.savedFiles())
}
