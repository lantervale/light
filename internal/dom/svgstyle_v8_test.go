//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAStyleInAnSvgIsASheetOfThePage has the answers of Chrome 159. The page comes with one such
// style, after another of HTML's.
func TestAStyleInAnSvgIsASheetOfThePage(t *testing.T) {
	const page = `<style>.other { top: 0 }</style>
		<svg id="icon"><style>.word { color: rgb(9, 9, 9) }</style></svg><p id="word" class="word"></p><div id="box"></div>`
	const tools = `const icon = document.getElementById("icon"), word = document.getElementById("word");
		const box = document.getElementById("box"), style = icon.querySelector("style");
		const colour = (of = word) => getComputedStyle(of).color.replace(/[^0-9,]/g, "");`
	for name, c := range map[string]struct{ script, want string }{
		"as the page came": {`return colour() + " " + document.styleSheets.length`, "9,9,9 2"},
		"its sheet": {
			`const sheet = style.sheet;
			return [sheet === document.styleSheets[1], sheet.ownerNode === style, sheet.cssRules.length].join()`,
			"true,true,1",
		},
		"its class": {
			`return [style instanceof SVGStyleElement, style.type, style.media, style.title, style.disabled].join("|")`,
			"true||||false",
		},
		"disabled, and not": {
			`style.disabled = true; const off = colour(); style.disabled = false; return off + " " + colour()`,
			"0,0,0 9,9,9",
		},
		"for print, and for all": {
			`style.media = "print"; const off = colour(); style.media = ""; return off + " " + colour()`,
			"0,0,0 9,9,9",
		},
		"its text changed": {`style.textContent = ".word { color: rgb(8, 8, 8) }"; return colour()`, "8,8,8"},
		"a rule put in": {
			`style.sheet.insertRule(".word { color: rgb(7, 7, 7) }", 1); return colour() + " " + style.sheet.cssRules.length`,
			"7,7,7 2",
		},
		"taken out, and back": {
			`style.remove(); const off = colour() + style.sheet + document.styleSheets.length;
			icon.append(style); return off + " " + colour()`,
			"0,0,0null1 9,9,9",
		},
		"written as markup": {
			`box.innerHTML = "<svg><defs><style>#made { color: rgb(1, 2, 3) }</style></defs></svg><p id=made>";
			return colour(box.lastChild)`,
			"1,2,3",
		},
		"made by a script": {
			`const made = document.createElementNS("http://www.w3.org/2000/svg", "style");
			made.textContent = ".word { color: rgb(1, 2, 4) }"; icon.append(made); return colour()`,
			"1,2,4",
		},
		"before one of HTML's": {
			`box.innerHTML = "<svg><style>#made { color: rgb(5, 0, 0) }</style></svg>" +
				"<style>#made { color: rgb(6, 0, 0) }</style><p id=made>";
			return colour(box.lastChild)`,
			"6,0,0",
		},
		"of another type": {
			`box.innerHTML = "<svg><style type='text/x'>.word { color: rgb(1, 2, 6) }</style></svg>";
			return colour() + box.querySelector("style").sheet`,
			"9,9,9null",
		},
		"of another namespace": {
			`const made = document.createElementNS("urn:own", "style");
			made.textContent = ".word { color: rgb(1, 2, 9) }"; box.append(made); return colour()`,
			"9,9,9",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, page)

			assert.Equal(t, c.want, s.eval(`(() => { `+tools+c.script+` })()`))
			s.quiet()
		})
	}
}
