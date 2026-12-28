//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/lantervale/light/internal/dom"
	"github.com/lantervale/light/internal/web"
	"github.com/lantervale/light/pkg/fetch"
)

// BenchmarkAHostCallOfThePage is a page's script asking light what does
// nothing but one host call: whether a node is in the page. It reports
// the CPU time of one.
func BenchmarkAHostCallOfThePage(b *testing.B) {
	loader := &web.Loader{Client: fetch.New(walled{}), Scripts: true}
	page := loader.Local(address, `<div id="container"></div>`, web.Links{})
	rt, err := dom.New(page, dom.Host{Budget: time.Minute})
	if err != nil {
		b.Fatal(err)
	}
	defer rt.Close()
	rt.Start()
	source := `for (let i = 0; i < ` + strconv.Itoa(b.N) + `; ++i) container.isConnected`
	began := cpu()
	b.ResetTimer()
	_, err = rt.Evaluate(source)
	if err != nil {
		b.Fatal(err)
	}
	b.StopTimer()
	used := cpu() - began
	b.ReportMetric(float64(used.Nanoseconds())/float64(b.N), "cpu-ns/op")
}

// BenchmarkAGlobalNameOfThePage is a page's script naming an element
// by its id as a global, as `container.appendChild(…)` does. It reports
// the CPU time of one.
func BenchmarkAGlobalNameOfThePage(b *testing.B) {
	loader := &web.Loader{Client: fetch.New(walled{}), Scripts: true}
	page := loader.Local(address, `<div id="container"></div>`, web.Links{})
	rt, err := dom.New(page, dom.Host{Budget: time.Minute})
	if err != nil {
		b.Fatal(err)
	}
	defer rt.Close()
	rt.Start()
	source := `for (let i = 0; i < ` + strconv.Itoa(b.N) + `; ++i) container`
	began := cpu()
	b.ResetTimer()
	_, err = rt.Evaluate(source)
	if err != nil {
		b.Fatal(err)
	}
	b.StopTimer()
	used := cpu() - began
	b.ReportMetric(float64(used.Nanoseconds())/float64(b.N), "cpu-ns/op")
}

// BenchmarkAGlobalNameOfAChangingPage is a page's script appending a new
// span to an element it names as a global, in a browser that has windows
// and answers on the frame's goroutine, as has-complexity.html does
// 75,000 times. It reports the CPU time of one, the span's making
// included.
func BenchmarkAGlobalNameOfAChangingPage(b *testing.B) {
	loader := &web.Loader{Client: fetch.New(walled{}), Scripts: true}
	page := loader.Local(address, `<div id="container"></div>`, web.Links{})
	host := dom.Host{
		Budget:  time.Minute,
		Ask:     func(dom.Question) bool { return true },
		Windows: &tab{closed: map[int]bool{}},
	}
	rt, err := dom.New(page, host)
	if err != nil {
		b.Fatal(err)
	}
	defer rt.Close()
	rt.Start()

	source := `for (let i = 0; i < ` + strconv.Itoa(b.N) + `; ++i) container.appendChild(document.createElement("span"))`
	began := cpu()
	b.ResetTimer()
	_, err = rt.Evaluate(source)
	if err != nil {
		b.Fatal(err)
	}
	b.StopTimer()
	used := cpu() - began
	b.ReportMetric(float64(used.Nanoseconds())/float64(b.N), "cpu-ns/op")
}

// BenchmarkAnAppendOfThePage is a page's script appending a new span to
// an element it holds, as has-complexity.html does 75,000 times. It
// reports the CPU time of one, the span's making included.
func BenchmarkAnAppendOfThePage(b *testing.B) {
	loader := &web.Loader{Client: fetch.New(walled{}), Scripts: true}
	page := loader.Local(address, `<div id="container"></div>`, web.Links{})
	rt, err := dom.New(page, dom.Host{Budget: time.Minute})
	if err != nil {
		b.Fatal(err)
	}
	defer rt.Close()
	rt.Start()
	source := `{ const held = document.getElementById("container"); for (let i = 0; i < ` + strconv.Itoa(b.N) +
		`; ++i) held.appendChild(document.createElement("span")) }`
	began := cpu()
	b.ResetTimer()
	_, err = rt.Evaluate(source)
	if err != nil {
		b.Fatal(err)
	}
	b.StopTimer()
	used := cpu() - began
	b.ReportMetric(float64(used.Nanoseconds())/float64(b.N), "cpu-ns/op")
}

// BenchmarkALiveListAfterAGlobalName is a page's script naming an
// element as a global, then reading a live list's length: a question
// that changes nothing leaves the list as it read the tree. It reports
// the CPU time of one name and one length.
func BenchmarkALiveListAfterAGlobalName(b *testing.B) {
	loader := &web.Loader{Client: fetch.New(walled{}), Scripts: true}
	page := loader.Local(address, `<div id="container"><p></p><p></p><p></p></div>`, web.Links{})
	rt, err := dom.New(page, dom.Host{Budget: time.Minute})
	if err != nil {
		b.Fatal(err)
	}
	defer rt.Close()
	rt.Start()
	source := `{ const kids = document.getElementById("container").childNodes; for (let i = 0; i < ` +
		strconv.Itoa(b.N) + `; ++i) { container; kids.length } }`
	began := cpu()
	b.ResetTimer()
	_, err = rt.Evaluate(source)
	if err != nil {
		b.Fatal(err)
	}
	b.StopTimer()
	used := cpu() - began
	b.ReportMetric(float64(used.Nanoseconds())/float64(b.N), "cpu-ns/op")
}

// BenchmarkARemovalOfThePage is a page's script removing the last child
// of an element it names by its id, as has-complexity.html does 25,000
// times. It reports the CPU time of one, the name's lookup included.
func BenchmarkARemovalOfThePage(b *testing.B) {
	loader := &web.Loader{Client: fetch.New(walled{}), Scripts: true}
	page := loader.Local(address, `<div id="container"></div>`, web.Links{})
	rt, err := dom.New(page, dom.Host{Budget: time.Minute})
	if err != nil {
		b.Fatal(err)
	}
	defer rt.Close()
	rt.Start()
	_, err = rt.Evaluate(`{ const held = document.getElementById("container"); for (let i = 0; i < ` + strconv.Itoa(b.N) +
		`; ++i) held.appendChild(document.createElement("span")) }`)
	if err != nil {
		b.Fatal(err)
	}
	source := `for (let i = 0; i < ` + strconv.Itoa(b.N) + `; ++i) container.lastChild.remove()`
	began := cpu()
	b.ResetTimer()
	_, err = rt.Evaluate(source)
	if err != nil {
		b.Fatal(err)
	}
	b.StopTimer()
	used := cpu() - began
	b.ReportMetric(float64(used.Nanoseconds())/float64(b.N), "cpu-ns/op")
}
