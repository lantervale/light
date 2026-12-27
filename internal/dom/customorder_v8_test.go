//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// ordered has a class whose elements tell what they hear, and do once, as they
// enter, what a test gave them to do by their id.
const ordered = `<!DOCTYPE html><body><div id="box"></div><div id="aside"></div><script>
const heard = [], doing = {};
class Ordered extends HTMLElement {
  static observedAttributes = ["state"];
  constructor() {
    super();
    heard.push("built " + this.id);
  }
  connectedCallback() { this.hears("in"); }
  disconnectedCallback() { this.hears("out"); }
  attributeChangedCallback(name, was, is) { heard.push(name + " " + is + " " + this.id); }
  hears(what) {
    heard.push(what + " " + this.id);
    const act = doing[what + " " + this.id];
    delete doing[what + " " + this.id];
    if (act) act();
  }
}
const byID = (id) => document.getElementById(id);
const box = byID("box"), aside = byID("aside");
const made = (id) => {
  const n = document.createElement("x-ordered");
  n.id = id;
  return n;
};
const two = () => {
  const holder = document.createElement("div");
  holder.append(made("a"), made("b"));
  heard.length = 0;
  return holder;
};
const markup = '<x-ordered id="a"></x-ordered><x-ordered id="b"></x-ordered>';
</script>`

func TestACustomElementHearsThingsInTheirOrder(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{
			"one taken out while it waits",
			`const h = two(), b = h.lastChild; doing["in a"] = () => b.remove(); box.append(h);`,
			"in a,in b,out b",
		},
		{
			"one replaced while it waits",
			`const h = two(), b = h.lastChild; doing["in a"] = () => b.replaceWith("text"); box.append(h);`,
			"in a,in b,out b",
		},
		{
			"one moved while it waits",
			`const h = two(), b = h.lastChild; doing["in a"] = () => aside.append(b); box.append(h);`,
			"in a,in b,out b,in b",
		},
		{
			"one whose attribute changes while it waits",
			`const h = two(), b = h.lastChild; doing["in a"] = () => b.setAttribute("state", "on"); box.append(h);`,
			"in a,in b,state on b",
		},
		{
			"one put back while it waits to hear it left",
			`const h = two(), b = h.lastChild; box.append(h); heard.length = 0;
			doing["out a"] = () => aside.append(b); h.remove();`,
			"out a,out b,in b",
		},
		{
			"one of the markup taken out while it waits to be built",
			`doing["in a"] = () => box.lastChild.remove(); box.innerHTML = markup;`,
			"built a,in a,built b,in b,out b",
		},
		{
			"one of the markup a callback finds first",
			`doing["in a"] = () => byID("b"); box.innerHTML = markup;`,
			"built a,in a,built b,in b",
		},
		{
			"all the others wiped by the first",
			`const h = two(); doing["in a"] = () => { h.textContent = ""; }; box.append(h);`,
			"in a,out a,in b,out b",
		},
		{
			"one that takes itself out",
			`const h = two(); doing["in a"] = () => h.firstChild.remove(); box.append(h);`,
			"in a,out a,in b",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := run(t, ordered)

			got := s.eval(`customElements.define("x-ordered", Ordered); (() => { ` + c.script + ` return heard.join(","); })()`)

			assert.Equal(t, c.want, got)
		})
	}
}

func TestAnElementBuiltByItsClassHearsOfWhatItHadBefore(t *testing.T) {
	s := run(t, ordered)

	got := s.eval(`(() => {
		box.innerHTML = '<x-ordered id="early" state="on"></x-ordered>';
		const early = byID("early");
		customElements.define("x-ordered", class extends Ordered {
			constructor() {
				super();
				this.setAttribute("state", "off");
				this.remove();
			}
		});
		return heard.join(",") + " " + early.isConnected;
	})()`)

	assert.Equal(t, "built early,state on early,in early false", got)
}
