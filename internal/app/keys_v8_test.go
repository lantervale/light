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
)

var (
	//go:embed testdata/keys.html
	keysPage string
	//go:embed testdata/keys.chrome.txt
	keysInChrome string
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
