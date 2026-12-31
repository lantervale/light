//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestAPictureTellsOfItsLoadHoweverItWasPutIn asks what Chrome 158 was asked. Each script makes a
// picture, has heard listen to it, and may wait by await rest().
func TestAPictureTellsOfItsLoadHoweverItWasPutIn(t *testing.T) {
	const page = `<body><div id="h"></div><script>
		const seen = [], m = '<img src="' + "` + wide + `" + '">', none = '<img src="data:image/png,none">';
		const h = document.getElementById("h");
		const heard = (img) => {
			for (const type of ["load", "error"]) img.addEventListener(type, () => seen.push(type));
			return img;
		};
		const rest = () => new Promise((done) => setTimeout(done, 40));
		const made = (markup) => Object.assign(document.createElement("div"), { innerHTML: markup });
		const parsed = (markup) => new DOMParser().parseFromString(markup, "text/html").body.firstChild;
		const template = (markup) => Object.assign(document.createElement("template"), { innerHTML: markup }).content;
		let over = false;
	</script>`
	for name, c := range map[string]struct{ script, want string }{
		"outerHTML": {
			`const p = document.createElement("p"); h.append(p); p.outerHTML = m; heard(h.firstChild)`,
			"load",
		},
		"insertAdjacentHTML": {
			`h.insertAdjacentHTML("beforeend", m); heard(h.firstChild)`,
			"load",
		},
		"one that fails": {
			`h.insertAdjacentHTML("beforeend", none); heard(h.firstChild)`,
			"error",
		},
		"a fragment": {
			`const f = document.createRange().createContextualFragment(m); heard(f.firstChild); h.append(f)`,
			"load",
		},
		"a template's clone": {
			`const c = template(m).cloneNode(true); heard(c.firstChild); h.append(c)`,
			"load",
		},
		"deep in one": {
			`const c = template("<p><b>" + m + "</b></p>").cloneNode(true); heard(c.querySelector("img")); h.append(c)`,
			"load",
		},
		"an image button in a template's clone": {
			`const c = template(m.replace("<img", "<input type=image")).cloneNode(true);
				heard(c.firstChild); h.append(c)`,
			"load",
		},
		"an image button moved once told": {
			`h.innerHTML = m.replace("<img", "<input type=image") + "<p></p>"; const i = heard(h.firstChild);
				await rest(); h.append(i)`,
			"load",
		},
		"a clone in a box out of the page": {
			`const c = template(m).cloneNode(true); heard(c.firstChild); document.createElement("div").append(c)`,
			"load",
		},
		"parsed apart": {
			`h.append(heard(parsed(m)))`,
			"load",
		},
		"parsed apart, later": {
			`const i = heard(parsed(m)); await rest(); h.append(i)`,
			"load",
		},
		"a clone of one told": {
			`h.innerHTML = m; await rest(); h.append(heard(h.firstChild.cloneNode()))`,
			"load",
		},
		"a clone out of the page": {
			`heard(made(m).firstChild.cloneNode())`,
			"load",
		},
		"a deep one": {
			`heard(made(m).cloneNode(true).firstChild)`,
			"load",
		},
		"imported": {
			`heard(document.importNode(template(m), true).firstChild)`,
			"load",
		},
		"adopted": {
			`heard(document.adoptNode(parsed(m)))`,
			"load",
		},
		"in a template": {
			`heard(template(m).firstChild)`,
			"",
		},
		"a clone in no page": {
			`heard(template(m).cloneNode(true).firstChild)`,
			"",
		},
		"parsed, in no page": {
			`heard(parsed(m))`,
			"",
		},
		"moved": {
			`h.innerHTML = m + "<p></p>"; h.append(heard(h.firstChild))`,
			"load",
		},
		"moved once told": {
			`h.innerHTML = m + "<p></p>"; const i = heard(h.firstChild); await rest(); h.append(i)`,
			"load",
		},
		"out and in once told": {
			`h.innerHTML = m; const i = heard(h.firstChild); await rest(); i.remove(); await rest(); h.append(i)`,
			"load",
		},
		"its parent moved": {
			`h.innerHTML = "<p>" + m + "</p><p></p>"; heard(h.querySelector("img")); await rest(); h.append(h.firstChild)`,
			"load",
		},
		"another src once told": {
			`h.innerHTML = m; const i = heard(h.firstChild); await rest(); i.src = "data:image/png,none"`,
			"load error",
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := run(t, page)

			s.eval(`(async () => {` + c.script + `; await rest(); await rest(); over = true; })(); 0`)
			s.frames("the end", func() bool { return s.eval(`over`) == "true" })
			for end := time.Now().Add(time.Second); s.eval(`seen.join(" ")`) != c.want && time.Now().Before(end); {
				s.rt.Frame()
				s.layout()
			}

			assert.Equal(t, c.want, s.eval(`seen.join(" ")`))
			s.quiet()
		})
	}
}
