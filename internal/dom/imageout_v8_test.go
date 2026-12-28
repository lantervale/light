//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// wide is a picture of 24 by 12.
const wide = "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='24' height='12'%3E" +
	"%3Crect width='24' height='12'/%3E%3C/svg%3E"

func TestAnImageOutOfThePageLoads(t *testing.T) {
	const page = `<script>var seen = [];
		const image = (src, more = {}) => {
			const img = Object.assign(new Image(), more);
			img.onload = () => seen.push("load " + img.naturalWidth + "x" + img.naturalHeight + " " + img.complete);
			img.onerror = () => seen.push("error " + img.naturalWidth);
			img.src = src;
			return img;
		};</script>`
	for name, c := range map[string]struct{ script, want string }{
		"one a script made": {`image("` + wide + `")`, "load 24x12 true"},
		"its size": {
			`const i = image("` + wide + `"); i.addEventListener("load", () => seen.push(i.width, i.height))`,
			"load 24x12 true,24,12",
		},
		"its size as said": {
			`const i = image("` + wide + `", { width: 5 }); i.addEventListener("load", () => seen.push(i.width, i.height))`,
			"load 24x12 true,5,12",
		},
		"one of markup": {
			`const d = document.createElement("div"); d.innerHTML = "<img>"; const i = d.firstChild;
				i.onload = () => seen.push("markup"); i.src = "` + wide + `"`,
			"markup",
		},
		"one that is none": {`image("data:image/png,none")`, "error 0"},
		"decoded":          {`image("` + wide + `").decode().then(() => seen.push("decoded"))`, "decoded,load 24x12 true"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, page)

			s.eval(`(() => {` + c.script + `})(); 0`)
			s.frames("it was told", func() bool {
				s.layout()
				return s.eval(`seen.join()`) == c.want
			})

			assert.Equal(t, c.want, s.eval(`seen.join()`))
		})
	}
}

// A page that waits for each of its images would wait for ever otherwise.
func TestAnImageOfAnEmptyAddressIsBroken(t *testing.T) {
	address := strings.ReplaceAll(wide, " ", "%20")
	for name, c := range map[string]struct{ page, script, want string }{
		"in the page": {page: `<img id="i" src="" onerror="seen.push('error')">`, want: "error true 0"},
		"of spaces":   {page: `<img id="i" src="  " onerror="seen.push('error')">`, want: "error true 0"},
		"out of the page": {
			script: `window.i = new Image(); i.onerror = () => seen.push("error"); i.src = ""`,
			want:   "error true 0",
		},
		"after a picture": {
			page:   `<img id="i" src="` + wide + `">`,
			script: `i.onerror = () => seen.push("error"); i.src = ""`,
			want:   "error true 0",
		},
		"with a srcset": {
			page: `<img id="i" src="" srcset="` + address + `" onload="seen.push('load')">`,
			want: "load true 24",
		},
		"with a source": {
			page: `<picture><source srcset="` + address + `"><img id="i" src="" onload="seen.push('load')"></picture>`,
			want: "load true 24",
		},
		"with no src": {page: `<img id="i" onerror="seen.push('error')">`, script: `seen.push("none")`, want: "none true 0"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<script>var seen = [];</script>`+c.page)
			s.eval(c.script + `; 0`)

			const told = `[seen.join(), i.complete, i.naturalWidth].join(" ")`
			s.frames("it was told", func() bool {
				s.layout()
				return s.eval(told) == c.want
			})

			for range 5 {
				s.rt.Frame()
				s.layout()
			}
			assert.Equal(t, c.want, s.eval(told), "told once")
		})
	}
}

// An img may have pictures to choose from and none that it can show.
func TestAnImageThatChoosesNothingIsNotLoading(t *testing.T) {
	address := strings.ReplaceAll(wide, " ", "%20")
	const (
		broken = `src="" onerror="seen.push('error')" onload="seen.push('load')"`
		unsaid = `onerror="seen.push('error')" onload="seen.push('load')"`
	)
	in := func(source, img string) string {
		return `<picture><source ` + source + `><img id="i" ` + img + `></picture>`
	}
	for name, c := range map[string]struct{ page, script, want string }{
		"an empty srcset":            {page: `<img id="i" srcset="" ` + broken + `>`, want: "error true"},
		"a srcset of commas":         {page: `<img id="i" srcset=" , " ` + broken + `>`, want: "error true"},
		"a source of an empty one":   {page: in(`srcset=""`, broken), want: "error true"},
		"a source of an unread type": {page: in(`type="image/none" srcset="`+address+`"`, broken), want: "error true"},
		"a source for wider screens": {
			page: in(`media="(min-width: 9000px)" srcset="`+address+`"`, broken),
			want: "error true",
		},
		"an empty srcset, no src": {page: `<img id="i" srcset="" ` + unsaid + `>`, want: " true"},
		"such a source, no src": {
			page: in(`media="(min-width: 9000px)" srcset="`+address+`"`, unsaid),
			want: " true",
		},
		"one given a picture since": {
			page:   in(`media="(min-width: 9000px)" srcset="`+address+`"`, broken),
			script: `i.srcset = "` + address + `"`,
			want:   "error,load true",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<script>var seen = [];</script>`+c.page)
			const told = `[seen.join(), i.complete].join(" ")`
			settled := func(want string) {
				s.frames("it settled", func() bool {
					s.layout()
					return s.eval(told) == want
				})
			}

			if c.script != "" {
				settled("error true")
				s.eval(c.script + `; 0`)
			}
			settled(c.want)

			for range 5 {
				s.rt.Frame()
				s.layout()
			}
			assert.Equal(t, c.want, s.eval(told), "told once")
		})
	}
}

func TestALazyImageOutOfThePageDoesNotLoad(t *testing.T) {
	s := run(t, `<script>var seen = [];
		const img = new Image();
		img.loading = "lazy";
		img.onload = () => seen.push("load");
		img.src = "`+wide+`";</script>`)

	for range 10 {
		s.rt.Frame()
		s.layout()
	}

	assert.Empty(t, s.eval(`seen.join()`))
}

func TestTheNaturalSizeOfAnImageIsItsPictures(t *testing.T) {
	s := run(t, `<img id="shown" style="width: 100px; height: 90px; padding: 3px" src="`+wide+`">
		<img id="hidden" style="display: none" src="`+wide+`"><img id="none">`)
	s.frames("the pictures came", func() bool {
		s.layout()
		return s.eval(`String(shown.complete && hidden.complete)`) == "true"
	})

	for id, want := range map[string]string{
		"shown":  "24,12,100,90",
		"hidden": "24,12,24,12",
		"none":   "0,0,0,0",
	} {
		sizes := `(({ naturalWidth, naturalHeight, width, height }) => [naturalWidth, naturalHeight, width, height].join())`
		assert.Equal(t, want, s.eval(sizes+`(document.getElementById("`+id+`"))`), id)
	}
}

func TestAPictureForADenserScreenHasItsSizeInPx(t *testing.T) {
	s := run(t, `<img id="twice" srcset="`+strings.ReplaceAll(wide, " ", "%20")+` 2x">`)
	s.frames("the picture came", func() bool {
		s.layout()
		return s.eval(`twice.naturalWidth`) != "0"
	})

	assert.Equal(t, "12,6", s.eval(`[twice.naturalWidth, twice.naturalHeight].join()`))
}

// Pages read markup they do not trust in such documents: nothing there may
// reach out.
func TestAnImageOfNoPageLoadsNothing(t *testing.T) {
	const held = `Object.assign(document.createElement("template"), { innerHTML: "<b><img></b>" }).content`
	const removed = `((node) => { node.remove(); return node; })`
	for name, img := range map[string]string{
		"in a clone of a template's":   held + `.cloneNode(true).querySelector("img")`,
		"a clone from a template":      held + `.querySelector("img").cloneNode()`,
		"a clone of such a clone":      held + `.querySelector("img").cloneNode().cloneNode()`,
		"taken out of a template":      removed + `(` + held + `.querySelector("img"))`,
		"in what was taken out of one": removed + `(` + held + `.firstChild).firstChild`,
		"emptied out of a template": `((all) => { const img = all.querySelector("img");
			all.firstChild.innerHTML = ""; return img; })(` + held + `)`,
		"parsed":       `new DOMParser().parseFromString("<img>", "text/html").images[0]`,
		"made by hand": `document.implementation.createHTMLDocument().createElement("img")`,
		"held by a template": `Object.assign(document.createElement("template"), { innerHTML: "<b><img></b>" })
			.content.querySelector("img")`,
		"adopted by one": `document.implementation.createHTMLDocument().adoptNode(new Image())`,
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<script>var seen = [];</script>`)

			s.eval(`(() => {
				const img = window.held = ` + img + `;
				img.onload = () => seen.push("load");
				img.onerror = () => seen.push("error");
				img.src = "` + wide + `";
				seen.push(img.naturalWidth, img.complete);
			})(); 0`)
			for range 10 {
				s.rt.Frame()
				s.layout()
			}

			assert.Equal(t, "0,true", s.eval(`seen.join()`))
		})
	}
}

func TestADensityIsThatOfTheWholeAddress(t *testing.T) {
	address := strings.ReplaceAll(wide, " ", "%20")
	for name, c := range map[string]struct{ set, want string }{
		"its own":                 {address + " 2x", "12"},
		"after one it is part of": {"x" + address + " 0.1x, " + address + " 2x", "12"},
		"of none":                 {address, "24"},
		"of none, before others":  {address + ", other.png 0.1x", "24"},
		"with spaces":             {" ,\n " + address + "  4x ,", "6"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<img id="i" srcset="`+c.set+`">`)

			s.frames("the picture came", func() bool {
				s.layout()
				return s.eval(`i.naturalWidth`) != "0"
			})

			assert.Equal(t, c.want, s.eval(`i.naturalWidth`))
		})
	}
}

// What a page takes from a template to use is the page's own again.
func TestAnImageThatAPageTakesFromATemplateLoads(t *testing.T) {
	const held = `Object.assign(document.createElement("template"), { innerHTML: "<b><img></b>" }).content`
	for name, img := range map[string]string{
		"imported": `document.importNode(` + held + `, true).querySelector("img")`,
		"adopted":  `document.adoptNode(` + held + `.querySelector("img"))`,
		"put in an element of the page's": `((into, all) => { into.append(all); return into.querySelector("img"); })(` +
			`document.createElement("div"), ` + held + `.cloneNode(true))`,
		"put in one, then taken out": `((into, img) => { into.append(img); img.remove(); return img; })(` +
			`document.createElement("div"), ` + held + `.querySelector("img"))`,
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<script>var seen = [];</script>`)

			s.eval(`(() => {
				const img = window.held = ` + img + `;
				img.onload = () => seen.push("load " + img.naturalWidth);
				img.src = "` + wide + `";
			})(); 0`)
			s.frames("it was told", func() bool {
				s.layout()
				return s.eval(`seen.length`) != "0"
			})

			assert.Equal(t, "load 24", s.eval(`seen.join()`))
		})
	}
}
