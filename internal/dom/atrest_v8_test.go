//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/internal/webdom"
	"github.com/lantervale/light/pkg/fetch"
)

func TestAPageAtRestIsNotReadForItsSheetsAgain(t *testing.T) {
	s := run(t, styledPage)
	s.wide(100, "the page loaded")

	// A text written past the tree, which counts what changes it, shows
	// whether a frame read the page.
	text := webdom.FirstChild(s.page.Tree.ByID("own"))
	webdom.SetText(text, "#box { width: 200px }")
	s.wide(100, "a frame with nothing changed")

	box := s.page.Tree.ByID("box")
	s.page.Tree.SetAttr(box, "lang", "en")
	s.wide(200, "the frame after a change")
}

// BenchmarkAFrameOfALongPageAtRest is what light does each frame of a
// page of 8,000 elements in which nothing happens.
func BenchmarkAFrameOfALongPageAtRest(b *testing.B) {
	loader := &web.Loader{Client: fetch.New(walled{}), Scripts: true}
	rows := strings.Repeat(`<p>A <a href="#">row</a> <b>of</b> <i>it</i></p>`, 2000)
	page := loader.Local(address, rows, web.Links{})
	rt, err := dom.New(page, dom.Host{})
	if err != nil {
		b.Fatal(err)
	}
	defer rt.Close()
	rt.Start()
	rt.Frame()

	for b.Loop() {
		rt.Frame()
	}
}
