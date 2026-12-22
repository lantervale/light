//go:build v8 && cgo && (((darwin || linux) && (amd64 || arm64)) || (windows && amd64))

package dom_test

import (
	"testing"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/platform"

	"github.com/lantervale/light/internal/dom"
)

//nolint:lll // a query is one line of its table
func TestAPageAsksMediaQueriesAsItsSheetsDo(t *testing.T) {
	s := run(t, `<!DOCTYPE html><p>800 by 600`)
	for _, c := range []struct{ query, media, matches string }{
		{"", "", "true"},
		{"all", "all", "true"},
		{"print", "print", "false"},
		{"(min-width: 1px)", "(min-width: 1px)", "true"},
		{"(MIN-WIDTH:1px)", "(min-width: 1px)", "true"},
		{"(width: 800px)", "(width: 800px)", "true"},
		{"(400px <= width < 800px)", "(400px <= width < 800px)", "false"},
		{"(min-aspect-ratio: 1/1)", "(min-aspect-ratio: 1/1)", "true"},
		{"(max-width: 199px), all and (min-width: 200px)", "(max-width: 199px), (min-width: 200px)", "true"},
		{"not all and (min-width: 200px)", "not all and (min-width: 200px)", "false"},
		{"(min-width: 100px) and (not (orientation: portrait))", "(min-width: 100px) and (not (orientation: portrait))", "true"},
		{"(prefers-color-scheme: light)", "(prefers-color-scheme: light)", "true"},
		{"(prefers-color-scheme: dark)", "(prefers-color-scheme: dark)", "false"},
		{"(min-resolution: 2dppx)", "(min-resolution: 2dppx)", "false"},
		{"::", "not all", "false"},
		{"(min-width: 1px", "not all", "false"},
	} {
		got := s.eval(`(q => q.media + "|" + q.matches)(matchMedia(` + quoted(c.query) + `))`)
		if want := c.media + "|" + c.matches; got != want {
			t.Errorf("%q is %q, want %q", c.query, got, want)
		}
	}
	if got := s.eval(`(() => { try { new MediaQueryList("all") } catch (e) { return e.name } })()`); got != "TypeError" {
		t.Errorf("a page makes a MediaQueryList: %q", got)
	}
}

const askingMedia = `<!DOCTYPE html><script>
	var heard = [];
	const hear = (name) => (e) => heard.push([name, e.media, e.matches, e.matches === e.target.matches, e.isTrusted,
		e instanceof MediaQueryListEvent, e.type].join(" "));
	const wide = matchMedia("(min-width: 700px)");
	const dark = matchMedia("(prefers-color-scheme: dark)");
	dark.onchange = hear("dark");
	const listener = hear("wide");
	wide.addListener(listener);
	wide.addListener(null);
	addEventListener("resize", () => heard.push("resized"));
</script>`

func TestAPageHearsAMediaQueryChangeItsAnswer(t *testing.T) {
	view := geom.V2(800, 600)
	s := &scripted{t: t, answers: map[string]dom.Response{}}
	s.startIn(askingMedia, dom.Host{}, func() (float32, float32) { return view.X, view.Y })
	doc := s.page.Doc
	for _, c := range []struct {
		name string
		do   func()
		want string
	}{
		{"at rest", func() {}, ""},
		{"narrower", func() { view.X = 600 }, "resized; wide (min-width: 700px) false true true true change"},
		{"narrower still", func() { view.X = 500 }, "resized"},
		{"wider", func() { view.X = 900 }, "resized; wide (min-width: 700px) true true true true change"},
		{"dark", func() { doc.SetColorScheme(platform.AppearanceDark) },
			"dark (prefers-color-scheme: dark) true true true true change"},
		{"wide and dark, in the order they were made", func() {
			view.X = 600
			doc.SetColorScheme(platform.AppearanceLight)
		}, "resized; wide (min-width: 700px) false true true true change; " +
			"dark (prefers-color-scheme: dark) false true true true change"},
		{"no listener left", func() {
			s.eval(`wide.removeListener(listener); 0`)
			view.X = 900
		}, "resized"},
	} {
		c.do()
		if got := s.after(); got != c.want {
			t.Errorf("%s: it heard %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAMediaQueryListEventIsMade(t *testing.T) {
	s := run(t, `<!DOCTYPE html>`)
	const says = `(e => [e.type, e.media, e.matches, e.bubbles, e.cancelable].join())`
	for script, want := range map[string]string{
		says + `(new MediaQueryListEvent("change"))`:                                             "change,,false,false,false",
		says + `(new MediaQueryListEvent("x", { media: "test", matches: true, bubbles: true }))`: "x,test,true,true,false",
	} {
		if got := s.eval(script); got != want {
			t.Errorf("%s is %q, want %q", script, got, want)
		}
	}
}
