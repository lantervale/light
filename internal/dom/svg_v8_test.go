//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/lantervale/ember/ui"

	"github.com/lantervale/light/internal/dom"
)

func (s *scripted) picture(id string) string {
	s.t.Helper()
	address, _ := ui.PictureOf(s.byID(id))
	text, err := url.PathUnescape(address)
	if err != nil {
		s.t.Fatal(err)
	}
	return text
}

func TestAnSvgAScriptChangesIsDrawnAgain(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<body style="margin: 0"><svg id="icon" viewBox="0 0 24 24" width="24"><path id="shape" d="M0 0h24v24z"/></svg>
		<div id="host"></div>`, dom.Host{})
	if got := s.picture("icon"); !strings.Contains(got, `d="M0 0h24v24z"`) {
		t.Fatalf("the page's own svg is %s", got)
	}
	s.eval(`shape.setAttribute("d", "M0 0h12v12z");
		const dot = document.createElementNS("http://www.w3.org/2000/svg", "circle");
		dot.setAttribute("r", "5");
		icon.appendChild(dot);
		icon.setAttribute("viewBox", "0 0 12 12");
		icon.style.width = "60px"`)
	s.frames("the svg drawn again", func() bool {
		got := s.picture("icon")
		return strings.Contains(got, `d="M0 0h12v12z"`) && strings.Contains(got, `<circle r="5">`) &&
			strings.Contains(got, `viewBox="0 0 12 12"`)
	})
	s.layout()
	if box := s.page.Doc.BorderBox(s.byID("icon")); box.W != 60 || box.H != 60 {
		t.Errorf("the svg is %v by %v, want 60 by 60", box.W, box.H)
	}
	s.eval(`shape.remove();
		host.innerHTML = '<svg id="made" width="16" height="16" viewBox="0 0 16 16"><rect width="16" height="16"/></svg>'`)
	s.frames("the shape gone", func() bool { return !strings.Contains(s.picture("icon"), "<path") })
	s.layout()
	box := s.page.Doc.BorderBox(s.byID("made"))
	if box.W != 16 || box.H != 16 || !strings.Contains(s.picture("made"), "<rect") {
		t.Errorf("the svg a script wrote is %v by %v: %s", box.W, box.H, s.picture("made"))
	}
	if got := s.eval(
		`[made.getBoundingClientRect().width, made.firstChild.tagName, icon.children.length].join()`,
	); got != "16,rect,1" {
		t.Errorf("the script reads %s", got)
	}
	s.quiet()
}

func TestAnSvgAScriptMakesIsDrawn(t *testing.T) {
	s := &scripted{t: t}
	s.start(`<body style="margin: 0"><div id="host"></div><svg id="round" width="20" height="20"></svg>`, dom.Host{})
	s.eval(`const make = (tag, attributes) => {
			const made = document.createElementNS("http://www.w3.org/2000/svg", tag);
			for (const name in attributes) made.setAttribute(name, attributes[name]);
			return made;
		};
		const icon = make("svg", { id: "icon", viewBox: "0 0 24 24", width: "24", height: "24" });
		icon.appendChild(make("path", { id: "shape", d: "M0 0h24v24z" }));
		host.appendChild(icon);
		round.appendChild(make("svg", { id: "inner", width: "5", height: "5" }))`)
	s.layout()

	box := s.page.Doc.BorderBox(s.byID("icon"))
	if box.W != 24 || box.H != 24 || !strings.Contains(s.picture("icon"), `d="M0 0h24v24z"`) {
		t.Errorf("the svg a script made is %v by %v: %s", box.W, box.H, s.picture("icon"))
	}
	s.frames("the one inside another drawn with it", func() bool {
		return strings.Contains(s.picture("round"), `<svg id="inner"`)
	})

	s.eval(`shape.setAttribute("d", "M0 0h12v12z")`)
	s.frames("the svg drawn again", func() bool { return strings.Contains(s.picture("icon"), `d="M0 0h12v12z"`) })
	s.eval(`host.appendChild(icon.cloneNode(true)).id = "copy"`)
	s.layout()
	if width := s.page.Doc.BorderBox(s.byID("copy")).W; width != 24 {
		t.Errorf("a copy of it is %v wide", width)
	}
	s.quiet()
}

func TestTheConsoleShowsAnSvgElementByItsNameAndClasses(t *testing.T) {
	s := run(t, `<svg id="icon" class="big  round"><path/></svg><p class=" lead ">words</p>`)

	for _, c := range []struct{ expression, want string }{
		{"icon", "<svg#icon.big.round>"},
		{"icon.firstChild", "<path>"},
		{`document.querySelector("p")`, "<p.lead>"},
	} {
		if got := s.eval(c.expression); got != c.want {
			t.Errorf("%s is shown as %s, want %s", c.expression, got, c.want)
		}
	}
}

func TestAScriptReadsAndChangesThePictureAnImgChose(t *testing.T) {
	var pixel bytes.Buffer
	if err := png.Encode(&pixel, image.NewNRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pixel.Bytes())
	}))
	t.Cleanup(site.Close)
	dir := site.URL + "/dir/"
	s := &scripted{t: t, at: dir + "page.html"}
	s.start(`<img id="pic" src="small.png" srcset="mid.png 600w, big.png 1200w" sizes="40vw"><img id="plain" src="a.png">`,
		dom.Host{})
	if got := s.eval(`[pic.currentSrc, pic.src, plain.currentSrc].join()`); got != dir+"mid.png,"+
		dir+"small.png,"+dir+"a.png" {
		t.Errorf("the script reads %s", got)
	}
	s.eval(`pic.sizes = "100vw"; plain.srcset = "b.png 1x"`)
	s.frames("the imgs choosing again", func() bool {
		return s.eval(`[pic.currentSrc, plain.currentSrc, pic.getAttribute("src")].join()`) ==
			dir+"big.png,"+dir+"b.png,small.png"
	})
	s.eval(`pic.removeAttribute("srcset")`)
	s.frames("the img showing its src without its srcset", func() bool {
		got, _ := ui.PictureOf(s.byID("pic"))
		return got == "small.png"
	})
	s.quiet()
}
