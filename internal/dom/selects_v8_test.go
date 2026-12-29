//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	_ "embed"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	//go:embed testdata/select.html
	selectPage string
	//go:embed testdata/select.chrome.txt
	selectInChrome string
)

// TestAScriptChoosesOptionsAsInChrome does to a pop-up, a list and a list of several what a page's
// script may, and compares what each holds then: the options chosen, selectedIndex, value,
// selected and defaultSelected of each option. The answers are Chrome 158's.
func TestAScriptChoosesOptionsAsInChrome(t *testing.T) {
	s := run(t, selectPage)

	got := strings.Split(s.eval(`window.done`), "\n")

	want := strings.Split(strings.ReplaceAll(strings.TrimSpace(selectInChrome), "\r", ""), "\n")
	assert.Equal(t, want, got)
}
