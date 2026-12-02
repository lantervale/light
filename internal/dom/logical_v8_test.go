//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

//nolint:lll // a script is one line of its table
func TestALogicalPropertyComputesAsItsPhysicalOne(t *testing.T) {
	s := run(t, `<body style="margin: 0">
		<div id="flow" style="font-size: 10px; margin-block-start: 2em; padding-inline-end: calc(1px + 1em); border-block-start: 3px solid; inline-size: 50px">x</div>
		<div id="turned" style="writing-mode: vertical-rl; margin-block-start: 4px; block-size: 30px">y</div>`)
	for _, c := range []struct{ name, script, want string }{
		{"a margin in em", `getComputedStyle(flow).marginBlockStart`, "20px"},
		{"a padding in calc()", `getComputedStyle(flow).paddingInlineEnd`, "11px"},
		{"a border's width", `getComputedStyle(flow).borderBlockStartWidth`, "3px"},
		{"a size as laid out", `getComputedStyle(flow).inlineSize`, "50px"},
		{"vertical writing", `(c => [c.marginBlockStart, c.marginRight, c.blockSize].join())(getComputedStyle(turned))`, "4px,4px,30px"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}
