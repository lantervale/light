//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestAnElementHasARectangleOnEachLineAndInEachColumn(t *testing.T) {
	s := run(t, `<style>
		body { margin: 0; font: 20px/30px monospace; }
		#lines { width: 200px; }
		#columns { columns: 2; column-gap: 0; width: 200px; height: 40px; }
		#cut { height: 80px; }
		</style>
		<div id="lines"><span id="one">one</span> <span id="two">first<br>second</span></div>
		<div id="columns"><div id="cut"></div></div>
		<div id="flat" style="height: 0"></div>
		<div id="gone" style="display: none">gone</div>`)

	for _, c := range []struct{ name, script, want string }{
		{"an inline on one line", `rects("one").length`, "1"},
		{"an inline on two lines", `rects("two").length`, "2"},
		{"the second line under the first", `rects("two")[1].top - rects("two")[0].top`, "30"},
		{"the second line from the line's start", `rects("two")[1].left`, "0"},
		{"their union is the bounding rectangle", `(() => {
			const [first, second] = rects("two");
			const all = document.getElementById("two").getBoundingClientRect();
			return [first.top === all.top, second.bottom === all.bottom, first.right === all.right].join();
		})()`, "true,true,true"},
		{"a block cut by a column", `rects("cut").length + " " + rects("cut")[1].left`, "2 100"},
		{"a block of no height", `rects("flat").length + " " + rects("flat")[0].height`, "1 0"},
		{"an element with no box", `rects("gone").length`, "0"},
		{"an element out of the page", `document.createElement("p").getClientRects().length`, "0"},
	} {
		got := s.eval(`(() => {
			const rects = (id) => document.getElementById(id).getClientRects();
			return String(` + c.script + `);
		})()`)
		if got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}
