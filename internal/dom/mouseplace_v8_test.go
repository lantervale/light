//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

const pointed = `<!DOCTYPE html><style>html, body { margin: 0 }
		#box { margin: 100px 0 0 30px; border: 5px solid; padding: 7px; width: 200px; height: 80px; overflow: auto }
		.tall { height: 3000px }</style>
	<div id="box"><div id="inner" class="tall"></div></div><div class="tall"></div><script>
	const place = (e) => [e.x, e.y, e.pageX, e.pageY, e.offsetX, e.offsetY].join();
	const made = (x, y) => new MouseEvent("click", { clientX: x, clientY: y, bubbles: true });
	const sent = (target, x, y, first) => {
		let at;
		const hear = (e) => { if (first) first(); at = place(e); };
		addEventListener("click", hear, { once: true });
		target.dispatchEvent(made(x, y));
		return at;
	};
	const kept = made(50, 120);
	</script>`

//nolint:lll // a script is one line of its table
func TestAMouseEventSaysWhereItHappened(t *testing.T) {
	s := run(t, pointed)
	for _, c := range []struct{ name, script, want string }{
		{"one never sent is placed in the page", `place(made(10, 20))`, "10,20,10,20,10,20"},
		{"one sent is offset from its target's padding edge", `sent(box, 50, 120)`, "50,120,50,120,15,15"},
		{"from a box inside", `sent(inner, 50, 120)`, "50,120,50,120,8,8"},
		{"from the document, as in the page", `sent(document, 50, 120)`, "50,120,50,120,50,120"},
		{"scrolled inside", `box.scrollTop = 40; sent(inner, 50, 120)`, "50,120,50,120,8,48"},
		{"the page scrolled", `scrollTo(0, 60); sent(box, 50, 60)`, "50,60,50,120,15,15"},
		{"one never sent follows the page", `scrollTo(0, 80); place(kept)`, "50,120,50,200,50,200"},
		{"one that a handler scrolls the page under stays where it was", `scrollTo(0, 60); sent(box, 50, 60, () => scrollTo(0, 10))`, "50,60,50,120,15,15"},
		{"one read once it was sent", `scrollTo(0, 60); box.dispatchEvent(kept); scrollTo(0, 0); place(kept)`, "50,120,50,180,15,75"},
		{"one set up the old way", `scrollTo(0, 0); (e => (e.initMouseEvent("click", true, true, window, 0, 0, 0, 3, 4), place(e)))(document.createEvent("MouseEvent"))`, "3,4,3,4,3,4"},
		{"a pointer's too", `(e => [e.pageX, e.offsetY].join())(new PointerEvent("pointerdown", { clientX: 3, clientY: 4 }))`, "3,4"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}
