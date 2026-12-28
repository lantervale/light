//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // the screen is driven by what it holds: its elements, its tabs, its sessions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// drawn makes a picture of 24 by 12 in the page, and shows it in an img
// that says what became of it.
const drawn = `window.said = []; window.square = (type = "image/svg+xml") => made(
		"<svg xmlns='http://www.w3.org/2000/svg' width='24' height='12'><rect width='24' height='12'/></svg>", type);
	window.sees = (address) => {
		const img = new Image();
		img.onload = () => said.push("load " + img.naturalWidth + "x" + img.naturalHeight);
		img.onerror = () => said.push("error");
		img.src = address;
		return img;
	}; 0`

func TestAPageShowsThePicturesItsScriptsMade(t *testing.T) {
	for name, c := range map[string]struct{ script, want string }{
		"in the page":     {"document.body.append(sees(square()))", "load 24x12"},
		"of no type":      {"document.body.append(sees(square('')))", "load 24x12"},
		"out of the page": {"sees(square())", "load 24x12"},
		"revoked right after": {
			"const url = square(); document.body.append(sees(url)); URL.revokeObjectURL(url)", "load 24x12",
		},
		"revoked as it loads": {
			"const url = square(), img = sees(url); img.addEventListener('load', () => URL.revokeObjectURL(url)); " +
				"document.body.append(img)", "load 24x12",
		},
		"revoked before":     {"const url = square(); URL.revokeObjectURL(url); document.body.append(sees(url))", "error"},
		"of another origin":  {"document.body.append(sees(others))", "error"},
		"of a sandbox":       {"document.body.append(sees(boxed))", "error"},
		"that is no picture": {"document.body.append(sees(made('<p>text</p>')))", "error"},
	} {
		t.Run(name, func(t *testing.T) {
			s := making(t)
			for _, in := range []string{"", "other", "boxed"} {
				s.within(in, "(() => {"+drawn+"})()")
			}
			others, boxed := s.within("other", "square()"), s.within("boxed", "square()")

			s.scriptGives("var others = '" + others + "', boxed = '" + boxed + "'; (() => {" + c.script + "})(); 0")
			s.until("the picture came or failed", func() bool { return s.scriptGives("said.length") != "0" })

			assert.Equal(t, `"`+c.want+`"`, s.scriptGives("said.join()"))
		})
	}
}

func TestAPictureThatHasComeIsNotKeptAfterItsAddressIsRevoked(t *testing.T) {
	for name, script := range map[string]string{
		"as it loads": "var url = square(); sees(url).addEventListener('load', () => URL.revokeObjectURL(url)); 0",
		"right after": "var url = square(); document.body.append(sees(url)); URL.revokeObjectURL(url); 0",
		"never shown": "URL.revokeObjectURL(square()); said.push('none'); 0",
		"in a style": `const url = square(), box = document.createElement("div");
			box.style.cssText = "width: 30px; height: 30px; background: url(" + url + ")";
			document.body.append(box);
			setTimeout(() => { URL.revokeObjectURL(url); said.push("style"); }, 300); 0`,
	} {
		t.Run(name, func(t *testing.T) {
			s := making(t)
			s.scriptGives(drawn)

			s.scriptGives(script)
			s.until("it is over", func() bool { return s.scriptGives("said.length") != "0" })

			s.until("nothing is kept", func() bool { return s.session().objects.Size() == 0 })
			assert.NotContains(t, s.scriptGives("said.join()"), "error")
		})
	}
}
