//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // drives the Screen through its unexported parts

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/input"
)

var (
	//go:embed testdata/keys.html
	keysPage string
	//go:embed testdata/keys.chrome.txt
	keysInChrome string
	//go:embed testdata/heldkeys.html
	heldKeysPage string
	//go:embed testdata/heldkeys.chrome.txt
	heldKeysInChrome string
)

// keysOfWebDriver are the keys that type nothing, as WebDriver writes them.
//
//nolint:gochecknoglobals // a table
var keysOfWebDriver = map[string]string{
	"ArrowDown": `\ue015`, "ArrowUp": `\ue013`, "ArrowLeft": `\ue012`, "ArrowRight": `\ue014`,
	"Backspace": `\ue003`, "Delete": `\ue017`, "Escape": `\ue00c`, "Enter": `\ue007`, "Tab": `\ue004`,
	"Home": `\ue011`, "End": `\ue010`, "PageUp": `\ue00e`, "PageDown": `\ue00f`, "F2": `\ue032`, "F9": `\ue039`,
	"Space": " ", "shift": `\ue008`, "ctrl": `\ue009`, "meta": `\ue03d`,
}

// ofModifiers is what a page hears of a modifier itself, which Chrome's answers leave out.
var ofModifiers = regexp.MustCompile(`key(down|up)\((Shift|Meta|Control),[^)]*\)@\w+ ?`)

// TestAPageHearsEachKeyAsInChrome presses 25 keys with nothing focused, in two fields and on five
// other elements, let through and prevented, and compares what the page is told, in which order and
// where, and what the key did. The answers are Chrome 158's on macOS.
func TestAPageHearsEachKeyAsInChrome(t *testing.T) {
	d := drive(t)
	d.system = macOS
	d.begin("{}")
	d.open(siteOfOne(t, keysPage))
	d.frame()

	for line := range strings.Lines(strings.ReplaceAll(keysInChrome, "\r", "")) {
		row := strings.SplitN(strings.TrimSuffix(line, "\n"), "\t", 5)
		at, stops, modifier, key, want := row[0], row[1], row[2], row[3], row[4]
		none := strings.NewReplacer("-", "")
		d.ok("POST", "/{s}/execute/sync", fmt.Sprintf(`{"script":"reset('%s', '%s')","args":[]}`,
			none.Replace(at), none.Replace(stops)))

		d.ok("POST", "/{s}/actions", chord(modifier, key))
		d.frame()

		var told string
		answer := d.ok("POST", "/{s}/execute/sync", `{"script":"return tell()","args":[]}`)
		require.NoError(t, json.Unmarshal([]byte(answer), &told))
		told = strings.TrimSpace(ofModifiers.ReplaceAllString(told[:strings.LastIndex(told, " y=")], ""))
		assert.Equal(t, want, told, strings.Join(row[:4], " "))
	}
}

// chord is a key pressed and let go of, with a modifier held or "-" for none, for WebDriver.
func chord(modifier, key string) string {
	step := func(kind, named string) string {
		if as, known := keysOfWebDriver[named]; known {
			named = as
		}

		return `{"type":"` + kind + `","value":"` + named + `"}`
	}
	steps := []string{step("keyDown", key), step("keyUp", key)}
	if modifier != "-" {
		steps = []string{step("keyDown", modifier), steps[0], steps[1], step("keyUp", modifier)}
	}

	return `{"actions":[{"type":"key","id":"k","actions":[` + strings.Join(steps, ",") + `]}]}`
}

// TestAFieldRefusesALetterAndKeepsTheFigures types "2b3" in one frame, as a slow page sees a fast
// typist, in a field whose page refuses all but figures, at each of the three moments it may.
func TestAFieldRefusesALetterAndKeepsTheFigures(t *testing.T) {
	for _, moment := range []string{"keydown", "keypress", "beforeinput"} {
		t.Run(moment, func(t *testing.T) {
			d := drive(t)
			d.begin("{}")
			d.open(siteOfOne(t, `<input id="i" autofocus><script>const heard = [];
				i.addEventListener("`+moment+`", (e) => {
					const typed = e.data ?? e.key;
					heard.push(typed);
					if (!/[0-9]/.test(typed)) e.preventDefault();
				});</script>`))
			d.frame()
			d.frame()

			for _, k := range []input.Key{input.Key2, input.KeyB, input.Key3} {
				d.in.SetKey(k, true)
			}
			for _, character := range "2b3" {
				d.in.AddText(character)
			}
			d.frame()
			d.frame()

			assert.Equal(t, `"2b3 23"`, d.ok("POST", "/{s}/execute/sync",
				`{"script":"return heard.join('') + ' ' + i.value","args":[]}`))
		})
	}
}

// TestAHeldKeyClicksAndComesUpAsInChrome holds Enter and Space down on each kind of element, then
// lets go: the page notes a 1 in between. It is let through, prevented at each step, and the focus
// moved as it goes down and as it comes up. The answers are Chrome 158's.
func TestAHeldKeyClicksAndComesUpAsInChrome(t *testing.T) {
	d := drive(t)
	d.begin("{}")
	d.open(siteOfOne(t, heldKeysPage))
	d.frame()

	for line := range strings.Lines(strings.ReplaceAll(heldKeysInChrome, "\r", "")) {
		row, want, _ := strings.Cut(strings.TrimSuffix(line, "\n"), ": ")
		asked := strings.Split(row, "·")
		d.ok("POST", "/{s}/execute/sync", fmt.Sprintf(`{"script":"reset('%s', '%s', '%s')","args":[]}`,
			asked[0], asked[1], asked[2]))

		d.ok("POST", "/{s}/actions", keyStep("keyDown", asked[3]))
		d.frame()
		d.frame()
		d.ok("POST", "/{s}/execute/sync", `{"script":"mark('1')","args":[]}`)
		d.ok("POST", "/{s}/actions", keyStep("keyUp", asked[3]))
		d.frame()
		d.frame()

		var told string
		answer := d.ok("POST", "/{s}/execute/sync", `{"script":"return tell()","args":[]}`)
		require.NoError(t, json.Unmarshal([]byte(answer), &told))
		assert.Equal(t, want, told, row)
	}
}

// keyStep is a key that goes down, or comes up, alone.
func keyStep(way, key string) string {
	step := `{"type":"` + way + `","value":"` + keysOfWebDriver[key] + `"}`

	return `{"actions":[{"type":"key","id":"k","actions":[` + step + `]}]}`
}
