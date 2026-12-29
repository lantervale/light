//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/light/internal/dom"
)

func TestAPageOfOneTreeAnswersAsABrowserDoes(t *testing.T) {
	for _, c := range []struct{ name, markup, script, want string }{
		{
			"no body has an offset parent, and an html that is no root has one",
			`<style>html, body { position: relative }</style><body>`,
			`const root = document.documentElement, html = document.createElement("html");
			const [one, two, three] = [1, 2, 3].map(() => document.createElement("body"));
			two.append(three); html.append(two); root.append(html, one);
			const parents = [root, document.body, one, two, three].map((e) => e.offsetParent);
			return parents.join() + " " + (html.offsetParent === root)`,
			",,,, true",
		},
		{
			"no element is at a point once the page has no root",
			`<body>words`,
			`const before = document.elementFromPoint(5, 5).localName; document.documentElement.remove();
			return [before, document.elementFromPoint(5, 5), document.elementsFromPoint(5, 5).length].join()`,
			"html,,0",
		},
		{
			"the element at a point is the one there now, once what lay over it is hidden, moved or gone",
			`<style>body { margin: 0 } div { position: absolute; width: 50px; height: 50px }</style>
			<div id="under"></div><div id="over"></div>`,
			`const at = () => document.elementFromPoint(5, 5).id, over = document.getElementById("over"), seen = [at()];
			over.style.display = "none"; seen.push(at());
			over.style.display = ""; seen.push(at());
			over.style.left = "100px"; seen.push(at());
			over.style.left = ""; over.remove(); seen.push(at());
			return seen.join()`,
			"over,under,over,under,under",
		},
		{
			"a style left without a declaration stays, empty",
			`<p id="p" style="color: red">words`,
			`p.style.color = ""; const one = p.outerHTML; p.style.cssText = "top: 0"; p.style.cssText = "";
			return one + " " + p.getAttribute("style") + "."`,
			`<p id="p" style="">words</p> .`,
		},
		{
			"a declaration taken away that was not there writes nothing",
			`<p id="p">words`,
			`p.style.color = ""; p.style.removeProperty("top"); return String(p.getAttribute("style"))`,
			"null",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := &scripted{t: t}
			s.start(c.markup, dom.Host{Budget: waitAtMost})
			if got := s.eval(`(() => { ` + c.script + ` })()`); got != c.want {
				t.Errorf("it is %s, want %s", got, c.want)
			}
			s.quiet()
		})
	}
}
