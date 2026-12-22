//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // reaches the screen's window

import (
	"net/url"
	"strings"
	"testing"

	"github.com/lantervale/ember/geom"
)

// lazyPage loads its picture once it is less than 200 px under the
// view, as most of the Web does.
const lazyPage = `<!DOCTYPE html><style>html, body { margin: 0 } div { height: 3000px }</style><div></div>
	<img id="late" data-src="/late.svg" width="100" height="100"><div></div><script>
	new IntersectionObserver((entries, observer) => {
		for (const { target, isIntersecting } of entries) {
			if (!isIntersecting) continue;
			target.src = target.dataset.src;
			observer.unobserve(target);
		}
	}, { rootMargin: "200px" }).observe(document.getElementById("late"));
	</script>`

func TestAPictureAnObserverLoadsIsAskedForAsItComesNearTheView(t *testing.T) {
	srv, seen := answers(t, map[string]answer{
		"/":         typed("text/html", lazyPage),
		"/late.svg": typed("image/svg+xml", `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"/>`),
	})
	d := drive(t)
	d.begin(`{}`)
	d.open(srv.URL + "/")

	tall := d.run(`return innerHeight`)
	d.run(`scrollTo(0, 3000 - innerHeight - 300)`)
	d.run(`return new Promise((done) => setTimeout(done, 200))`)
	if got := seen.count("/late.svg"); got != 0 {
		t.Fatalf("a picture 300 px under a view of %s was asked for %d times", tall, got)
	}
	d.run(`scrollBy(0, 150)`)
	d.run(`return new Promise((done) => { late.complete && late.src ? done() : late.onload = done })`)
	if got := seen.count("/late.svg"); got != 1 {
		t.Errorf("the picture near the view was asked for %d times", got)
	}
}

const watchedPage = `<!DOCTYPE html>
	<style>html, body { margin: 0 } #in { height: 100px } #end { height: 2000px }</style>
	<div id="in"></div><div id="end"></div><script>
	var heard = [];
	new IntersectionObserver(([e]) => {
		const root = e.rootBounds ? e.rootBounds.width + "x" + e.rootBounds.height : "no root";
		heard.push((e.isIntersecting ? "in " : "out ") + e.intersectionRatio + " of " + root);
	}, { threshold: [0, 1] }).observe(document.getElementById("in"));
	new ResizeObserver(([e]) => heard.push("wide " + e.contentRect.width)).observe(document.getElementById("in"));
	</script>`

func TestWhatIsInAFrameIsInViewAsItsFrameIs(t *testing.T) {
	inner := map[string]answer{"/inner": typed("text/html", watchedPage)}
	other, _ := answers(t, inner)
	at, err := url.Parse(other.URL)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, src, root string }{
		{"of the page's origin", "/inner", "1024x"},
		{"of another", "http://localhost:" + at.Port() + "/inner", "no root"},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv, _ := answers(t, map[string]answer{
				"/": typed("text/html", `<!DOCTYPE html>
					<style>body { margin: 0 } iframe { border: 0; display: block }</style>
					<div style="height: 1000px"></div><iframe id="f" src="`+c.src+`" width="300" height="200"></iframe>
					<div style="height: 3000px"></div><script></script>`),
				"/inner": inner["/inner"],
			})
			s := show(t)
			s.visit(srv.URL + "/")
			scripts := s.innerScripts()
			if got := s.hears(scripts); got != `"wide 300,out 0 of `+c.root+s.tall(c.root)+`"` {
				t.Errorf("under the view it hears %s", got)
			}

			page := s.shownPage().Doc
			view, _ := s.doc.BoxOf(s.host)
			page.SetScroll(page.HTML(), geom.V2(0, 1050-view.H))
			s.rests()
			if got := s.hears(scripts); !strings.HasPrefix(got, `"in 0.5 of `) {
				t.Errorf("half in view it hears %s", got)
			}
			page.SetScroll(page.HTML(), geom.V2(0, 600))
			s.rests()
			if got := s.hears(scripts); !strings.HasPrefix(got, `"in 1 of `) {
				t.Errorf("in view it hears %s", got)
			}
			s.changes(`f.width = 200`)
			if got := s.hears(scripts); got != `"wide 200"` {
				t.Errorf("made narrower it hears %s", got)
			}
			s.changes(`f.style.display = "none"`)
			if got := s.hears(scripts); !strings.Contains(got, `out 0 of `) {
				t.Errorf("hidden it hears %s", got)
			}
		})
	}
}

// changes runs a script in the page, and the frames that follow.
func (s *shown) changes(script string) {
	s.t.Helper()
	if _, err := s.session().scripts.rt.Evaluate(script); err != nil {
		s.t.Fatal(err)
	}
	s.rests()
}

// tall is the height of the page's view after the width a root is
// expected to have.
func (s *shown) tall(root string) string {
	if root == "no root" {
		return ""
	}
	return s.within("", `innerHeight`)
}

func TestAPageThatWatchesLeavesItsWindowAtRest(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", watchedPage)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.rests()
	s.hears(s.session().scripts.rt)

	s.frame()
	if !s.win.FrameKept() {
		t.Error("a frame where nothing moved is drawn afresh")
	}
	if now, _ := s.win.TakeFrameRequest(); now {
		t.Error("a page that rests asks for another frame")
	}
	if got := s.hears(s.session().scripts.rt); got != `""` {
		t.Errorf("a page that rests hears %s", got)
	}
}

func TestWhatAHoverClipsLeavesTheView(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", `<!DOCTYPE html>
		<style>html, body { margin: 0 } #box { width: 100px; height: 100px } #box:hover { overflow: hidden }
		#in { position: relative; left: 200px; width: 50px; height: 50px }</style>
		<div id="box"><div id="in"></div></div><script>
		var heard = [];
		new IntersectionObserver(([e]) => heard.push(e.isIntersecting ? "in" : "out")).observe(document.getElementById("in"));
		</script>`)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.rests()
	scripts := s.session().scripts.rt
	if got := s.hears(scripts); got != `"in"` {
		t.Fatalf("at first the page hears %s", got)
	}

	s.in.SetMouse(s.inPage("box"))
	s.rests()
	if got := s.hears(scripts); got != `"out"` {
		t.Errorf("clipped by a hover it hears %s", got)
	}
	s.in.SetMouse(geom.V2(1, 1))
	s.rests()
	if got := s.hears(scripts); got != `"in"` {
		t.Errorf("clipped no more it hears %s", got)
	}
}
