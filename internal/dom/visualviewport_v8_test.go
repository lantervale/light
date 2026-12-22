//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import "testing"

func TestTheVisualViewportIsThePagesView(t *testing.T) {
	s := run(t, `<p>page</p>`)
	for _, c := range []struct{ what, expression, want string }{
		{"its size is the view's", `[visualViewport.width, visualViewport.height].join()`, "800,600"},
		{"it stands at the view's corner", `[visualViewport.offsetLeft, visualViewport.offsetTop].join()`, "0,0"},
		{"in the page, it is where the view is", `visualViewport.pageLeft === scrollX && visualViewport.pageTop === scrollY`,
			"true"},
		{"the page is not pinched", `visualViewport.scale`, "1"},
		{"it is one object", `visualViewport === window.visualViewport`, "true"},
		{"its class", `[visualViewport instanceof VisualViewport, visualViewport instanceof EventTarget,
			Object.prototype.toString.call(visualViewport)].join()`, "true,true,[object VisualViewport]"},
		{"a script makes none", `(() => { try { new VisualViewport() } catch (e) { return e.name } })()`, "TypeError"},
		{"its values are not written", `(() => { visualViewport.width = 1; return visualViewport.width })()`, "800"},
	} {
		if got := s.eval(c.expression); got != c.want {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
	}
}

func TestTheVisualViewportHearsItsEvents(t *testing.T) {
	s := run(t, `<p>page</p>`)
	got := s.eval(`(() => {
		const heard = [];
		for (const type of ["resize", "scroll", "scrollend"]) {
			heard.push(visualViewport["on" + type]);
			visualViewport["on" + type] = (event) => heard.push("on" + event.type);
			visualViewport.addEventListener(type, (event) => heard.push(event.target === visualViewport));
			visualViewport.dispatchEvent(new Event(type));
		}
		return heard.map(String).join();
	})()`)
	if want := "null,onresize,true,null,onscroll,true,null,onscrollend,true"; got != want {
		t.Errorf("the viewport heard %q, want %q", got, want)
	}
}

func TestAPageMayReplaceTheVisualViewport(t *testing.T) {
	s := run(t, `<script>var visualViewport = "mine"</script>`)
	if got := s.eval(`window.visualViewport`); got != "mine" {
		t.Errorf("visualViewport is %q, want the page's own", got)
	}
}
