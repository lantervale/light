//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package app //nolint:testpackage // reaches the screen's window

import (
	"testing"

	"github.com/lantervale/ember/geom"
)

// askingMediaPage is a page whose sheet and scripts ask the same: whether
// its view is wide, and dark.
const askingMediaPage = `<!DOCTYPE html><style>
	#wide, #dark { width: 1px }
	@media (min-width: 900px) { #wide { width: 2px } }
	@media (prefers-color-scheme: dark) { #dark { width: 2px } }
	</style><p id="wide"></p><p id="dark"></p><script>
	var heard = [];
	const queries = { wide: matchMedia("(min-width: 900px)"), dark: matchMedia("(prefers-color-scheme: dark)") };
	for (const [name, query] of Object.entries(queries)) {
		query.addEventListener("change", (e) => heard.push(name + " " + e.matches));
	}
	const agree = () => Object.entries(queries).every(([name, query]) =>
		query.matches === (getComputedStyle(document.getElementById(name)).width === "2px"));
	</script>`

func TestAPageHearsAQueryChangeAsItsWindowIsResized(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", askingMediaPage)})
	d := drive(t)
	d.begin(`{}`)
	d.open(srv.URL + "/")
	const heard = `return new Promise((done) => setTimeout(() => done(heard.splice(0).join() + " " + agree()), 100))`

	if got := d.run(heard); got != `" true"` {
		t.Errorf("at first the page heard %s", got)
	}
	d.ok("POST", "/{s}/window/rect", `{"width":800,"height":600}`)
	if got := d.run(heard); got != `"wide false true"` {
		t.Errorf("in a narrower window the page heard %s", got)
	}
	d.ok("POST", "/{s}/window/rect", `{"width":1000,"height":600}`)
	if got := d.run(heard); got != `"wide true true"` {
		t.Errorf("in a wider window the page heard %s", got)
	}
}

func TestAQueryChangeIsHeardInTheFramesTheWindowAsksFor(t *testing.T) {
	srv, _ := answers(t, map[string]answer{"/": typed("text/html", askingMediaPage)})
	s := show(t)
	s.visit(srv.URL + "/")
	s.rests()

	s.win.SetSize(geom.V2(600, 600))
	s.rests()
	if got := s.hears(s.session().scripts.rt); got != `"wide false"` {
		t.Errorf("the page heard %s", got)
	}
}
