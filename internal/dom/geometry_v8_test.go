//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

//nolint:lll // a script is one line of its table
func TestTheGeometryInterfacesAreThoseOfTheirModule(t *testing.T) {
	s := run(t, `<body style="margin: 0"><div id="box" style="width: 100px; height: 20px">box</div>`)
	for _, c := range []struct{ name, script, want string }{
		{"a point and its defaults", `JSON.stringify(new DOMPoint(1, 2))`, `{"x":1,"y":2,"z":0,"w":1}`},
		{"a point is written to", `(p => { p.x = 5; return p.x })(new DOMPoint())`, "5"},
		{"a read-only point is not", `(p => { p.x = 5; return p.x })(new DOMPointReadOnly())`, "0"},
		{"a point from a dictionary", `DOMPoint.fromPoint({ y: 3 }).y + " " + (DOMPoint.fromPoint({}) instanceof DOMPoint)`, "3 true"},
		{"a rectangle's sides", `(r => [r.top, r.right, r.bottom, r.left].join())(new DOMRect(10, 20, -5, 30))`, "20,10,50,5"},
		{"a rectangle's side when one is NaN", `new DOMRect(NaN, 0, 1, 1).left`, "NaN"},
		{"a quad's bounds", `JSON.stringify(DOMQuad.fromRect({ x: 1, y: 2, width: 3, height: 4 }).getBounds())`, `{"x":1,"y":2,"width":3,"height":4,"top":2,"right":4,"bottom":6,"left":1}`},
		{"a quad keeps its points", `(q => q.p1 === q.p1 && q.p1 instanceof DOMPoint)(new DOMQuad())`, "true"},
		{"the identity", `(m => m.is2D + " " + m.isIdentity + " " + m)(new DOMMatrix())`, "true true matrix(1, 0, 0, 1, 0, 0)"},
		{"a matrix of six numbers", `String(new DOMMatrixReadOnly([2, 0, 0, 2, 10, 10]))`, "matrix(2, 0, 0, 2, 10, 10)"},
		{"a matrix of sixteen", `new DOMMatrix([1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1]).is2D`, "false"},
		{"a matrix of five numbers", `(() => { try { new DOMMatrix([1, 2, 3, 4, 5]) } catch (e) { return e.name } })()`, "TypeError"},
		{"a matrix of a transform list", `String(new DOMMatrix("scale(2) translateX(5px) translateY(5px)"))`, "matrix(2, 0, 0, 2, 10, 10)"},
		{"a 3D transform list", `new DOMMatrix("translateZ(0)").is2D`, "false"},
		{"a transform list in ems", `(() => { try { new DOMMatrix("translateX(1em)") } catch (e) { return e.name } })()`, "SyntaxError"},
		{"a translation", `String(new DOMMatrix().translate(5, 6))`, "matrix(1, 0, 0, 1, 5, 6)"},
		{"a 3D translation", `new DOMMatrix().translate(0, 0, 1).m43`, "1"},
		{"a scale about an origin", `String(new DOMMatrix().scale(2, 2, 1, 10, 10))`, "matrix(2, 0, 0, 2, -10, -10)"},
		{"a turn, rounded", `new DOMMatrix().rotate(90).toFloat32Array().slice(0, 6).map(Math.round).join()`, "0,1,0,0,-1,0"},
		{"a skew", `new DOMMatrix().skewX(45).c.toFixed(6)`, "1.000000"},
		{"a product", `String(new DOMMatrix([2, 0, 0, 2, 0, 0]).multiply({ e: 5 }))`, "matrix(2, 0, 0, 2, 10, 0)"},
		{"an inverse", `String(new DOMMatrix([2, 0, 0, 2, 10, 10]).inverse())`, "matrix(0.5, 0, 0, 0.5, -5, -5)"},
		{"no inverse", `(m => m.is2D + " " + isNaN(m.a))(new DOMMatrix([0, 0, 0, 0, 0, 0]).inverse())`, "false true"},
		{"a point transformed", `JSON.stringify(new DOMMatrix([1, 0, 0, 1, 5, 6]).transformPoint({ x: 1, y: 1 }))`, `{"x":6,"y":7,"z":0,"w":1}`},
		{"a 3D member written", `(m => { m.m13 = 1; return m.is2D })(new DOMMatrix())`, "false"},
		{"a 2D name written", `(m => { m.e = 4; return m.m41 })(new DOMMatrix())`, "4"},
		{"members that differ", `(() => { try { DOMMatrix.fromMatrix({ a: 1, m11: 2 }) } catch (e) { return e.name } })()`, "TypeError"},
		{"a 2D matrix with a 3D member", `(() => { try { DOMMatrix.fromMatrix({ is2D: true, m33: 2 }) } catch (e) { return e.name } })()`, "TypeError"},
		{"a matrix that is not finite has no string", `(() => { try { String(new DOMMatrix([NaN, 0, 0, 1, 0, 0])) } catch (e) { return e.name } })()`, "InvalidStateError"},
		{"the matrix set from a string", `String(new DOMMatrix().setMatrixValue("translate(1px, 2px)"))`, "matrix(1, 0, 0, 1, 1, 2)"},
		{"WebKit's name for it", `WebKitCSSMatrix === DOMMatrix`, "true"},
		{"an element's rectangles", `(l => (l instanceof DOMRectList) + " " + l.length + " " + l.item(0).width + " " + l[0].height)(box.getClientRects())`, "true 1 100 20"},
		{"an attribute asked of another object", `(() => { try { Object.getOwnPropertyDescriptor(DOMPointReadOnly.prototype, "x").get.call({}) } catch (e) { return e.name } })()`, "TypeError"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}

//nolint:lll // a script is one line of its table
func TestAnElementsClientAreaIsItsPaddingBox(t *testing.T) {
	s := run(t, `<body style="margin: 0">
		<div id="box" style="width: 100px; height: 50px; padding: 5px; border: solid; border-width: 3px 7px 1px 2px">box</div>
		<span id="text" style="border: 4px solid">text</span>
		<img id="pic" style="width: 20px; height: 10px; border: 4px solid">
		<div id="gone" style="display: none; border: 4px solid"></div>
		<div id="framed" style="width: 80px; height: 80px; padding: 1px 4px 8px 16px; border: solid; border-width: 1px 50px 40px 4px; overflow: hidden"><div style="margin: -100px; width: 300px; height: 300px"></div></div>
		<div id="bars" style="width: 80px; height: 80px; overflow: scroll"></div>
		<table id="grid" style="width: 20px; height: 30px; border: 8px solid; padding: 1px"><tr><td></td></tr></table>`)
	for _, c := range []struct{ name, script, want string }{
		{"a block's padding box and borders", `[box.clientWidth, box.clientHeight, box.clientLeft, box.clientTop].join()`, "110,60,2,3"},
		{"an inline box", `[text.clientWidth, text.clientHeight, text.clientLeft, text.clientTop].join()`, "0,0,0,0"},
		{"a replaced element inline", `[pic.clientWidth, pic.clientHeight, pic.clientLeft, pic.clientTop].join()`, "20,10,4,4"},
		{"a table's border box", `(r => [grid.clientWidth === Math.round(r.width), grid.clientHeight === Math.round(r.height), grid.clientLeft, grid.clientTop].join())(grid.getBoundingClientRect())`, "true,true,0,0"},
		{"what overflows past the padding box", `[framed.scrollWidth, framed.scrollHeight, framed.clientWidth, framed.clientHeight].join()`, "216,201,100,89"},
		{"light's overlay scrollbars take no room", `[bars.clientWidth, bars.clientHeight, bars.scrollWidth, bars.scrollHeight].join()`, "80,80,80,80"},
		{"no box", `[gone.clientWidth, gone.clientHeight, gone.clientLeft, gone.clientTop].join()`, "0,0,0,0"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}

//nolint:lll // a script is one line of its table
func TestAnElementScrollsByScript(t *testing.T) {
	s := run(t, `<body style="margin: 0">
		<div id="scroller" style="overflow: scroll; width: 50px; height: 50px; position: relative"><div id="far" style="margin-top: 100px; width: 200px; height: 300px"></div></div>
		<div id="flat" style="width: 50px; height: 50px"></div>`)
	for _, c := range []struct{ name, script, want string }{
		{"scrollTop and scrollLeft set", `scroller.scrollTop = 40; scroller.scrollLeft = 30; [scroller.scrollLeft, scroller.scrollTop].join()`, "30,40"},
		{"kept within what it scrolls", `scroller.scrollTop = 1000; scroller.scrollTop`, "350"},
		{"scrollTo with numbers", `scroller.scrollTo(5, 6); [scroller.scrollLeft, scroller.scrollTop].join()`, "5,6"},
		{"scrollTo with options keeps what they leave out", `scroller.scrollTo({ top: 20 }); [scroller.scrollLeft, scroller.scrollTop].join()`, "5,20"},
		{"scrollBy", `scroller.scrollBy({ left: 10, top: -5 }); [scroller.scrollLeft, scroller.scrollTop].join()`, "15,15"},
		{"not a number is 0", `scroller.scrollTo(NaN, Infinity); [scroller.scrollLeft, scroller.scrollTop].join()`, "0,0"},
		{"an offset does not move with its parent's scrolling", `scroller.scrollTo(0, 60); far.offsetTop + " " + scroller.scrollTop`, "100 60"},
		{"an element that scrolls nothing", `flat.scrollTop = 20; flat.scrollTop`, "0"},
	} {
		if got := s.eval(c.script); got != c.want {
			t.Errorf("%s: %s is %q, want %q", c.name, c.script, got, c.want)
		}
	}
}

func TestTheDistanceBetweenTwoBoxesIsTheSameWhereverTheyAre(t *testing.T) {
	s := run(t, `<style>
		body { margin: 0; }
		.pair { height: 700.3125px; }
		.pair div { height: 40.890625px; }
		</style>
		<div class="pair"><div></div><p id="near" style="margin: 0">a</p></div>
		<div class="pair" id="second"><div></div><p id="far" style="margin: 0">a</p></div>`)

	got := s.eval(`(() => {
		const top = (id) => document.getElementById(id).getBoundingClientRect().top;
		return [top("near"), top("far") - top("second")].join();
	})()`)

	if got != "40.890625,40.890625" {
		t.Errorf("the two distances are %s", got)
	}
}
