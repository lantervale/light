//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAPageHearsOfThePictureOfAnImageButton asks what Chrome 158 was asked: what the button b was
// told, then its width and its height.
func TestAPageHearsOfThePictureOfAnImageButton(t *testing.T) {
	const page = `<body><input id="b"><script>
		const b = document.getElementById("b"), seen = [], picture = "` + wide + `", none = "data:image/png,none";
		for (const type of ["load", "error"]) b.addEventListener(type, (e) => seen.push(e.type + (e.bubbles ? "^" : "")));
		const state = () => [...seen, b.width + "x" + b.height].join(" ");
	</script>`
	for name, c := range map[string]struct{ script, want string }{
		"shown":                    {`b.type = "image"; b.src = picture`, "load 24x12"},
		"its type said last":       {`b.src = picture; b.type = "image"`, "load 24x12"},
		"one that is none":         {`b.type = "image"; b.alt = ""; b.src = none`, "error 0x0"},
		"an empty address":         {`b.type = "image"; b.alt = ""; b.src = ""`, "error 0x0"},
		"a width of its own":       {`b.type = "image"; b.src = picture; b.width = 48`, "load 48x24"},
		"padding":                  {`b.type = "image"; b.src = picture; b.style.padding = "5px"`, "load 24x12"},
		"out of the page":          {`b.type = "image"; b.src = picture; b.remove()`, "load 24x12"},
		"out of the page, a width": {`b.type = "image"; b.src = picture; b.width = 48; b.remove()`, "load 48x12"},
		"written in capitals":      {`b.setAttribute("type", "IMAGE"); b.src = picture`, "load 24x12"},
		"of markup": {
			`const holder = document.createElement("div"); b.remove(); document.body.append(holder);
				holder.innerHTML = "<input type=image onload=seen.push(1) src=\"" + picture + "\">"`,
			"1 0x0",
		},
		"a srcset, which it has not": {`b.type = "image"; b.setAttribute("srcset", none); b.src = picture`, "load 24x12"},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, page)

			s.eval(`(() => {` + c.script + `})(); 0`)
			s.frames("it was told", func() bool { return s.eval(`seen.length`) != "0" })
			s.layout()

			assert.Equal(t, c.want, s.eval(`state()`))
		})
	}
}

// TestOnlyAnImageButtonHasAPicture: a field of another type is told nothing, and has no size to say.
func TestOnlyAnImageButtonHasAPicture(t *testing.T) {
	for name, script := range map[string]string{
		"a text field":             `b.type = "text"`,
		"a submit button":          `b.type = "submit"`,
		"no longer an image":       `b.type = "image"; b.type = "text"`,
		"a type that nobody knows": `b.setAttribute("type", "picture")`,
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, `<body><input id="b"><img id="i"><script>
				const seen = [];
				for (const type of ["load", "error"]) b.addEventListener(type, () => seen.push(type));
				let last = false;
				i.onload = () => { last = true; };
				b.width = 48;
			</script>`)

			s.eval(`(() => {` + script + `; b.src = "` + wide + `"; i.src = "` + wide + `"; })(); 0`)
			s.frames("the img after it was told", func() bool { return s.eval(`last`) == "true" })

			assert.Equal(t, "0x0 48", s.eval(`[...seen, b.width + "x" + b.height, b.getAttribute("width")].join(" ")`))
		})
	}
}
