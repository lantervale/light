//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// making is a page of site.test whose scripts show blobs in frames, with a
// frame of another origin and one in a sandbox that does the same.
func making(t *testing.T) *shown {
	t.Helper()
	const maker = `<p id="heard"></p><script>
		const made = (markup, type = "text/html") => URL.createObjectURL(new Blob([markup], { type }));
		const shows = (id, address, more = {}) => {
			const frame = document.createElement("iframe");
			Object.assign(frame, { id }, more);
			frame.addEventListener("load", () => { document.getElementById("heard").textContent += id + ":load "; });
			frame.addEventListener("error", () => { document.getElementById("heard").textContent += id + ":error "; });
			frame.src = address;
			document.body.append(frame);
			return frame;
		};</script>`
	_, transport := framingOf(t, map[string]answer{
		"site.test/": page(maker + `<iframe id="other" src="https://other.test/"></iframe>
			<iframe id="boxed" sandbox="allow-scripts" src="/box"></iframe>`),
		"site.test/box": page(maker),
		"other.test/":   page(maker),
	})
	s := showWith(t, Options{Transport: transport, Downloads: t.TempDir()})
	s.visit("https://site.test/")
	s.running("", "other", "boxed")
	s.quiet()
	return s
}

// heardOf reports whether the page heard of its frame id.
func (s *shown) heardOf(id string) func() bool {
	return func() bool { return strings.Contains(s.pageText("heard"), id+":") }
}

// scriptGives is what the script gives in the shown page, as the console prints it.
func (s *shown) scriptGives(script string) string {
	s.t.Helper()
	value, err := s.evaluate(script)
	if err != nil {
		s.t.Fatalf("%s: %v", script, err)
	}
	return value
}

func TestAFrameShowsWhatAScriptMade(t *testing.T) {
	for name, c := range map[string]struct{ made, shows string }{
		"a page": {"made(`<title>Made</title><p>made</p>`)", "made"},
		"XHTML": {"made(`<html xmlns='http://www.w3.org/1999/xhtml'><body><p>made</p></body></html>`, " +
			"'application/xhtml+xml')", "made"},
		"a text":          {"made(`<p>made</p>`, 'text/plain')", "<p>made</p>"},
		"with a fragment": {"made(`<p>made</p>`) + '#there'", "made"},
		"a page's scripts": {"made(`<p id=p></p><script>document.getElementById('p').textContent = " +
			"parent.origin<\\/script>`)", "https://site.test"},
	} {
		t.Run(name, func(t *testing.T) {
			s := making(t)

			s.scriptGives(`shows("made", ` + c.made + `); 0`)
			s.until("the frame loaded", s.heardOf("made"))

			assert.Equal(t, "made:load ", s.pageText("heard"))
			assert.Equal(t, c.shows, strings.TrimSpace(s.framedText("made")))
			s.clean()
		})
	}
}

func TestADocumentOfABlobIsOfItsMakersOrigin(t *testing.T) {
	s := making(t)

	s.scriptGives("shows('made', made(`<p>made</p><a id=a href='/x'>x</a>`)); 0")
	s.until("the frame loaded", s.heardOf("made"))

	for expression, want := range map[string]string{
		`made.contentDocument.querySelector("p").textContent`:                  `"made"`,
		`made.contentWindow.location.href === made.src`:                        "true",
		`made.src.startsWith("blob:https://site.test/")`:                       "true",
		`made.contentWindow.origin + " " + made.contentWindow.location.origin`: `"https://site.test https://site.test"`,
		`made.contentWindow.localStorage === undefined`:                        "false",
		`/^https?:/.test(made.contentDocument.getElementById("a").href)`:       "false",
	} {
		asked := strings.ReplaceAll(expression, "made.", `document.getElementById("made").`)
		assert.Equal(t, want, s.scriptGives(asked), expression)
	}
}

func TestABlobInASandboxHasNoOrigin(t *testing.T) {
	s := making(t)

	s.scriptGives("shows('made', made(`<p id=p>-</p><script>let said; try { said = parent.document.title } " +
		"catch (e) { said = e.name } document.getElementById('p').textContent = origin + ' ' + said<\\/script>`), " +
		"{ sandbox: 'allow-scripts' }); 0")
	s.until("the frame loaded", s.heardOf("made"))
	assert.Equal(t, "null SecurityError", s.framedText("made"))

	s.scriptGives("shows('still', made(`<p id=p>-</p><script>document.getElementById('p').textContent = " +
		"'ran'<\\/script>`), { sandbox: 'allow-same-origin' }); 0")
	s.until("the frame loaded", s.heardOf("still"))
	assert.Equal(t, "-", s.framedText("still"), "a sandbox that runs no script")
}

func TestAnAddressThatStandsForNothingLeavesItsFrameEmpty(t *testing.T) {
	for name, act := range map[string]func(*shown){
		"revoked before the frame named it": func(s *shown) {
			s.scriptGives("const gone = made(`<p>made</p>`); URL.revokeObjectURL(gone); shows('made', gone); 0")
		},
		"never made": func(s *shown) {
			s.scriptGives(`shows("made", "blob:https://site.test/6b9f0f0e-0000-4000-8000-000000000000"); 0`)
		},
		"made by another origin": func(s *shown) {
			address := s.within("other", "made(`<p>made</p>`)")
			s.scriptGives(`shows("made", "` + address + `"); 0`)
		},
		"made in a sandbox": func(s *shown) {
			address := s.within("boxed", "made(`<p>made</p>`)")
			s.scriptGives(`shows("made", "` + address + `"); 0`)
		},
		"made by a document that has gone": func(s *shown) {
			s.scriptGives("shows('maker', made(`<p>maker</p>`)); 0")
			s.until("the maker loaded", s.heardOf("maker"))
			s.scriptGives("var left = document.getElementById('maker').contentWindow.URL.createObjectURL(" +
				"new (document.getElementById('maker').contentWindow.Blob)(['<p>made</p>'], { type: 'text/html' })); " +
				"document.getElementById('maker').remove(); 0")
			s.frame()
			s.frame()
			s.scriptGives(`shows("made", left); 0`)
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := making(t)

			act(s)
			s.until("the frame loaded", s.heardOf("made"))

			assert.Contains(t, s.pageText("heard"), "made:load ")
			assert.Equal(t, `""`, s.scriptGives(`document.getElementById("made").contentDocument.body.textContent`))
			assert.Contains(t, s.said(), "stands for nothing")
		})
	}
}

func TestAFrameShowsABlobRevokedRightAfter(t *testing.T) {
	s := making(t)

	s.scriptGives("const once = made(`<p>made</p>`); shows('made', once); URL.revokeObjectURL(once); 0")
	s.until("the frame loaded", s.heardOf("made"))
	assert.Equal(t, "made", s.framedText("made"))

	s.scriptGives(`shows("again", once); 0`)
	s.until("the second loaded", s.heardOf("again"))
	assert.Equal(t, `""`, s.scriptGives(`document.getElementById("again").contentDocument.body.textContent`))
}

func TestARevokedBlobIsNotKeptOnceItsFrameHasCome(t *testing.T) {
	for name, script := range map[string]string{
		"revoked as it loads": "const url = made(`<p>made</p>`); " +
			"shows('made', url).addEventListener('load', () => URL.revokeObjectURL(url)); 0",
		"sent elsewhere at once": "const first = made(`<p>first</p>`), second = made(`<p>made</p>`); " +
			"const frame = shows('made', first); URL.revokeObjectURL(first); " +
			"frame.src = second; URL.revokeObjectURL(second); 0",
	} {
		t.Run(name, func(t *testing.T) {
			s := making(t)

			s.scriptGives(script)
			s.until("the frame loaded", s.heardOf("made"))

			assert.Equal(t, "made", s.framedText("made"))
			s.until("nothing is kept", func() bool { return s.session().objects.Size() == 0 })
		})
	}
}

func TestADocumentWithNoOriginShowsItsOwnBlobs(t *testing.T) {
	s := making(t)

	s.within("boxed", "shows('made', made(`<p>made</p>`)).id")

	s.until("its frame loaded", func() bool {
		return s.within("boxed", `document.getElementById("heard").textContent`) == "made:load "
	})
}

func TestOnlyABlobIsGivenAnAddress(t *testing.T) {
	s := making(t)

	thrown := s.scriptGives(`(() => { try { URL.createObjectURL("text"); } catch (e) { return e.name; } })()`)

	assert.Equal(t, `"TypeError"`, thrown)
}
