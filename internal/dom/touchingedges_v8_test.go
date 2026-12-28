//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"
)

func TestEdgesThatTouchReadAsOne(t *testing.T) {
	s := run(t, `<style>
		body { margin: 8px; }
		#flex { display: flex; flex-wrap: wrap; width: 10px; align-content: stretch; }
		#flex > div { width: 10px; min-height: 5px; }
		#row { display: flex; }
		#row > div { flex: 1; height: 5px; }
		</style>
		<div id="flex">`+strings.Repeat(`<div></div>`, 8)+`</div>
		<div id="row">`+strings.Repeat(`<div></div>`, 7)+`</div>
		<div id="set" style="width: 100px; height: 20.5px; margin-left: 0.1px"></div>
		<script>
			const rect = (element) => element.getBoundingClientRect();

			function apartAtTheEnd() {
				const apart = [];
				for (let i = 0; i < 100; i++) {
					flex.style.height = (40 + i / 10) + "px";
					if (rect(flex.lastElementChild).bottom !== rect(flex).bottom) apart.push(flex.style.height);
				}

				return apart.join();
			}

			function apartInTheRow() {
				const apart = [];
				for (let i = 0; i < 100; i++) {
					row.style.width = (300 + i / 10) + "px";
					for (const item of row.children) {
						const next = item.nextElementSibling;
						const end = next ? rect(next).left : rect(row).right;
						if (rect(item).right !== end) apart.push(row.style.width);
					}
				}

				return apart.join();
			}
		</script>`)

	for _, c := range []struct{ name, script, want string }{
		{"the last of stretched lines and its container", `apartAtTheEnd()`, ""},
		{"the items of a row", `apartInTheRow()`, ""},
		{"a width in whole pixels, off the pixel", `String(rect(set).width)`, "100"},
		{"a height of half a pixel", `String(rect(set).height)`, "20.5"},
		{"the rectangles of a box and its bounds", `String(set.getClientRects()[0].right === rect(set).right)`, "true"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %q, not %q", c.name, got, c.want)
		}
	}
	s.quiet()
}
